package chat

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/api"
	"github.com/lxqddd/ATeam/internal/store"
)

type e2eClient struct {
	events chan json.RawMessage
}

func (c *e2eClient) Prompt(context.Context, string) error { return nil }
func (c *e2eClient) Events() <-chan json.RawMessage       { return c.events }
func (c *e2eClient) ExitError() error                     { return nil }
func (c *e2eClient) Call(context.Context, string) (json.RawMessage, error) {
	return nil, nil
}
func (c *e2eClient) Close() error { return nil }

func e2eImmediate(text string) *agent.Runner {
	events := make(chan json.RawMessage, 2)
	events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"` + text + `"}}`)
	events <- json.RawMessage(`{"type":"agent_settled"}`)
	close(events)
	return agent.NewRunner(&e2eClient{events: events})
}

func TestEndToEndTeamConversation(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}

	providers := store.NewProviderRepo(db)
	provider, err := providers.CreateProvider(store.Provider{
		Kind: "custom", ProviderKey: "fake", Name: "Fake",
		APIType: "openai-completions", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	model, err := providers.UpsertModel(store.Model{
		ProviderID: provider.ID, ModelKey: "fake-model",
		DisplayName: "Fake", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	agents := store.NewAgentRepo(db)
	agentService := api.NewAgentService(agents, providers, t.TempDir())
	createdAgent, err := agentService.CreateAgent(api.AgentInput{
		Name: "Alice", Role: "架构师", ModelID: model.ID, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	teams := store.NewTeamRepo(db)
	teamService := api.NewTeamService(teams, agents, store.NewConversationRepo(db))
	team, err := teamService.CreateTeam(api.TeamInput{
		Name: "Team", MemberIDs: []string{createdAgent.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	conversations := store.NewConversationRepo(db)
	conversationService := api.NewConversationService(conversations, teams)
	workspace := t.TempDir()
	conversation, err := conversationService.CreateConversation(
		team.ID, workspace,
	)
	if err != nil {
		t.Fatal(err)
	}

	var attempt int32
	chat := NewChatService(ChatOptions{
		Messages:       store.NewMessageRepo(db),
		Conversations:  conversations,
		ConversationID: conversation.ID,
		Responder:      func(string) (string, error) { return createdAgent.ID, nil },
		NewRunner: func(context.Context, string, string) (*agent.Runner, func(), error) {
			current := atomic.AddInt32(&attempt, 1)
			switch current {
			case 1:
				return e2eImmediate("first answer"), func() {}, nil
			case 2:
				events := make(chan json.RawMessage)
				t.Cleanup(func() { close(events) })
				return agent.NewRunner(&e2eClient{events: events}), func() {}, nil
			default:
				return e2eImmediate("retried answer"), func() {}, nil
			}
		},
		Members: func(string) ([]store.Agent, error) {
			return []store.Agent{createdAgent}, nil
		},
		Router: func(context.Context, string, string) (string, error) {
			return `{"action":"delegate","targets":["` + createdAgent.ID + `"],"reason":"架构"}`, nil
		},
		Cursor:  func(string, string) (int64, error) { return 0, nil },
		Advance: func(string, string, int64) error { return nil },
	})

	done := make(chan Message, 4)
	stopped := make(chan Message, 4)
	chat.emitFn = func(_ string, data any) {
		message, ok := data.(Message)
		if !ok || message.Role != "agent" {
			return
		}
		switch message.Status {
		case "done":
			done <- message
		case "stopped":
			stopped <- message
		}
	}

	if _, err := chat.SendMessage(conversation.ID, "hello team", nil); err != nil {
		t.Fatal(err)
	}
	reply := waitMessage(t, done)
	if reply.AgentID != createdAgent.ID || reply.Content != "first answer" {
		t.Fatalf("unexpected reply: %#v", reply)
	}
	updated, err := conversations.Get(conversation.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != "hello team" {
		t.Fatalf("title = %q", updated.Title)
	}

	userID, err := chat.SendMessage(conversation.ID, "stop this", nil)
	if err != nil {
		t.Fatal(err)
	}
	var streaming Message
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		messages, err := chat.GetMessages(conversation.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, message := range messages {
			if message.Role == "agent" && message.Status == "streaming" {
				streaming = message
			}
		}
		if streaming.ID != "" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if streaming.ID == "" {
		t.Fatal("agent reply did not start")
	}
	if err := chat.StopMessage(streaming.ID); err != nil {
		t.Fatal(err)
	}
	stoppedMessage := waitMessage(t, stopped)
	if stoppedMessage.ID != streaming.ID {
		t.Fatalf("stopped %q, want %q", stoppedMessage.ID, streaming.ID)
	}

	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		chat.mu.Lock()
		busy := chat.rounds[conversation.ID] != nil
		chat.mu.Unlock()
		if !busy {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}

	if err := chat.RetryMessage(stoppedMessage.ID); err != nil {
		t.Fatal(err)
	}
	retried := waitMessage(t, done)
	if retried.ID != stoppedMessage.ID || retried.Content != "retried answer" {
		t.Fatalf("unexpected retry: %#v", retried)
	}

	if err := chat.DeleteMessage(userID); err != nil {
		t.Fatal(err)
	}
	messages, err := chat.GetMessages(conversation.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, message := range messages {
		if message.ID == userID {
			t.Fatalf("deleted message still visible: %#v", message)
		}
	}
	if len(messages) < 2 || !strings.Contains(messages[0].Content, "hello") {
		t.Fatalf("unexpected history: %#v", messages)
	}
}
