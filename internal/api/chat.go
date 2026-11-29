package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const routeTimeout = 20 * time.Second

type ChatOptions struct {
	Messages       *store.MessageRepo
	Conversations  *store.ConversationRepo
	ConversationID string
	Responder      func(conversationID string) (string, error)
	NewRunner      func(
		ctx context.Context, conversationID, agentID string,
	) (*agent.Runner, func(), error)
	Members func(conversationID string) ([]store.Agent, error)
	Router  func(ctx context.Context, prompt string) (string, error)
	Cursor  func(conversationID, agentID string) (int64, error)
	Advance func(conversationID, agentID string, seq int64) error
}

type ChatService struct {
	messages       *store.MessageRepo
	conversations  *store.ConversationRepo
	conversationID string
	responder      func(conversationID string) (string, error)
	newRunner      func(
		ctx context.Context, conversationID, agentID string,
	) (*agent.Runner, func(), error)
	members func(conversationID string) ([]store.Agent, error)
	router  func(ctx context.Context, prompt string) (string, error)
	cursor  func(conversationID, agentID string) (int64, error)
	advance func(conversationID, agentID string, seq int64) error
	emitFn  func(name string, data any)
	mu      sync.Mutex
	active  map[string]context.CancelFunc
}

func NewChatService(opts ChatOptions) *ChatService {
	return &ChatService{
		messages:       opts.Messages,
		conversations:  opts.Conversations,
		conversationID: opts.ConversationID,
		responder:      opts.Responder,
		newRunner:      opts.NewRunner,
		members:        opts.Members,
		router:         opts.Router,
		cursor:         opts.Cursor,
		advance:        opts.Advance,
		emitFn:         emitEvent,
		active:         map[string]context.CancelFunc{},
	}
}

func emitEvent(name string, data any) {
	if app := application.Get(); app != nil {
		app.Event.Emit(name, data)
	}
}

type MessageRoute struct {
	Action   string   `json:"action"`
	Targets  []string `json:"targets,omitempty"`
	Reason   string   `json:"reason,omitempty"`
	Fallback bool     `json:"fallback,omitempty"`
	Error    string   `json:"error,omitempty"`
}

type Message struct {
	ID          string        `json:"id"`
	Role        string        `json:"role"`
	AgentID     string        `json:"agentId,omitempty"`
	Content     string        `json:"content"`
	ContentJSON string        `json:"contentJson,omitempty"`
	Status      string        `json:"status"`
	Error       string        `json:"error,omitempty"`
	Seq         int64         `json:"seq"`
	Route       *MessageRoute `json:"route,omitempty"`
	CreatedAt   string        `json:"createdAt"`
}

type Delta struct {
	MessageID string `json:"messageId"`
	Kind      string `json:"kind"`
	Delta     string `json:"delta"`
}

type RoutingEvent struct {
	ConversationID string   `json:"conversationId"`
	UserMessageID  string   `json:"userMessageId"`
	Status         string   `json:"status"`
	Action         string   `json:"action,omitempty"`
	Targets        []string `json:"targets,omitempty"`
	Reason         string   `json:"reason,omitempty"`
	Fallback       bool     `json:"fallback,omitempty"`
}

func toAPIMessage(message store.Message) Message {
	out := Message{
		ID:          message.ID,
		Role:        message.Role,
		AgentID:     message.AgentID,
		Content:     message.Content,
		ContentJSON: message.ContentJSON,
		Status:      message.Status,
		Error:       message.Error,
		Seq:         message.Seq,
		CreatedAt:   message.CreatedAt,
	}
	if message.RouteJSON != "" {
		var route MessageRoute
		if err := json.Unmarshal([]byte(message.RouteJSON), &route); err == nil {
			out.Route = &route
		}
	}
	return out
}

func (s *ChatService) GetMessages() ([]Message, error) {
	rows, err := s.messages.List(s.conversationID)
	if err != nil {
		return nil, err
	}
	out := make([]Message, 0, len(rows))
	for _, row := range rows {
		out = append(out, toAPIMessage(row))
	}
	return out, nil
}

func (s *ChatService) routingEnabled() bool {
	return s.members != nil && s.router != nil
}

