package chat

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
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

// blockingStatsClient answers no events and never answers Call, imitating a pi
// process that is still busy streaming when session stats are requested.
type blockingStatsClient struct {
	events chan json.RawMessage
}

func (c *blockingStatsClient) Prompt(context.Context, string) error { return nil }
func (c *blockingStatsClient) Events() <-chan json.RawMessage       { return c.events }
func (c *blockingStatsClient) ExitError() error                     { return nil }
func (c *blockingStatsClient) Close() error                         { return nil }
func (c *blockingStatsClient) Call(
	ctx context.Context, _ string,
) (json.RawMessage, error) {
	<-ctx.Done()
	return nil, ctx.Err()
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

func deltaRunner(
	parts []string, settle bool,
) func(context.Context, string, string) (*agent.Runner, func(), error) {
	return func(context.Context, string, string) (*agent.Runner, func(), error) {
		events := make(chan json.RawMessage, len(parts)+1)
		for _, part := range parts {
			events <- json.RawMessage(
				`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"` +
					part + `"}}`,
			)
		}
		if settle {
			events <- json.RawMessage(`{"type":"agent_settled"}`)
		}
		close(events)
		return agent.NewRunner(&fakeAgentClient{events: events}), func() {}, nil
	}
}

type agentStatusPayload struct {
	ConversationID string `json:"conversationId"`
	AgentID        string `json:"agentId"`
	Status         string `json:"status"`
}

type statusCapture struct {
	mu       sync.Mutex
	statuses []string
	done     chan struct{}
	once     sync.Once
}

func (c *statusCapture) snapshot() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.statuses...)
}

// captureAgentStatuses records conversation:agent-status events and signals
// done once the terminal status arrives.
func captureAgentStatuses(
	t *testing.T, svc *ChatService, terminal string,
) *statusCapture {
	t.Helper()
	capture := &statusCapture{done: make(chan struct{})}
	svc.emitFn = func(name string, data any) {
		if name != "conversation:agent-status" {
			return
		}
		payload, err := json.Marshal(data)
		if err != nil {
			t.Errorf("marshal agent status: %v", err)
			return
		}
		var parsed agentStatusPayload
		if err := json.Unmarshal(payload, &parsed); err != nil {
			t.Errorf("decode agent status %s: %v", payload, err)
			return
		}
		if parsed.ConversationID != "__default__" || parsed.AgentID != "__lead__" {
			t.Errorf("unexpected agent status payload: %s", payload)
		}
		capture.mu.Lock()
		capture.statuses = append(capture.statuses, parsed.Status)
		capture.mu.Unlock()
		if parsed.Status == terminal {
			capture.once.Do(func() { close(capture.done) })
		}
	}
	return capture
}

func captureDeltas(svc *ChatService) (*[]Delta, *sync.Mutex, <-chan Message) {
	deltas := &[]Delta{}
	var mu sync.Mutex
	done := make(chan Message, 4)
	svc.emitFn = func(name string, data any) {
		if name == "conversation:message-delta" {
			mu.Lock()
			*deltas = append(*deltas, data.(Delta))
			mu.Unlock()
		}
		if message, ok := data.(Message); ok && message.Role == "agent" &&
			message.Status != "streaming" {
			done <- message
		}
	}
	return deltas, &mu, done
}

