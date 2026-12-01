package chat

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/store"
)

type recordingAgentClient struct {
	events  chan json.RawMessage
	prompts chan string
}

func (c *recordingAgentClient) Prompt(_ context.Context, text string) error {
	c.prompts <- text
	return nil
}

func (c *recordingAgentClient) Events() <-chan json.RawMessage { return c.events }
func (c *recordingAgentClient) ExitError() error               { return nil }
func (c *recordingAgentClient) Close() error                   { return nil }
func (c *recordingAgentClient) Call(context.Context, string) (json.RawMessage, error) {
	return nil, nil
}

func routingMembers() []store.Agent {
	return []store.Agent{
		{ID: "__lead__", Name: "主 Agent", IsSystem: true, Enabled: true},
		{ID: "a", Name: "Alice", Role: "架构师", ModelID: "model-1", Enabled: true},
		{ID: "b", Name: "Bob", Role: "前端", ModelID: "model-1", Enabled: true},
	}
}

func newRoutingChatService(
	t *testing.T,
	members []store.Agent,
	router func(context.Context, string, string) (string, error),
	advances map[string]int64,
) (*ChatService, chan string) {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	providerRepo := store.NewProviderRepo(db)
	if _, err := providerRepo.CreateProvider(store.Provider{
		ID: "provider-1", Kind: "custom", ProviderKey: "test",
		Name: "Test", APIType: "openai-completions", Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := providerRepo.UpsertModel(store.Model{
		ID: "model-1", ProviderID: "provider-1", ModelKey: "test-model",
		DisplayName: "Test Model", Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	agentRepo := store.NewAgentRepo(db)
	for _, member := range members {
		if member.IsSystem {
			continue
		}
		if _, err := agentRepo.Create(member); err != nil {
			t.Fatal(err)
		}
	}

	prompts := make(chan string, 8)
	newRunner := func(context.Context, string, string) (*agent.Runner, func(), error) {
		events := make(chan json.RawMessage, 2)
		events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"Hi"}}`)
		events <- json.RawMessage(`{"type":"agent_settled"}`)
		close(events)
		return agent.NewRunner(&recordingAgentClient{
			events: events, prompts: prompts,
		}), func() {}, nil
	}

	svc := NewChatService(ChatOptions{
		Messages:       store.NewMessageRepo(db),
		Conversations:  store.NewConversationRepo(db),
		ConversationID: "__default__",
		Responder:      func(string) (string, error) { return "__lead__", nil },
		NewRunner:      newRunner,
		Members:        func(string) ([]store.Agent, error) { return members, nil },
		Router:         router,
		Cursor:         func(string, string) (int64, error) { return 0, nil },
		Advance: func(_ string, agentID string, seq int64) error {
			advances[agentID] = seq
			return nil
		},
	})
	return svc, prompts
}

func waitForAgentDone(t *testing.T, done <-chan Message) Message {
	t.Helper()
	select {
	case message := <-done:
		return message
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for agent reply")
		return Message{}
	}
}

func captureDone(svc *ChatService) <-chan Message {
	done := make(chan Message, 4)
	svc.emitFn = func(_ string, data any) {
		if message, ok := data.(Message); ok &&
			message.Role == "agent" && message.Status == "done" {
			done <- message
		}
	}
	return done
}

func TestChatRoutesToDelegatedAgent(t *testing.T) {
	advances := map[string]int64{}
	var routing []RoutingEvent
	svc, prompts := newRoutingChatService(
		t, routingMembers(),
		func(context.Context, string, string) (string, error) {
			return `{"action":"delegate","targets":["a"],"reason":"涉及架构设计"}`, nil
		},
		advances,
	)
	done := captureDone(svc)
	originalEmit := svc.emitFn
	svc.emitFn = func(name string, data any) {
		if event, ok := data.(RoutingEvent); ok {
			routing = append(routing, event)
		}
		originalEmit(name, data)
	}

	userID, err := svc.SendMessage("__default__", "帮我设计架构", nil)
	if err != nil {
		t.Fatal(err)
	}
	reply := waitForAgentDone(t, done)
	if reply.AgentID != "a" {
		t.Fatalf("reply agent = %q, want a", reply.AgentID)
	}

	messages, err := svc.GetMessages("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 {
		t.Fatalf("got %d messages, want 2", len(messages))
	}
	user := messages[0]
	if user.ID != userID || user.Route == nil {
		t.Fatalf("user message route missing: %#v", user)
	}
	if user.Route.Action != "delegate" ||
		strings.Join(user.Route.Targets, ",") != "a" ||
		user.Route.Reason != "涉及架构设计" || user.Route.Fallback {
		t.Fatalf("unexpected route: %#v", user.Route)
	}
	if len(routing) != 2 || routing[0].Status != "started" ||
		routing[1].Status != "done" || routing[1].Action != "delegate" {
		t.Fatalf("unexpected routing events: %#v", routing)
	}

	select {
	case prompt := <-prompts:
		if !strings.Contains(prompt, "[用户] 帮我设计架构") ||
			!strings.Contains(prompt, "Alice（架构师）") {
			t.Fatalf("unexpected agent prompt:\n%s", prompt)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for agent prompt")
	}
	if advances["a"] != user.Seq {
		t.Fatalf("advanced to %d, want %d", advances["a"], user.Seq)
	}
}

func TestChatFallsBackToLeadWhenRouterFails(t *testing.T) {
	advances := map[string]int64{}
	svc, prompts := newRoutingChatService(
		t, routingMembers(),
		func(context.Context, string, string) (string, error) {
			return "", errors.New("route timeout")
		},
		advances,
	)
	done := captureDone(svc)

	if _, err := svc.SendMessage("__default__", "帮我看看", nil); err != nil {
		t.Fatal(err)
	}
	reply := waitForAgentDone(t, done)
	if reply.AgentID != "__lead__" {
		t.Fatalf("reply agent = %q, want __lead__", reply.AgentID)
	}

	messages, err := svc.GetMessages("__default__")
	if err != nil {
		t.Fatal(err)
	}
	route := messages[0].Route
	if route == nil || route.Action != "answer" || !route.Fallback {
		t.Fatalf("unexpected fallback route: %#v", route)
	}
	if !strings.Contains(route.Error, "route timeout") {
		t.Fatalf("route error = %q", route.Error)
	}

	select {
	case prompt := <-prompts:
		if !strings.Contains(prompt, "主 Agent") {
			t.Fatalf("unexpected lead prompt:\n%s", prompt)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for lead prompt")
	}
}

func TestChatFallsBackToLeadForInvalidTarget(t *testing.T) {
	advances := map[string]int64{}
	svc, _ := newRoutingChatService(
		t, routingMembers(),
		func(context.Context, string, string) (string, error) {
			return `{"action":"delegate","targets":["missing"]}`, nil
		},
		advances,
	)
	done := captureDone(svc)

	if _, err := svc.SendMessage("__default__", "帮我看看", nil); err != nil {
		t.Fatal(err)
	}
	reply := waitForAgentDone(t, done)
	if reply.AgentID != "__lead__" {
		t.Fatalf("reply agent = %q, want __lead__", reply.AgentID)
	}
	messages, err := svc.GetMessages("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if route := messages[0].Route; route == nil || !route.Fallback {
		t.Fatalf("unexpected route: %#v", route)
	}
}

func TestChatSkipsRoutingWhenTeamHasNoMembers(t *testing.T) {
	advances := map[string]int64{}
	members := []store.Agent{
		{ID: "__lead__", Name: "主 Agent", IsSystem: true, Enabled: true},
		{ID: "a", Name: "Alice", ModelID: "model-1", Enabled: false},
	}
	routeCalled := false
	svc, _ := newRoutingChatService(
		t, members,
		func(context.Context, string, string) (string, error) {
			routeCalled = true
			return `{"action":"delegate","targets":["a"]}`, nil
		},
		advances,
	)
	done := captureDone(svc)

	if _, err := svc.SendMessage("__default__", "帮我看看", nil); err != nil {
		t.Fatal(err)
	}
	reply := waitForAgentDone(t, done)
	if reply.AgentID != "__lead__" {
		t.Fatalf("reply agent = %q, want __lead__", reply.AgentID)
	}
	if routeCalled {
		t.Fatal("router should not be called without enabled members")
	}
}