func (s *ChatService) SendMessage(text string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("message is empty")
	}
	if len([]rune(text)) > 32000 {
		return "", fmt.Errorf("message exceeds 32000 characters")
	}

	if !s.routingEnabled() {
		agentID, err := s.responder(s.conversationID)
		if err != nil {
			return "", err
		}
		user, err := s.createUserMessage(text)
		if err != nil {
			return "", err
		}
		reply, err := s.createReplyMessage(agentID)
		if err != nil {
			return "", err
		}
		s.runReply(reply, agentID, text)
		return user.ID, nil
	}

	user, err := s.createUserMessage(text)
	if err != nil {
		return "", err
	}
	go s.dispatch(user, text)
	return user.ID, nil
}

func (s *ChatService) createUserMessage(text string) (store.Message, error) {
	user, err := s.messages.Create(
		s.conversationID, "user", "", text, "done",
	)
	if err != nil {
		return store.Message{}, err
	}
	if s.conversations != nil {
		_, _ = s.conversations.SetTitleIfEmpty(s.conversationID, text)
		_ = s.conversations.Touch(s.conversationID)
	}
	s.emitFn("conversation:message-created", toAPIMessage(user))
	return user, nil
}

func (s *ChatService) createReplyMessage(agentID string) (store.Message, error) {
	reply, err := s.messages.Create(
		s.conversationID, "agent", agentID, "", "streaming",
	)
	if err != nil {
		return store.Message{}, err
	}
	s.emitFn("conversation:message-created", toAPIMessage(reply))
	return reply, nil
}

func (s *ChatService) dispatch(user store.Message, text string) {
	s.emitFn("conversation:routing", RoutingEvent{
		ConversationID: s.conversationID,
		UserMessageID:  user.ID,
		Status:         "started",
	})

	route := s.decideRoute(user, text)
	if payload, err := json.Marshal(route); err == nil {
		_ = s.messages.SetRoute(user.ID, string(payload))
	}
	s.emitFn("conversation:routing", RoutingEvent{
		ConversationID: s.conversationID,
		UserMessageID:  user.ID,
		Status:         "done",
		Action:         route.Action,
		Targets:        route.Targets,
		Reason:         route.Reason,
		Fallback:       route.Fallback,
	})

	agentID := route.target()
	reply, err := s.createReplyMessage(agentID)
	if err != nil {
		s.emitFn("conversation:error", map[string]string{
			"conversationId": s.conversationID,
			"message":        err.Error(),
		})
		return
	}
	s.runReply(reply, agentID, text)
}

func (r MessageRoute) target() string {
	if r.Action == "delegate" && len(r.Targets) > 0 {
		return r.Targets[0]
	}
	return "__lead__"
}

func (s *ChatService) decideRoute(user store.Message, text string) MessageRoute {
	members, err := s.members(s.conversationID)
	if err != nil {
		return fallbackRoute("读取团队成员失败，由主 Agent 回答", err)
	}
	names := map[string]string{}
	roster := make([]store.Agent, 0, len(members))
	for _, member := range members {
		names[member.ID] = member.Name
		if member.Enabled && !member.IsSystem && member.ModelID != "" {
			roster = append(roster, member)
		}
	}
	if names["__lead__"] == "" {
		names["__lead__"] = "主 Agent"
	}
	if len(roster) == 0 {
		return MessageRoute{
			Action:   "answer",
			Reason:   "团队暂无可用成员，由主 Agent 回答",
			Fallback: true,
		}
	}

	recent, err := s.messages.List(s.conversationID)
	if err != nil {
		return fallbackRoute("读取会话历史失败，由主 Agent 回答", err)
	}
	history := make([]store.Message, 0, len(recent))
	for _, message := range recent {
		if message.Seq < user.Seq {
			history = append(history, message)
		}
	}
	previous, _ := s.messages.LastAgentID(s.conversationID)
	prompt := BuildRouterPrompt(roster, history, names, text, previous)

	ctx, cancel := context.WithTimeout(context.Background(), routeTimeout)
	defer cancel()
	reply, err := s.router(ctx, prompt)
	if err != nil {
		return fallbackRoute("路由不可用，由主 Agent 回答", err)
	}

	valid := make(map[string]bool, len(roster))
	for _, member := range roster {
		valid[member.ID] = true
	}
	decision, err := ParseRouteDecision(reply, valid)
	if err != nil {
		return fallbackRoute("路由结果无效，由主 Agent 回答", err)
	}
	return MessageRoute{
		Action:  decision.Action,
		Targets: decision.Targets,
		Reason:  decision.Reason,
	}
}

func fallbackRoute(reason string, err error) MessageRoute {
	route := MessageRoute{Action: "answer", Reason: reason, Fallback: true}
	if err != nil {
		route.Error = err.Error()
	}
	return route
}

