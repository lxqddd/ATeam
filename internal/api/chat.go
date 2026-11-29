package api

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type ChatService struct {
	messages       *store.MessageRepo
	conversations  *store.ConversationRepo
	conversationID string
	responder      func(conversationID string) (string, error)
	newRunner      func(
		ctx context.Context, conversationID, agentID string,
	) (*agent.Runner, func(), error)
	emitFn func(name string, data any)
	mu     sync.Mutex
	active map[string]context.CancelFunc
}

func NewChatService(
	messages *store.MessageRepo,
	conversations *store.ConversationRepo,
	conversationID string,
	responder func(conversationID string) (string, error),
	newRunner func(
		ctx context.Context, conversationID, agentID string,
	) (*agent.Runner, func(), error),
) *ChatService {
	return &ChatService{
		messages:       messages,
		conversations:  conversations,
		conversationID: conversationID,
		responder:      responder,
		newRunner:      newRunner,
		emitFn:         emitEvent,
		active:         map[string]context.CancelFunc{},
	}
}

func emitEvent(name string, data any) {
	if app := application.Get(); app != nil {
		app.Event.Emit(name, data)
	}
}

type Message struct {
	ID        string `json:"id"`
	Role      string `json:"role"`
	AgentID   string `json:"agentId,omitempty"`
	Content   string `json:"content"`
	Status    string `json:"status"`
	Error     string `json:"error,omitempty"`
	Seq       int64  `json:"seq"`
	CreatedAt string `json:"createdAt"`
}

type Delta struct {
	MessageID string `json:"messageId"`
	Kind      string `json:"kind"`
	Delta     string `json:"delta"`
}

func toAPIMessage(message store.Message) Message {
	return Message{
		ID:        message.ID,
		Role:      message.Role,
		AgentID:   message.AgentID,
		Content:   message.Content,
		Status:    message.Status,
		Error:     message.Error,
		Seq:       message.Seq,
		CreatedAt: message.CreatedAt,
	}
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

func (s *ChatService) SendMessage(text string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("message is empty")
	}
	if len([]rune(text)) > 32000 {
		return "", fmt.Errorf("message exceeds 32000 characters")
	}
	agentID, err := s.responder(s.conversationID)
	if err != nil {
		return "", err
	}

	user, err := s.messages.Create(
		s.conversationID, "user", "", text, "done",
	)
	if err != nil {
		return "", err
	}
	if s.conversations != nil {
		_, _ = s.conversations.SetTitleIfEmpty(s.conversationID, text)
		_ = s.conversations.Touch(s.conversationID)
	}
	reply, err := s.messages.Create(
		s.conversationID, "agent", agentID, "", "streaming",
	)
	if err != nil {
		return "", err
	}

	s.emitFn("conversation:message-created", toAPIMessage(user))
	s.emitFn("conversation:message-created", toAPIMessage(reply))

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
		runErr := runner.Run(ctx, text, func(event agent.StreamEvent) {
			if event.Kind != agent.KindTextDelta {
				return
			}
			content.WriteString(event.Delta)
			s.emitFn("conversation:message-delta", Delta{
				MessageID: reply.ID, Kind: "text", Delta: event.Delta,
			})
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
		_ = s.messages.Update(reply.ID, content.String(), status, errText)
		if s.conversations != nil {
			_ = s.conversations.Touch(s.conversationID)
		}
		reply.Content = content.String()
		reply.Status = status
		reply.Error = errText
		s.emitFn("conversation:message-updated", toAPIMessage(reply))
	}()

	return user.ID, nil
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
