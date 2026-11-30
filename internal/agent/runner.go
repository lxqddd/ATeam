package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type StreamKind string

const (
	KindTextDelta     StreamKind = "text_delta"
	KindThinkingDelta StreamKind = "thinking_delta"
	KindToolCall      StreamKind = "tool_call"
	KindToolResult    StreamKind = "tool_result"
	KindUsage         StreamKind = "usage"
	KindDone          StreamKind = "done"
	KindError         StreamKind = "error"
)

type ToolCall struct {
	ID        string
	Name      string
	Arguments string
}

type ToolResult struct {
	CallID  string
	Name    string
	Content string
	IsError bool
}

type Usage struct {
	Input      int64
	Output     int64
	CacheRead  int64
	CacheWrite int64
	Total      int64
	Cost       float64
}

type SessionStats struct {
	Tokens       Usage         `json:"tokens"`
	Cost         float64       `json:"cost"`
	ContextUsage *ContextUsage `json:"contextUsage"`
}

type ContextUsage struct {
	Tokens        *int64   `json:"tokens"`
	ContextWindow int64    `json:"contextWindow"`
	Percent       *float64 `json:"percent"`
}

type StreamEvent struct {
	Kind       StreamKind
	Delta      string
	ToolCall   *ToolCall
	ToolResult *ToolResult
	Usage      *Usage
	Err        error
}

type Client interface {
	Prompt(ctx context.Context, text string) error
	Events() <-chan json.RawMessage
	Call(ctx context.Context, command string) (json.RawMessage, error)
	ExitError() error
	Close() error
}

type Runner struct {
	client Client
}

func NewRunner(client Client) *Runner {
	return &Runner{client: client}
}

func (r *Runner) Stats(ctx context.Context) (*SessionStats, error) {
	data, err := r.client.Call(ctx, "get_session_stats")
	if err != nil {
		return nil, err
	}
	var stats SessionStats
	if err := json.Unmarshal(data, &stats); err != nil {
		return nil, fmt.Errorf("decode session stats: %w", err)
	}
	return &stats, nil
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
				if err := ctx.Err(); err != nil {
					emit(StreamEvent{Kind: KindError, Err: err})
					return err
				}
				err := fmt.Errorf("pi event stream ended before agent_settled")
				if exitErr := r.client.ExitError(); exitErr != nil {
					err = fmt.Errorf("pi event stream ended before agent_settled: %w", exitErr)
				}
				emit(StreamEvent{Kind: KindError, Err: err})
				return err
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
		Type       string          `json:"type"`
		ToolCallID string          `json:"toolCallId"`
		ToolName   string          `json:"toolName"`
		Result     json.RawMessage `json:"result"`
		IsError    bool            `json:"isError"`
		Message    *struct {
			Role  string `json:"role"`
			Usage *struct {
				Input      int64 `json:"input"`
				Output     int64 `json:"output"`
				CacheRead  int64 `json:"cacheRead"`
				CacheWrite int64 `json:"cacheWrite"`
				Total      int64 `json:"totalTokens"`
				Cost       struct {
					Total float64 `json:"total"`
				} `json:"cost"`
			} `json:"usage"`
		} `json:"message"`
		AssistantMessageEvent *struct {
			Type  string `json:"type"`
			Delta string `json:"delta"`
			Tool  *struct {
				ID        string          `json:"id"`
				Name      string          `json:"name"`
				Arguments json.RawMessage `json:"arguments"`
			} `json:"toolCall"`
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
	case "message_end":
		if envelope.Message == nil || envelope.Message.Role != "assistant" ||
			envelope.Message.Usage == nil {
			return nil, false, nil
		}
		used := envelope.Message.Usage
		if used.Total == 0 && used.Input == 0 && used.Output == 0 {
			return nil, false, nil
		}
		return &StreamEvent{Kind: KindUsage, Usage: &Usage{
			Input:      used.Input,
			Output:     used.Output,
			CacheRead:  used.CacheRead,
			CacheWrite: used.CacheWrite,
			Total:      used.Total,
			Cost:       used.Cost.Total,
		}}, false, nil
	case "tool_execution_end":
		return &StreamEvent{Kind: KindToolResult, ToolResult: &ToolResult{
			CallID:  envelope.ToolCallID,
			Name:    envelope.ToolName,
			Content: toolResultText(envelope.Result),
			IsError: envelope.IsError,
		}}, false, nil
	case "message_update":
		event := envelope.AssistantMessageEvent
		if event == nil {
			return nil, false, nil
		}
		switch event.Type {
		case "text_delta":
			return &StreamEvent{Kind: KindTextDelta, Delta: event.Delta}, false, nil
		case "thinking_delta":
			return &StreamEvent{Kind: KindThinkingDelta, Delta: event.Delta}, false, nil
		case "toolcall_end":
			if event.Tool == nil || event.Tool.Name == "" {
				return nil, false, nil
			}
			return &StreamEvent{Kind: KindToolCall, ToolCall: &ToolCall{
				ID:        event.Tool.ID,
				Name:      event.Tool.Name,
				Arguments: string(event.Tool.Arguments),
			}}, false, nil
		}
	}
	return nil, false, nil
}

func toolResultText(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var payload struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Details json.RawMessage `json:"details"`
	}
	if err := json.Unmarshal(raw, &payload); err == nil {
		texts := make([]string, 0, len(payload.Content))
		for _, content := range payload.Content {
			if content.Type == "text" && content.Text != "" {
				texts = append(texts, content.Text)
			}
		}
		if len(texts) > 0 {
			return strings.Join(texts, "\n")
		}
		if len(payload.Details) > 0 && string(payload.Details) != "null" {
			return string(payload.Details)
		}
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return text
	}
	return string(raw)
}
