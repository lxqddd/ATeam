package chat

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	routeTimeout = 20 * time.Second
	runTimeout   = 5 * time.Minute
	leadAgentID  = "__lead__"
)

type ChatOptions struct {
	Messages       *store.MessageRepo
	Conversations  *store.ConversationRepo
	ConversationID string
	Responder      func(conversationID string) (string, error)
	NewRunner      func(
		ctx context.Context, conversationID, agentID string,
	) (*agent.Runner, func(), error)
	Members           func(conversationID string) ([]store.Agent, error)
	Router            func(ctx context.Context, conversationID, prompt string) (string, error)
	Cursor            func(conversationID, agentID string) (int64, error)
	Advance           func(conversationID, agentID string, seq int64) error
	ResetSession      func(conversationID, agentID string) error
	ToolsConfirmed    func(conversationID, agentID string) (bool, error)
	SetToolsConfirmed func(conversationID, agentID string) error
	RecordToolLogs    func(logs []store.ToolLog) error
	SessionStats      func(
		ctx context.Context, runner *agent.Runner,
	) (*agent.SessionStats, error)
	RecordAgentUsage func(
		conversationID, agentID string, stats agent.SessionStats,
	) error
	Logger *slog.Logger
}

type ChatService struct {
	messages       *store.MessageRepo
	conversations  *store.ConversationRepo
	conversationID string
	responder      func(conversationID string) (string, error)
	newRunner      func(
		ctx context.Context, conversationID, agentID string,
	) (*agent.Runner, func(), error)
	members           func(conversationID string) ([]store.Agent, error)
	router            func(ctx context.Context, conversationID, prompt string) (string, error)
	cursor            func(conversationID, agentID string) (int64, error)
	advance           func(conversationID, agentID string, seq int64) error
	resetSession      func(conversationID, agentID string) error
	toolsConfirmed    func(conversationID, agentID string) (bool, error)
	setToolsConfirmed func(conversationID, agentID string) error
	recordToolLogs    func(logs []store.ToolLog) error
	sessionStats      func(
		ctx context.Context, runner *agent.Runner,
	) (*agent.SessionStats, error)
	recordAgentUsage func(
		conversationID, agentID string, stats agent.SessionStats,
	) error
	emitFn func(name string, data any)
	logger *slog.Logger

	mu            sync.Mutex
	active        map[string]context.CancelFunc
	rounds        map[string]*roundState
	queues        map[string][]queuedMessage
	confirmations map[string]*toolConfirmation
}

type queuedMessage struct {
	user     store.Message
	text     string
	mentions []string
}

type roundState struct {
	conversationID   string
	user             store.Message
	text             string
	mentions         []string
	pending          int
	activeReplies    map[string]string
	completedTargets map[string]bool
}

type toolConfirmation struct {
	done  chan struct{}
	allow bool
}

func NewChatService(opts ChatOptions) *ChatService {
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &ChatService{
		messages:          opts.Messages,
		conversations:     opts.Conversations,
		conversationID:    opts.ConversationID,
		responder:         opts.Responder,
		newRunner:         opts.NewRunner,
		members:           opts.Members,
		router:            opts.Router,
		cursor:            opts.Cursor,
		advance:           opts.Advance,
		resetSession:      opts.ResetSession,
		toolsConfirmed:    opts.ToolsConfirmed,
		setToolsConfirmed: opts.SetToolsConfirmed,
		recordToolLogs:    opts.RecordToolLogs,
		sessionStats:      opts.SessionStats,
		recordAgentUsage:  opts.RecordAgentUsage,
		emitFn:            emitEvent,
		logger:            logger,
		active:            map[string]context.CancelFunc{},
		rounds:            map[string]*roundState{},
		queues:            map[string][]queuedMessage{},
		confirmations:     map[string]*toolConfirmation{},
	}
}

func emitEvent(name string, data any) {
	if app := application.Get(); app != nil {
		app.Event.Emit(name, data)
	}
}

// emitUnread reports the conversation's current unread count so the sidebar
// badge can update without refetching the whole list.
func (s *ChatService) emitUnread(conversationID string) {
	if s.conversations == nil {
		return
	}
	count, err := s.conversations.UnreadCount(conversationID)
	if err != nil {
		return
	}
	s.emitFn("conversation:unread", UnreadEvent{
		ConversationID: conversationID, Count: count,
	})
}