func TestSendMessageBatchesStreamingDeltas(t *testing.T) {
	const count = 200
	parts := make([]string, count)
	for i := range parts {
		parts[i] = "x"
	}
	svc := newTestChatService(t, deltaRunner(parts, true))
	deltas, mu, done := captureDeltas(svc)

	if _, err := svc.SendMessage("__default__", "hello", nil); err != nil {
		t.Fatal(err)
	}
	var final Message
	select {
	case final = <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for completion")
	}

	want := strings.Repeat("x", count)
	if final.Content != want {
		t.Fatalf("final content length = %d, want %d", len(final.Content), count)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(*deltas) == 0 || len(*deltas) > count/10 {
		t.Fatalf("emitted %d delta events for %d deltas", len(*deltas), count)
	}
	var merged strings.Builder
	for _, delta := range *deltas {
		merged.WriteString(delta.Delta)
		if delta.ConversationID != "__default__" {
			t.Fatalf("delta missing conversation id: %#v", delta)
		}
	}
	if merged.String() != want {
		t.Fatalf("streamed content mismatch: %d chars", merged.Len())
	}
}

func TestErrorFlushesBatchedDeltas(t *testing.T) {
	svc := newTestChatService(t, deltaRunner([]string{"a", "b", "c"}, false))
	deltas, mu, done := captureDeltas(svc)

	if _, err := svc.SendMessage("__default__", "hello", nil); err != nil {
		t.Fatal(err)
	}
	var final Message
	select {
	case final = <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for error")
	}
	if final.Status != "error" || final.Content != "abc" {
		t.Fatalf("unexpected final message: %#v", final)
	}
	mu.Lock()
	defer mu.Unlock()
	var merged strings.Builder
	for _, delta := range *deltas {
		merged.WriteString(delta.Delta)
	}
	if merged.String() != "abc" {
		t.Fatalf("streamed content = %q, want abc", merged.String())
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
		if status, ok := data.(AgentStatusEvent); ok && status.Status == "idle" {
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
		"conversation:unread",
		"conversation:agent-status",
		"conversation:message-delta",
		"conversation:message-updated",
		"conversation:agent-status",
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

func TestRunEmitsAgentStatusEvents(t *testing.T) {
	events := make(chan json.RawMessage, 8)
	events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"thinking_delta","delta":"hmm"}}`)
	events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"toolcall_end","toolCall":{"id":"c1","name":"read","arguments":{}}}}`)
	events <- json.RawMessage(`{"type":"tool_execution_end","toolCallId":"c1","toolName":"read","result":{"content":[{"type":"text","text":"ok"}]},"isError":false}`)
	events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"done"}}`)
	events <- json.RawMessage(`{"type":"agent_settled"}`)
	close(events)
	svc := newTestChatService(t, func(context.Context, string, string) (*agent.Runner, func(), error) {
		return agent.NewRunner(&fakeAgentClient{events: events}), func() {}, nil
	})
	capture := captureAgentStatuses(t, svc, "idle")

	if _, err := svc.SendMessage("__default__", "hello", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-capture.done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for idle status")
	}

	got := capture.snapshot()
	want := []string{"thinking", "tool", "thinking", "idle"}
	if len(got) != len(want) {
		t.Fatalf("statuses = %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("statuses = %#v, want %#v", got, want)
		}
	}
}

func TestRunEmitsErrorAgentStatus(t *testing.T) {
	events := make(chan json.RawMessage, 2)
	events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"partial"}}`)
	close(events)
	svc := newTestChatService(t, func(context.Context, string, string) (*agent.Runner, func(), error) {
		return agent.NewRunner(&fakeAgentClient{events: events}), func() {}, nil
	})
	capture := captureAgentStatuses(t, svc, "error")

	if _, err := svc.SendMessage("__default__", "hello", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-capture.done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for error status")
	}

	got := capture.snapshot()
	want := []string{"thinking", "error"}
	if len(got) != len(want) {
		t.Fatalf("statuses = %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("statuses = %#v, want %#v", got, want)
		}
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

func TestStopMessageReleasesRunnerBeforeStats(t *testing.T) {
	events := make(chan json.RawMessage)
	released := make(chan struct{})
	var releaseOnce sync.Once
	var statsCalls atomic.Int32
	env := newChatTestEnv(t, nil, nil,
		func(context.Context, string, string) (*agent.Runner, func(), error) {
			return agent.NewRunner(&blockingStatsClient{events: events}), func() {
				releaseOnce.Do(func() { close(released) })
			}, nil
		},
	)
	env.svc.sessionStats = func(
		ctx context.Context, runner *agent.Runner,
	) (*agent.SessionStats, error) {
		statsCalls.Add(1)
		return runner.Stats(ctx)
	}
	emitted := attachChatEvents(env.svc)

	if _, err := env.svc.SendMessage("__default__", "hello", nil); err != nil {
		t.Fatal(err)
	}
	created := waitMessage(t, emitted.created)
	if err := env.svc.StopMessage(created.ID); err != nil {
		t.Fatal(err)
	}

	select {
	case stopped := <-emitted.stopped:
		if stopped.ID != created.ID {
			t.Fatalf("stopped %q, want %q", stopped.ID, created.ID)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("stopped status was blocked behind session stats")
	}
	select {
	case <-released:
	default:
		t.Fatal("runner was released after the stopped message was emitted")
	}
	if calls := statsCalls.Load(); calls != 0 {
		t.Fatalf("session stats ran %d times for a stopped reply", calls)
	}
}

func TestRecoverPendingMessagesFailsQueuedUserMessages(t *testing.T) {
	svc := newTestChatService(t, immediateRunner("Hi"))
	pending, err := svc.messages.Create("__default__", "user", "", "queued text", "pending")
	if err != nil {
		t.Fatal(err)
	}
	done, err := svc.messages.Create("__default__", "user", "", "delivered text", "done")
	if err != nil {
		t.Fatal(err)
	}

	count, err := svc.RecoverPendingMessages()
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("recovered = %d, want 1", count)
	}
	recovered, err := svc.messages.Get(pending.ID)
	if err != nil {
		t.Fatal(err)
	}
	if recovered.Status != "error" || recovered.Error != errorQueuedInterrupted {
		t.Fatalf("queued message was not failed: %#v", recovered)
	}
	untouched, err := svc.messages.Get(done.ID)
	if err != nil {
		t.Fatal(err)
	}
	if untouched.Status != "done" || untouched.Error != "" {
		t.Fatalf("finished message was changed: %#v", untouched)
	}

	count, err = svc.RecoverPendingMessages()
	if err != nil || count != 0 {
		t.Fatalf("second recovery = %d, %v; want 0, nil", count, err)
	}
}

func TestResendMessageRunsFailedUserMessage(t *testing.T) {
	svc := newTestChatService(t, immediateRunner("Hi"))
	doneEvent := make(chan Message, 4)
	svc.emitFn = func(_ string, data any) {
		if message, ok := data.(Message); ok &&
			message.Role == "agent" && message.Status == "done" {
			doneEvent <- message
		}
	}
	pending, err := svc.messages.Create("__default__", "user", "", "please retry", "pending")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RecoverPendingMessages(); err != nil {
		t.Fatal(err)
	}

	if err := svc.ResendMessage(pending.ID); err != nil {
		t.Fatal(err)
	}
	reply := waitMessage(t, doneEvent)
	if reply.Content != "Hi" {
		t.Fatalf("unexpected reply: %#v", reply)
	}

	messages, err := svc.GetMessages("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 {
		t.Fatalf("got %d messages, want 2", len(messages))
	}
	if messages[0].Role != "user" || messages[0].Status != "done" ||
		messages[0].Error != "" || messages[0].Content != "please retry" {
		t.Fatalf("user message was not reopened: %#v", messages[0])
	}
	if messages[1].Role != "agent" || messages[1].Content != "Hi" {
		t.Fatalf("agent reply missing: %#v", messages[1])
	}

	if err := svc.ResendMessage(pending.ID); err == nil {
		t.Fatal("expected resend of a finished message to fail")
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

func TestSendMessageEmitsUnreadCount(t *testing.T) {
	svc := newTestChatService(t, immediateRunner("Hi"))
	var mu sync.Mutex
	var unread []UnreadEvent
	done := make(chan struct{})
	svc.emitFn = func(name string, data any) {
		switch event := data.(type) {
		case UnreadEvent:
			mu.Lock()
			unread = append(unread, event)
			mu.Unlock()
		case AgentStatusEvent:
			if event.Status == "idle" {
				select {
				case <-done:
				default:
					close(done)
				}
			}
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
	defer mu.Unlock()
	if len(unread) == 0 {
		t.Fatal("no conversation:unread event emitted")
	}
	last := unread[len(unread)-1]
	if last.ConversationID != "__default__" || last.Count < 1 {
		t.Fatalf("unexpected unread event: %#v", last)
	}
}

func TestResponderFailureEmitsCodedError(t *testing.T) {
	svc := newTestChatService(t, immediateRunner("Hi"))
	svc.responder = func(string) (string, error) {
		return "", errors.New("no agent available")
	}
	var payload map[string]string
	done := make(chan struct{})
	svc.emitFn = func(name string, data any) {
		if name != "conversation:error" {
			return
		}
		if values, ok := data.(map[string]string); ok {
			payload = values
		}
		select {
		case <-done:
		default:
			close(done)
		}
	}

	if _, err := svc.SendMessage("__default__", "hello", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for error event")
	}
	if payload["code"] != errorResponderFailed {
		t.Fatalf("unexpected error payload: %#v", payload)
	}
	if payload["conversationId"] != "__default__" || payload["message"] == "" {
		t.Fatalf("unexpected error payload: %#v", payload)
	}
}

func TestDeleteMessageEmitsConversationID(t *testing.T) {
	svc := newTestChatService(t, immediateRunner("Hi"))
	var mu sync.Mutex
	var deleted map[string]string
	done := make(chan struct{})
	svc.emitFn = func(name string, data any) {
		if name == "conversation:message-deleted" {
			if values, ok := data.(map[string]string); ok {
				mu.Lock()
				deleted = values
				mu.Unlock()
			}
		}
		if status, ok := data.(AgentStatusEvent); ok && status.Status == "idle" {
			select {
			case <-done:
			default:
				close(done)
			}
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
	mu.Lock()
	defer mu.Unlock()
	if deleted["conversationId"] != "__default__" || deleted["messageId"] == "" {
		t.Fatalf("unexpected deleted payload: %#v", deleted)
	}
}
