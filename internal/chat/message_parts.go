package chat

import (
	"encoding/json"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/store"
)

func addUsage(total, next agent.Usage) agent.Usage {
	total.Input += next.Input
	total.Output += next.Output
	total.CacheRead += next.CacheRead
	total.CacheWrite += next.CacheWrite
	total.Total += next.Total
	total.Cost += next.Cost
	return total
}

func messageUsageJSON(usage agent.Usage) string {
	if usage.Total == 0 && usage.Input == 0 && usage.Output == 0 &&
		usage.Cost == 0 {
		return ""
	}
	encoded, err := json.Marshal(MessageUsage{
		Input: usage.Input, Output: usage.Output,
		CacheRead: usage.CacheRead, CacheWrite: usage.CacheWrite,
		Total: usage.Total, Cost: usage.Cost,
	})
	if err != nil {
		return ""
	}
	return string(encoded)
}

type messagePart struct {
	Type      string          `json:"type"`
	ID        string          `json:"id,omitempty"`
	Text      string          `json:"text,omitempty"`
	Name      string          `json:"name,omitempty"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
	Content   string          `json:"content,omitempty"`
	IsError   bool            `json:"isError,omitempty"`
}

func contentPartsJSON(
	text, thinking string,
	calls []agent.ToolCall,
	results []agent.ToolResult,
) string {
	parts := make([]messagePart, 0, len(calls)+len(results)+2)
	if thinking != "" {
		parts = append(parts, messagePart{
			Type: "thinking", Content: truncateText(thinking, 16000),
		})
	}
	if text != "" {
		parts = append(parts, messagePart{Type: "text", Text: text})
	}
	remaining := append([]agent.ToolResult(nil), results...)
	for _, call := range calls {
		args := json.RawMessage(call.Arguments)
		if len(args) == 0 || !json.Valid(args) {
			args = json.RawMessage(`{}`)
		}
		parts = append(parts, messagePart{
			Type: "toolCall", ID: call.ID, Name: call.Name, Arguments: args,
		})
		for index, result := range remaining {
			if result.CallID != "" && result.CallID == call.ID {
				parts = append(parts, toolResultPart(result))
				remaining = append(remaining[:index], remaining[index+1:]...)
				break
			}
		}
	}
	for _, result := range remaining {
		parts = append(parts, toolResultPart(result))
	}
	encoded, err := json.Marshal(parts)
	if err != nil {
		return "[]"
	}
	return string(encoded)
}

func toolResultPart(result agent.ToolResult) messagePart {
	return messagePart{
		Type:    "toolResult",
		ID:      result.CallID,
		Name:    result.Name,
		Content: truncateText(result.Content, 8000),
		IsError: result.IsError,
	}
}

func truncateText(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit]) + "…"
}

func buildToolLogs(
	conversationID, agentID, messageID string,
	calls []agent.ToolCall,
	results []agent.ToolResult,
) []store.ToolLog {
	logs := make([]store.ToolLog, 0, len(calls)+len(results))
	remaining := append([]agent.ToolResult(nil), results...)
	for _, call := range calls {
		log := store.ToolLog{
			ConversationID: conversationID,
			AgentID:        agentID,
			MessageID:      messageID,
			ToolCallID:     call.ID,
			ToolName:       call.Name,
			Arguments:      truncateText(call.Arguments, 8000),
		}
		for index, result := range remaining {
			if result.CallID != "" && result.CallID == call.ID {
				log.Result = truncateText(result.Content, 8000)
				log.IsError = result.IsError
				remaining = append(remaining[:index], remaining[index+1:]...)
				break
			}
		}
		logs = append(logs, log)
	}
	for _, result := range remaining {
		logs = append(logs, store.ToolLog{
			ConversationID: conversationID,
			AgentID:        agentID,
			MessageID:      messageID,
			ToolCallID:     result.CallID,
			ToolName:       result.Name,
			Result:         truncateText(result.Content, 8000),
			IsError:        result.IsError,
		})
	}
	return logs
}
