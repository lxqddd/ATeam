package agent

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type fakeClient struct {
	events chan json.RawMessage
	stats  json.RawMessage
}

func (f *fakeClient) Prompt(context.Context, string) error { return nil }
func (f *fakeClient) Events() <-chan json.RawMessage       { return f.events }
func (f *fakeClient) ExitError() error                     { return nil }
func (f *fakeClient) Close() error                         { return nil }
func (f *fakeClient) Call(context.Context, string) (json.RawMessage, error) {
	return f.stats, nil
}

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

func TestRunnerErrorsWhenEventStreamEndsWithoutSettled(t *testing.T) {
	events := make(chan json.RawMessage, 1)
	events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"partial"}}`)
	close(events)

	runner := NewRunner(&fakeClient{events: events})
	var kinds []StreamKind
	err := runner.Run(context.Background(), "hi", func(event StreamEvent) {
		kinds = append(kinds, event.Kind)
	})
	if err == nil {
		t.Fatal("expected error when events end before agent_settled")
	}
	if !strings.Contains(err.Error(), "agent_settled") {
		t.Fatalf("error should mention agent_settled: %v", err)
	}
	for _, kind := range kinds {
		if kind == KindDone {
			t.Fatalf("unexpected done event: %#v", kinds)
		}
	}
	if last := kinds[len(kinds)-1]; last != KindError {
		t.Fatalf("last kind = %q, want error", last)
	}
}

type exitCauseClient struct {
	fakeClient
	exitErr error
}

func (c *exitCauseClient) ExitError() error { return c.exitErr }

func TestRunnerIncludesExitCause(t *testing.T) {
	events := make(chan json.RawMessage)
	close(events)
	cause := errors.New("exit status 7")
	runner := NewRunner(&exitCauseClient{
		fakeClient: fakeClient{events: events},
		exitErr:    cause,
	})
	err := runner.Run(context.Background(), "hi", func(StreamEvent) {})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, cause) {
		t.Fatalf("error should wrap exit cause: %v", err)
	}
}

func TestRunnerPrefersCancellationWhenStreamCloses(t *testing.T) {
	for i := 0; i < 200; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		events := make(chan json.RawMessage)
		runner := NewRunner(&fakeClient{events: events})
		cancel()
		close(events)

		err := runner.Run(ctx, "hi", func(StreamEvent) {})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("run %d: err = %v, want context.Canceled", i, err)
		}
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

func TestRunnerEmitsUsage(t *testing.T) {
	events := make(chan json.RawMessage, 2)
	events <- json.RawMessage(`{"type":"message_end","message":{"role":"assistant","usage":{"input":10,"output":5,"cacheRead":2,"cacheWrite":1,"totalTokens":18,"cost":{"total":0.002}}}}`)
	events <- json.RawMessage(`{"type":"agent_settled"}`)
	close(events)

	runner := NewRunner(&fakeClient{events: events})
	var usage *Usage
	err := runner.Run(context.Background(), "hi", func(event StreamEvent) {
		if event.Kind == KindUsage {
			usage = event.Usage
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if usage == nil || usage.Total != 18 || usage.Input != 10 ||
		usage.CacheRead != 2 || usage.Cost != 0.002 {
		t.Fatalf("unexpected usage: %#v", usage)
	}
}

func TestRunnerReadsSessionStats(t *testing.T) {
	client := &fakeClient{stats: json.RawMessage(
		`{"tokens":{"input":100,"output":20,"total":120},"cost":0.5,"contextUsage":{"tokens":500,"contextWindow":1000,"percent":50}}`,
	)}
	runner := NewRunner(client)
	stats, err := runner.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.Tokens.Total != 120 || stats.Cost != 0.5 ||
		stats.ContextUsage == nil || stats.ContextUsage.Percent == nil ||
		*stats.ContextUsage.Percent != 50 {
		t.Fatalf("unexpected stats: %#v", stats)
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
func (f *failingClient) ExitError() error                     { return nil }
func (f *failingClient) Close() error                         { return nil }
func (f *failingClient) Call(context.Context, string) (json.RawMessage, error) {
	return nil, nil
}

var errPrompt = &promptError{}

type promptError struct{}

func (e *promptError) Error() string { return "prompt rejected" }