func (s *ChatService) runReply(reply store.Message, agentID, fallbackText string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	s.mu.Lock()
	s.active[reply.ID] = cancel
	s.mu.Unlock()

	go func() {
		defer func() {
			cancel()
			s.mu.Lock()
			delete(s.active, reply.ID)
			s.mu.Unlock()
		}()

		prompt, maxSeq := s.transcriptPrompt(agentID, fallbackText)
		runner, closeFn, err := s.newRunner(ctx, s.conversationID, agentID)
		if err != nil {
			_ = s.messages.Update(reply.ID, "", "error", err.Error())
			reply.Status = "error"
			reply.Error = err.Error()
			s.emitFn("conversation:message-updated", toAPIMessage(reply))
			return
		}
		defer closeFn()

		var content strings.Builder
		var toolCalls []agent.ToolCall
		runErr := runner.Run(ctx, prompt, func(event agent.StreamEvent) {
			switch event.Kind {
			case agent.KindTextDelta:
				content.WriteString(event.Delta)
				s.emitFn("conversation:message-delta", Delta{
					MessageID: reply.ID, Kind: "text", Delta: event.Delta,
				})
			case agent.KindToolCall:
				if event.ToolCall != nil {
					toolCalls = append(toolCalls, *event.ToolCall)
				}
			}
		})

		status := "done"
		errText := ""
		if runErr != nil {
			if ctx.Err() == context.Canceled {
				status = "stopped"
			} else {
				status = "error"
				errText = runErr.Error()
			}
		}
		_ = s.messages.UpdateParts(
			reply.ID, content.String(), contentPartsJSON(content.String(), toolCalls),
			status, errText,
		)
		if runErr == nil && s.advance != nil && maxSeq > 0 {
			_ = s.advance(s.conversationID, agentID, maxSeq)
		}
		if s.conversations != nil {
			_ = s.conversations.Touch(s.conversationID)
		}
		reply.Content = content.String()
		reply.Status = status
		reply.Error = errText
		s.emitFn("conversation:message-updated", toAPIMessage(reply))
	}()
}

func (s *ChatService) transcriptPrompt(agentID, fallbackText string) (string, int64) {
	if s.members == nil || s.cursor == nil {
		return fallbackText, 0
	}
	cursor, err := s.cursor(s.conversationID, agentID)
	if err != nil {
		cursor = 0
	}
	rows, err := s.messages.List(s.conversationID)
	if err != nil {
		return fallbackText, 0
	}
	members, err := s.members(s.conversationID)
	if err != nil {
		return fallbackText, 0
	}

	names := make(map[string]string, len(members)+1)
	targetName, targetRole := "主 Agent", "主 Agent"
	for _, member := range members {
		names[member.ID] = member.Name
		if member.ID == agentID {
			targetName = member.Name
			if member.Role != "" {
				targetRole = member.Role
			}
		}
	}
	if names["__lead__"] == "" {
		names["__lead__"] = "主 Agent"
	}

	transcript := BuildTranscript(
		rows, names, agentID, cursor, targetName, targetRole,
	)
	if strings.TrimSpace(transcript.Text) == "" {
		return fallbackText, transcript.MaxSeq
	}
	return transcript.Text, transcript.MaxSeq
}

type messagePart struct {
	Type      string          `json:"type"`
	Text      string          `json:"text,omitempty"`
	Name      string          `json:"name,omitempty"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}

func contentPartsJSON(text string, calls []agent.ToolCall) string {
	parts := make([]messagePart, 0, len(calls)+1)
	if text != "" {
		parts = append(parts, messagePart{Type: "text", Text: text})
	}
	for _, call := range calls {
		args := json.RawMessage(call.Arguments)
		if len(args) == 0 || !json.Valid(args) {
			args = json.RawMessage(`{}`)
		}
		parts = append(parts, messagePart{
			Type: "toolCall", Name: call.Name, Arguments: args,
		})
	}
	encoded, err := json.Marshal(parts)
	if err != nil {
		return "[]"
	}
	return string(encoded)
}

func (s *ChatService) StopMessage(messageID string) error {
	s.mu.Lock()
	cancel := s.active[messageID]
	s.mu.Unlock()
	if cancel == nil {
		return fmt.Errorf("message is not streaming: %s", messageID)
	}
	cancel()
	return nil
}

func (s *ChatService) DeleteMessage(messageID string) error {
	if err := s.messages.SoftDelete(messageID); err != nil {
		return err
	}
	s.emitFn("conversation:message-deleted", map[string]string{
		"messageId": messageID,
	})
	return nil
}
