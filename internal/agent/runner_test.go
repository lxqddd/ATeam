package agent

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

type fakeClient struct {
	events chan json.RawMessage
}

func (f *fakeClient) Prompt(context.Context, string) error { return nil }
func (f *fakeClient) Events() <-chan json.RawMessage       { return f.events }
func (f *fakeClient) Close() error                         { return nil }

func TestRunnerEmitsTextDeltas(t *testing.T) {
	events := make(chan json.RawMessage, 4)
	events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"Hello "}}`)
	events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"world"}}`)
	events <- json.RawMessage(`{"type":"agent_settled"}`)
	close(events)

	runner := NewRunner(&fakeClient{events: events})
	var got []string
	err := runner.Run(context.Background(), "hi", func(event StreamEvent) {
		if event.Kind == KindTextDelta {
			got = append(got, event.Delta)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "Hello " || got[1] != "world" {
		t.Fatalf("unexpected deltas: %#v", got)
	}
}

func TestRunnerEmitsToolCalls(t *testing.T) {
	events := make(chan json.RawMessage, 2)
	events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"toolcall_end","toolCall":{"id":"c1","name":"read","arguments":{"path":"a.go"}}}}`)
	events <- json.RawMessage(`{"type":"agent_settled"}`)
	close(events)

	runner := NewRunner(&fakeClient{events: events})
	var calls []ToolCall
	err := runner.Run(context.Background(), "hi", func(event StreamEvent) {
		if event.Kind == KindToolCall && event.ToolCall != nil {
			calls = append(calls, *event.ToolCall)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0].Name != "read" ||
		!strings.Contains(calls[0].Arguments, `"path":"a.go"`) {
		t.Fatalf("unexpected tool calls: %#v", calls)
	}
}

func TestRunnerEmitsThinkingDeltas(t *testing.T) {
	events := make(chan json.RawMessage, 2)
	events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"thinking_delta","delta":"plan"}}`)
	events <- json.RawMessage(`{"type":"agent_settled"}`)
	close(events)

	runner := NewRunner(&fakeClient{events: events})
	var thinking []string
	err := runner.Run(context.Background(), "hi", func(event StreamEvent) {
		if event.Kind == KindThinkingDelta {
			thinking = append(thinking, event.Delta)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(thinking) != 1 || thinking[0] != "plan" {
		t.Fatalf("unexpected thinking: %#v", thinking)
	}
}

func TestRunnerEmitsToolResults(t *testing.T) {
	events := make(chan json.RawMessage, 3)
	events <- json.RawMessage(`{"type":"tool_execution_end","toolCallId":"c1","toolName":"read","result":{"content":[{"type":"text","text":"file body"}],"details":{"lines":4}},"isError":false}`)
	events <- json.RawMessage(`{"type":"agent_settled"}`)
	close(events)

	runner := NewRunner(&fakeClient{events: events})
	var results []ToolResult
	err := runner.Run(context.Background(), "hi", func(event StreamEvent) {
		if event.Kind == KindToolResult && event.ToolResult != nil {
			results = append(results, *event.ToolResult)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Name != "read" ||
		results[0].Content != "file body" || results[0].IsError {
		t.Fatalf("unexpected tool results: %#v", results)
	}
}

func TestRunnerPropagatesPromptError(t *testing.T) {
	runner := NewRunner(&failingClient{})
	var kinds []StreamKind
	err := runner.Run(context.Background(), "hi", func(event StreamEvent) {
		kinds = append(kinds, event.Kind)
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if len(kinds) != 1 || kinds[0] != KindError {
		t.Fatalf("unexpected events: %#v", kinds)
	}
}

type failingClient struct{}

func (f *failingClient) Prompt(context.Context, string) error { return errPrompt }
func (f *failingClient) Events() <-chan json.RawMessage       { return nil }
func (f *failingClient) Close() error                         { return nil }

var errPrompt = &promptError{}

type promptError struct{}

func (e *promptError) Error() string { return "prompt rejected" }
