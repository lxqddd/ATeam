package api

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/lxqddd/ATeam/internal/agent"
)

type fakeAgentClient struct {
	events chan json.RawMessage
}

func (f *fakeAgentClient) Prompt(context.Context, string) error { return nil }
func (f *fakeAgentClient) Events() <-chan json.RawMessage       { return f.events }
func (f *fakeAgentClient) Close() error                         { return nil }

func TestSendMessageStreamsAndCompletes(t *testing.T) {
	events := make(chan json.RawMessage, 4)
	events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"Hi"}}`)
	events <- json.RawMessage(`{"type":"agent_settled"}`)
	close(events)

	svc := NewChatService(func(context.Context) (*agent.Runner, func(), error) {
		return agent.NewRunner(&fakeAgentClient{events: events}), func() {}, nil
	})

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

	if _, err := svc.SendMessage("hello"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for completion")
	}

	mu.Lock()
	defer mu.Unlock()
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
}

func TestStopMessageMarksStopped(t *testing.T) {
	events := make(chan json.RawMessage)
	svc := NewChatService(func(context.Context) (*agent.Runner, func(), error) {
		return agent.NewRunner(&fakeAgentClient{events: events}), func() {}, nil
	})

	var agentID string
	stopped := make(chan struct{})
	svc.emitFn = func(name string, data any) {
		if message, ok := data.(Message); ok {
			if message.Role == "agent" && message.Status == "streaming" {
				agentID = message.ID
			}
			if message.Role == "agent" && message.Status == "stopped" {
				close(stopped)
			}
		}
	}

	if _, err := svc.SendMessage("hello"); err != nil {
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
}