// logStoreError records a failed write that the round could not recover from,
// so UI state drifting from the database is diagnosable. The application
// logger redacts secrets before records reach the log file.
func (s *ChatService) logStoreError(
	op, conversationID, messageID string, err error,
) {
	if err == nil {
		return
	}
	logger := s.logger
	if logger == nil {
		logger = slog.Default()
	}
	attrs := []any{"op", op}
	if conversationID != "" {
		attrs = append(attrs, "conversationId", conversationID)
	}
	if messageID != "" {
		attrs = append(attrs, "messageId", messageID)
	}
	attrs = append(attrs, "error", err)
	logger.Error("chat persistence failed", attrs...)
}

func (s *ChatService) GetMessages(conversationID string) ([]Message, error) {
	rows, err := s.messages.List(conversationID)
	if err != nil {
		return nil, err
	}
	out := make([]Message, 0, len(rows))
	for _, row := range rows {
		out = append(out, toAPIMessage(row))
	}
	return out, nil
}

func (s *ChatService) DefaultConversationID() string {
	return s.conversationID
}

// RecoverPendingMessages fails user messages that were still queued when the
// previous process exited: their in-memory queue is gone, so leaving them
// pending would strand them behind a permanent "queued" label.
func (s *ChatService) RecoverPendingMessages() (int64, error) {
	return s.messages.FailPendingUserMessages(errorQueuedInterrupted)
}

func (s *ChatService) SendMessage(
	conversationID, text string, mentions []string,
) (string, error) {
	if strings.TrimSpace(conversationID) == "" {
		return "", fmt.Errorf("conversation is required")
	}
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("message is empty")
	}
	if len([]rune(text)) > 32000 {
		return "", fmt.Errorf("message exceeds 32000 characters")
	}
	resolved, err := s.resolveMentions(conversationID, mentions)
	if err != nil {
		return "", err
	}

	s.mu.Lock()
	queued := s.rounds[conversationID] != nil
	status := "done"
	if queued {
		status = "pending"
	}
	user, err := s.messages.Create(conversationID, "user", "", text, status)
	if err != nil {
		s.mu.Unlock()
		return "", err
	}
	if s.conversations != nil {
		if _, err := s.conversations.SetTitleIfEmpty(conversationID, text); err != nil {
			s.logStoreError("conversations.SetTitleIfEmpty", conversationID, "", err)
		}
		if err := s.conversations.Touch(conversationID); err != nil {
			s.logStoreError("conversations.Touch", conversationID, "", err)
		}
	}
	var round *roundState
	if queued {
		s.queues[conversationID] = append(
			s.queues[conversationID],
			queuedMessage{user: user, text: text, mentions: resolved},
		)
	} else {
		round = newRound(conversationID, user, text, resolved)
		s.rounds[conversationID] = round
	}
	s.mu.Unlock()

	s.emitFn("conversation:message-created", toAPIMessage(user))
	if round != nil {
		if s.routingEnabled() {
			go s.beginRound(round)
		} else {
			s.beginRound(round)
		}
	}
	return user.ID, nil
}

func newRound(
	conversationID string, user store.Message, text string, mentions []string,
) *roundState {
	return &roundState{
		conversationID:   conversationID,
		user:             user,
		text:             text,
		mentions:         mentions,
		pending:          1,
		activeReplies:    map[string]string{},
		completedTargets: map[string]bool{},
	}
}

func (s *ChatService) finishPending(round *roundState) {
	var next *roundState
	var started store.Message
	hasNext := false
	conversationID := round.conversationID

	s.mu.Lock()
	if s.rounds[conversationID] != round {
		s.mu.Unlock()
		return
	}
	round.pending--
	if round.pending <= 0 {
		delete(s.rounds, conversationID)
		if queue := s.queues[conversationID]; len(queue) > 0 {
			queued := queue[0]
			s.queues[conversationID] = queue[1:]
			next = newRound(
				conversationID, queued.user, queued.text, queued.mentions,
			)
			s.rounds[conversationID] = next
			if err := s.messages.Update(queued.user.ID, queued.text, "done", ""); err != nil {
				s.logStoreError("messages.Update", conversationID, queued.user.ID, err)
			}
			started = queued.user
			started.Status = "done"
			hasNext = true
		}
	}
	s.mu.Unlock()

	if hasNext {
		s.emitFn("conversation:message-updated", toAPIMessage(started))
		go s.beginRound(next)
	}
}
