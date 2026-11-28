package api

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type ChatService struct {
	newRunner func(ctx context.Context) (*agent.Runner, func(), error)
	emitFn    func(name string, data any)
	mu        sync.Mutex
	active    map[string]context.CancelFunc
}

func NewChatService(
	newRunner func(ctx context.Context) (*agent.Runner, func(), error),
) *ChatService {
	return &ChatService{
		newRunner: newRunner,
		emitFn:    emitEvent,
		active:    map[string]context.CancelFunc{},
	}
}

func emitEvent(name string, data any) {
	if app := application.Get(); app != nil {
		app.Event.Emit(name, data)
	}
}

type Message struct {
	ID      string `json:"id"`
	Role    string `json:"role"`
	Content string `json:"content"`
	Status  string `json:"status"`
	Error   string `json:"error,omitempty"`
}

type Delta struct {
	MessageID string `json:"messageId"`
	Kind      string `json:"kind"`
	Delta     string `json:"delta"`
}

func (s *ChatService) SendMessage(text string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("message is empty")
	}
	if len([]rune(text)) > 32000 {
		return "", fmt.Errorf("message exceeds 32000 characters")
	}

	userID := uuid.NewString()
	agentID := uuid.NewString()

	s.emitFn("conversation:message-created", Message{
		ID: userID, Role: "user", Content: text, Status: "done",
	})
	s.emitFn("conversation:message-created", Message{
		ID: agentID, Role: "agent", Status: "streaming",
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	s.mu.Lock()
	s.active[agentID] = cancel
	s.mu.Unlock()

	go func() {
		defer func() {
			cancel()
			s.mu.Lock()
			delete(s.active, agentID)
			s.mu.Unlock()
		}()

		runner, closeFn, err := s.newRunner(ctx)
		if err != nil {
			s.emitFn("conversation:message-updated", Message{
				ID: agentID, Role: "agent", Status: "error", Error: err.Error(),
			})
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
				MessageID: agentID, Kind: "text", Delta: event.Delta,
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
		s.emitFn("conversation:message-updated", Message{
			ID: agentID, Role: "agent", Content: content.String(),
			Status: status, Error: errText,
		})
	}()

	return userID, nil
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
