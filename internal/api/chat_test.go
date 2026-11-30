package api

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/store"
)

type fakeAgentClient struct {
	events chan json.RawMessage
}

func (f *fakeAgentClient) Prompt(context.Context, string) error { return nil }
func (f *fakeAgentClient) Events() <-chan json.RawMessage       { return f.events }
func (f *fakeAgentClient) ExitError() error                     { return nil }
func (f *fakeAgentClient) Close() error                         { return nil }
func (f *fakeAgentClient) Call(context.Context, string) (json.RawMessage, error) {
	return nil, nil
}

func newTestChatService(
	t *testing.T,
	newRunner func(context.Context, string, string) (*agent.Runner, func(), error),
) *ChatService {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	responder := func(string) (string, error) { return "__lead__", nil }
	return NewChatService(ChatOptions{
		Messages:       store.NewMessageRepo(db),
		Conversations:  store.NewConversationRepo(db),
		ConversationID: "__default__",
		Responder:      responder,
		NewRunner:      newRunner,
	})
}

func immediateRunner(text string) func(context.Context, string, string) (*agent.Runner, func(), error) {
	return func(context.Context, string, string) (*agent.Runner, func(), error) {
		events := make(chan json.RawMessage, 2)
		events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"` + text + `"}}`)
		events <- json.RawMessage(`{"type":"agent_settled"}`)
		close(events)
		return agent.NewRunner(&fakeAgentClient{events: events}), func() {}, nil
	}
}

func TestSendMessageStreamsAndCompletes(t *testing.T) {
	svc := newTestChatService(t, immediateRunner("Hi"))

	var mu sync.Mutex
	var names []string
	done := make(chan struct{})
	svc.emitFn = func(name string, data any) {
		mu.Lock()
		names = append(names, name)
		mu.Unlock()
		if message, ok := data.(Message); ok &&
			message.Role == "agent" && message.Status == "done" {
			close(done)
		}
	}

	if _, err := svc.SendMessage("__default__", "hello", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for completion")
	}

	mu.Lock()
	want := []string{
		"conversation:message-created",
		"conversation:message-created",
		"conversation:message-delta",
		"conversation:message-updated",
	}
	if len(names) != len(want) {
		t.Fatalf("events = %#v, want %#v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("events = %#v, want %#v", names, want)
		}
	}
	mu.Unlock()

	messages, err := svc.GetMessages("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 {
		t.Fatalf("got %d messages, want 2", len(messages))
	}
	if messages[1].Content != "Hi" || messages[1].Status != "done" {
		t.Fatalf("unexpected reply: %#v", messages[1])
	}
}

func TestStopMessageMarksStopped(t *testing.T) {
	events := make(chan json.RawMessage)
	svc := newTestChatService(t, func(context.Context, string, string) (*agent.Runner, func(), error) {
		return agent.NewRunner(&fakeAgentClient{events: events}), func() {}, nil
	})

	var agentID string
	stopped := make(chan struct{})
	svc.emitFn = func(name string, data any) {
		message, ok := data.(Message)
		if !ok {
			return
		}
		if message.Role == "agent" && message.Status == "streaming" {
			agentID = message.ID
		}
		if message.Role == "agent" && message.Status == "stopped" {
			close(stopped)
		}
	}

	if _, err := svc.SendMessage("__default__", "hello", nil); err != nil {
		t.Fatal(err)
	}
	if agentID == "" {
		t.Fatal("agent message not created")
	}
	if err := svc.StopMessage(agentID); err != nil {
		t.Fatal(err)
	}
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for stopped status")
	}

	messages, err := svc.GetMessages("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if messages[len(messages)-1].Status != "stopped" {
		t.Fatalf("unexpected status: %#v", messages[len(messages)-1])
	}
}

func TestSendMessageSetsConversationTitle(t *testing.T) {
	svc := newTestChatService(t, immediateRunner("Hi"))
	if err := svc.conversations.Rename("__default__", ""); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	svc.emitFn = func(name string, data any) {
		if message, ok := data.(Message); ok &&
			message.Role == "agent" && message.Status == "done" {
			close(done)
		}
	}

	if _, err := svc.SendMessage("__default__", "hello title", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout")
	}
	conversation, err := svc.conversations.Get("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if conversation.Title != "hello title" {
		t.Fatalf("unexpected title: %q", conversation.Title)
	}
}

func TestSendMessagePersistsToolCalls(t *testing.T) {
	svc := newTestChatService(t, func(context.Context, string, string) (*agent.Runner, func(), error) {
		events := make(chan json.RawMessage, 5)
		events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"thinking_delta","delta":"plan"}}`)
		events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"toolcall_end","toolCall":{"id":"c1","name":"read","arguments":{"path":"a.go"}}}}`)
		events <- json.RawMessage(`{"type":"tool_execution_end","toolCallId":"c1","toolName":"read","result":{"content":[{"type":"text","text":"file body"}]},"isError":false}`)
		events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"done"}}`)
		events <- json.RawMessage(`{"type":"agent_settled"}`)
		close(events)
		return agent.NewRunner(&fakeAgentClient{events: events}), func() {}, nil
	})
	done := make(chan struct{})
	svc.emitFn = func(_ string, data any) {
		if message, ok := data.(Message); ok &&
			message.Role == "agent" && message.Status == "done" {
			close(done)
		}
	}

	if _, err := svc.SendMessage("__default__", "hello", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout")
	}
	messages, err := svc.GetMessages("__default__")
	if err != nil {
		t.Fatal(err)
	}
	contentJSON := messages[1].ContentJSON
	for _, want := range []string{
		`"type":"thinking"`, `"content":"plan"`,
		`"type":"toolCall"`, `"id":"c1"`, `"name":"read"`,
		`"path":"a.go"`, `"type":"toolResult"`, `"content":"file body"`,
	} {
		if !strings.Contains(contentJSON, want) {
			t.Fatalf("tool parts missing %q: %s", want, contentJSON)
		}
	}
}

func TestDeleteMessageHidesFromHistory(t *testing.T) {
	svc := newTestChatService(t, immediateRunner("Hi"))
	done := make(chan struct{})
	svc.emitFn = func(name string, data any) {
		if message, ok := data.(Message); ok &&
			message.Role == "agent" && message.Status == "done" {
			close(done)
		}
	}

	if _, err := svc.SendMessage("__default__", "hello", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout")
	}

	messages, err := svc.GetMessages("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteMessage(messages[1].ID); err != nil {
		t.Fatal(err)
	}
	messages, err = svc.GetMessages("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 1 {
		t.Fatalf("got %d messages after delete, want 1", len(messages))
	}
}
