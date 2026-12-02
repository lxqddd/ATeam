package chat

import (
	"encoding/json"

	"github.com/lxqddd/ATeam/internal/store"
)

type MessageRoute struct {
	Action   string   `json:"action"`
	Targets  []string `json:"targets,omitempty"`
	Reason   string   `json:"reason,omitempty"`
	Fallback bool     `json:"fallback,omitempty"`
	Rerouted bool     `json:"rerouted,omitempty"`
	Error    string   `json:"error,omitempty"`
}

type MessageUsage struct {
	Input      int64   `json:"input"`
	Output     int64   `json:"output"`
	CacheRead  int64   `json:"cacheRead"`
	CacheWrite int64   `json:"cacheWrite"`
	Total      int64   `json:"total"`
	Cost       float64 `json:"cost"`
}

type Message struct {
	ID             string        `json:"id"`
	ConversationID string        `json:"conversationId"`
	Role           string        `json:"role"`
	AgentID        string        `json:"agentId,omitempty"`
	Content        string        `json:"content"`
	ContentJSON    string        `json:"contentJson,omitempty"`
	Status         string        `json:"status"`
	Error          string        `json:"error,omitempty"`
	Seq            int64         `json:"seq"`
	Route          *MessageRoute `json:"route,omitempty"`
	Usage          *MessageUsage `json:"usage,omitempty"`
	CreatedAt      string        `json:"createdAt"`
}

type Delta struct {
	ConversationID string `json:"conversationId"`
	MessageID      string `json:"messageId"`
	Kind           string `json:"kind"`
	Delta          string `json:"delta"`
}

// UnreadEvent reports the unread agent-message count of a conversation.
type UnreadEvent struct {
	ConversationID string `json:"conversationId"`
	Count          int    `json:"count"`
}

type RoutingEvent struct {
	ConversationID string   `json:"conversationId"`
	UserMessageID  string   `json:"userMessageId"`
	Status         string   `json:"status"`
	Action         string   `json:"action,omitempty"`
	Targets        []string `json:"targets,omitempty"`
	Reason         string   `json:"reason,omitempty"`
	Fallback       bool     `json:"fallback,omitempty"`
	Rerouted       bool     `json:"rerouted,omitempty"`
}

type ToolConfirmationEvent struct {
	ConversationID string `json:"conversationId"`
	AgentID        string `json:"agentId"`
	MessageID      string `json:"messageId"`
}

type MessagePartEvent struct {
	MessageID string      `json:"messageId"`
	Part      messagePart `json:"part"`
}

type UsageEvent struct {
	ConversationID string `json:"conversationId"`
	AgentID        string `json:"agentId"`
}

type AgentStatusEvent struct {
	ConversationID string `json:"conversationId"`
	AgentID        string `json:"agentId"`
	Status         string `json:"status"`
}

// emitAgentStatus reports an agent's run state for the conversation team
// panel: thinking while generating, tool while a tool call runs, and idle or
// error when the run settles.
func (s *ChatService) emitAgentStatus(conversationID, agentID, status string) {
	s.emitFn("conversation:agent-status", AgentStatusEvent{
		ConversationID: conversationID,
		AgentID:        agentID,
		Status:         status,
	})
}

func toAPIMessage(message store.Message) Message {
	out := Message{
		ID:             message.ID,
		ConversationID: message.ConversationID,
		Role:           message.Role,
		AgentID:        message.AgentID,
		Content:        message.Content,
		ContentJSON:    message.ContentJSON,
		Status:         message.Status,
		Error:          message.Error,
		Seq:            message.Seq,
		CreatedAt:      message.CreatedAt,
	}
	if message.RouteJSON != "" {
		var route MessageRoute
		if err := json.Unmarshal([]byte(message.RouteJSON), &route); err == nil {
			out.Route = &route
		}
	}
	if message.UsageJSON != "" {
		var usage MessageUsage
		if err := json.Unmarshal([]byte(message.UsageJSON), &usage); err == nil {
			out.Usage = &usage
		}
	}
	return out
}
