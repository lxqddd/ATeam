package agent

import (
	"context"
	"encoding/json"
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
