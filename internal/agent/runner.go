package agent

import (
	"context"
	"encoding/json"
	"fmt"
)

type StreamKind string

const (
	KindTextDelta StreamKind = "text_delta"
	KindDone      StreamKind = "done"
	KindError     StreamKind = "error"
)

type StreamEvent struct {
	Kind  StreamKind
	Delta string
	Err   error
}

type Client interface {
	Prompt(ctx context.Context, text string) error
	Events() <-chan json.RawMessage
	Close() error
}

type Runner struct {
	client Client
}

func NewRunner(client Client) *Runner {
	return &Runner{client: client}
}

func (r *Runner) Run(ctx context.Context, prompt string, emit func(StreamEvent)) error {
	if err := r.client.Prompt(ctx, prompt); err != nil {
		emit(StreamEvent{Kind: KindError, Err: err})
		return err
	}
	for {
		select {
		case raw, ok := <-r.client.Events():
			if !ok {
				emit(StreamEvent{Kind: KindDone})
				return nil
			}
			event, done, err := normalize(raw)
			if err != nil {
				emit(StreamEvent{Kind: KindError, Err: err})
				return err
			}
			if done {
				emit(StreamEvent{Kind: KindDone})
				return nil
			}
			if event != nil {
				emit(*event)
			}
		case <-ctx.Done():
			emit(StreamEvent{Kind: KindError, Err: ctx.Err()})
			return ctx.Err()
		}
	}
}

func normalize(raw json.RawMessage) (*StreamEvent, bool, error) {
	var envelope struct {
		Type                  string `json:"type"`
		AssistantMessageEvent *struct {
			Type  string `json:"type"`
			Delta string `json:"delta"`
		} `json:"assistantMessageEvent"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, false, fmt.Errorf("decode pi event: %w", err)
	}
	switch envelope.Type {
	case "agent_settled":
		return nil, true, nil
	case "agent_end":
		return nil, false, nil
	case "message_update":
		if envelope.AssistantMessageEvent != nil &&
			envelope.AssistantMessageEvent.Type == "text_delta" {
			return &StreamEvent{
				Kind:  KindTextDelta,
				Delta: envelope.AssistantMessageEvent.Delta,
			}, false, nil
		}
	}
	return nil, false, nil
}
