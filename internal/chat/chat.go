package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/router"
	"github.com/lxqddd/ATeam/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	routeTimeout = 20 * time.Second
	runTimeout   = 5 * time.Minute
	leadAgentID  = "__lead__"
)

const queuedInterruptedError = "应用退出时该消息仍在排队，未被执行，请重新发送"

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
	return s.messages.FailPendingUserMessages(queuedInterruptedError)
}

func (s *ChatService) routingEnabled() bool {
	return s.members != nil && s.router != nil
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
		_, _ = s.conversations.SetTitleIfEmpty(conversationID, text)
		_ = s.conversations.Touch(conversationID)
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

func (s *ChatService) resolveMentions(
	conversationID string, mentions []string,
) ([]string, error) {
	if len(mentions) == 0 {
		return nil, nil
	}
	if s.members == nil {
		return nil, fmt.Errorf("team routing is not configured")
	}
	members, err := s.members(conversationID)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]store.Agent, len(members))
	for _, member := range members {
		byID[member.ID] = member
	}
	seen := make(map[string]bool, len(mentions))
	resolved := make([]string, 0, len(mentions))
	for _, id := range mentions {
		if seen[id] {
			continue
		}
		member, ok := byID[id]
		if !ok || member.IsSystem || !member.Enabled || member.ModelID == "" {
			return nil, fmt.Errorf("agent is not available: %s", id)
		}
		seen[id] = true
		resolved = append(resolved, id)
	}
	return resolved, nil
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

func (s *ChatService) beginRound(round *roundState) {
	var route MessageRoute
	if s.routingEnabled() {
		s.emitRoute(round.conversationID, round.user.ID, "started", MessageRoute{})
	}

	switch {
	case len(round.mentions) > 0:
		route = MessageRoute{
			Action:  "delegate",
			Targets: round.mentions,
			Reason:  "用户直接指定",
		}
	case s.routingEnabled():
		route = s.decideRoute(round.conversationID, round.user, round.text)
	default:
		agentID, err := s.responder(round.conversationID)
		if err != nil {
			s.emitFn("conversation:error", map[string]string{
				"conversationId": round.conversationID,
				"message":        err.Error(),
			})
			s.finishPending(round)
			return
		}
		route = MessageRoute{
			Action:  "delegate",
			Targets: []string{agentID},
			Reason:  "默认回答者",
		}
	}

	if s.routingEnabled() {
		if payload, err := json.Marshal(route); err == nil {
			_ = s.messages.SetRoute(round.user.ID, string(payload))
		}
		s.emitRoute(round.conversationID, round.user.ID, "done", route)
	}
	for _, target := range route.targets() {
		s.startReply(round, target, round.text)
	}
	s.finishPending(round)
}

func (s *ChatService) emitRoute(
	conversationID, userMessageID, status string, route MessageRoute,
) {
	s.emitFn("conversation:routing", RoutingEvent{
		ConversationID: conversationID,
		UserMessageID:  userMessageID,
		Status:         status,
		Action:         route.Action,
		Targets:        route.Targets,
		Reason:         route.Reason,
		Fallback:       route.Fallback,
		Rerouted:       route.Rerouted,
	})
}

func (r MessageRoute) targets() []string {
	if r.Action == "delegate" && len(r.Targets) > 0 {
		return r.Targets
	}
	return []string{leadAgentID}
}

func (s *ChatService) decideRoute(
	conversationID string, user store.Message, text string,
) MessageRoute {
	members, err := s.members(conversationID)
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
	if names[leadAgentID] == "" {
		names[leadAgentID] = "主 Agent"
	}
	if len(roster) == 0 {
		return MessageRoute{
			Action:   "answer",
			Reason:   "团队暂无可用成员，由主 Agent 回答",
			Fallback: true,
		}
	}

	recent, err := s.messages.List(conversationID)
	if err != nil {
		return fallbackRoute("读取会话历史失败，由主 Agent 回答", err)
	}
	history := make([]store.Message, 0, len(recent))
	for _, message := range recent {
		if message.Seq < user.Seq {
			history = append(history, message)
		}
	}
	previous, _ := s.messages.LastAgentID(conversationID)
	prompt := router.BuildRouterPrompt(roster, history, names, text, previous)

	ctx, cancel := context.WithTimeout(context.Background(), routeTimeout)
	defer cancel()
	reply, err := s.router(ctx, conversationID, prompt)
	if err != nil {
		return fallbackRoute("路由不可用，由主 Agent 回答", err)
	}

	valid := make(map[string]bool, len(roster))
	for _, member := range roster {
		valid[member.ID] = true
	}
	decision, err := router.ParseRouteDecision(reply, valid)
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

func (s *ChatService) startReply(round *roundState, agentID, text string) {
	s.mu.Lock()
	if s.rounds[round.conversationID] != round {
		s.mu.Unlock()
		return
	}
	round.pending++
	s.mu.Unlock()
	s.createAndLaunch(round, agentID, text)
}

func (s *ChatService) createAndLaunch(round *roundState, agentID, text string) {
	reply, err := s.messages.Create(
		round.conversationID, "agent", agentID, "", "streaming",
	)
	if err != nil {
		s.emitFn("conversation:error", map[string]string{
			"conversationId": round.conversationID,
			"message":        err.Error(),
		})
		s.finishPending(round)
		return
	}
	s.emitFn("conversation:message-created", toAPIMessage(reply))
	s.launchReply(round, reply, agentID, text)
}

func (s *ChatService) launchReply(
	round *roundState, reply store.Message, agentID, fallbackText string,
) {
	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	s.mu.Lock()
	if s.rounds[round.conversationID] != round {
		s.mu.Unlock()
		cancel()
		return
	}
	s.active[reply.ID] = cancel
	round.activeReplies[reply.ID] = agentID
	s.mu.Unlock()
	go s.runReply(ctx, cancel, round, reply, agentID, fallbackText)
}

func (s *ChatService) runReply(
	ctx context.Context,
	cancel context.CancelFunc,
	round *roundState,
	reply store.Message,
	agentID, fallbackText string,
) {
	success := false
	defer func() {
		cancel()
		s.mu.Lock()
		delete(s.active, reply.ID)
		delete(round.activeReplies, reply.ID)
		if success {
			round.completedTargets[agentID] = true
		}
		s.mu.Unlock()
		finalStatus := "idle"
		if reply.Status == "error" {
			finalStatus = "error"
		}
		s.emitAgentStatus(round.conversationID, agentID, finalStatus)
		s.finishPending(round)
	}()

	s.emitAgentStatus(round.conversationID, agentID, "thinking")

	if ok, status, errText := s.requireToolsConfirmation(ctx, reply, agentID); !ok {
		_ = s.messages.UpdateParts(reply.ID, "", "[]", "", status, errText)
		reply.Content = ""
		reply.ContentJSON = "[]"
		reply.Status = status
		reply.Error = errText
		s.emitFn("conversation:message-updated", toAPIMessage(reply))
		return
	}

	prompt, maxSeq := s.transcriptPrompt(
		round.conversationID, agentID, fallbackText, round.user.Seq,
	)
	runner, closeFn, err := s.newRunner(
		ctx, round.conversationID, agentID,
	)
	if err != nil {
		_ = s.messages.Update(reply.ID, "", "error", err.Error())
		reply.Status = "error"
		reply.Error = err.Error()
		s.emitFn("conversation:message-updated", toAPIMessage(reply))
		return
	}
	var closeOnce sync.Once
	closeRunner := func() { closeOnce.Do(closeFn) }
	defer closeRunner()

	var content strings.Builder
	var thinking strings.Builder
	var toolCalls []agent.ToolCall
	var toolResults []agent.ToolResult
	var usage agent.Usage
	blocked := false
	batcher := newDeltaBatcher(deltaFlushInterval, func(delta Delta) {
		s.emitFn("conversation:message-delta", delta)
	})
	defer batcher.Close()
	runErr := runner.Run(ctx, prompt, func(event agent.StreamEvent) {
		switch event.Kind {
		case agent.KindTextDelta:
			if blocked {
				return
			}
			content.WriteString(event.Delta)
			if containsToolMarkup(content.String()) {
				blocked = true
				return
			}
			batcher.Add(Delta{
				MessageID: reply.ID, Kind: "text", Delta: event.Delta,
			})
		case agent.KindThinkingDelta:
			thinking.WriteString(event.Delta)
			batcher.Add(Delta{
				MessageID: reply.ID, Kind: "thinking", Delta: event.Delta,
			})
		case agent.KindUsage:
			if event.Usage != nil {
				usage = addUsage(usage, *event.Usage)
			}
		case agent.KindToolCall:
			if event.ToolCall == nil {
				return
			}
			batcher.Flush()
			toolCalls = append(toolCalls, *event.ToolCall)
			args := json.RawMessage(event.ToolCall.Arguments)
			if len(args) == 0 || !json.Valid(args) {
				args = json.RawMessage(`{}`)
			}
			s.emitFn("conversation:message-part", MessagePartEvent{
				MessageID: reply.ID,
				Part: messagePart{
					Type: "toolCall", ID: event.ToolCall.ID,
					Name: event.ToolCall.Name, Arguments: args,
				},
			})
			s.emitAgentStatus(round.conversationID, agentID, "tool")
		case agent.KindToolResult:
			if event.ToolResult == nil {
				return
			}
			batcher.Flush()
			toolResults = append(toolResults, *event.ToolResult)
			s.emitFn("conversation:message-part", MessagePartEvent{
				MessageID: reply.ID,
				Part:      toolResultPart(*event.ToolResult),
			})
			s.emitAgentStatus(round.conversationID, agentID, "thinking")
		}
	})
	batcher.Close()

	// A stopped or timed-out reply aborts pi immediately so the process can
	// persist the partial turn before the message is finalized. The client is
	// released before stats are read because a released process may already
	// serve the next message.
	interrupted := ctx.Err() != nil
	if interrupted {
		closeRunner()
	}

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
	if blocked {
		status = "error"
		errText = blockedToolMarkupError()
		content.Reset()
		thinking.Reset()
		if s.resetSession != nil {
			_ = s.resetSession(round.conversationID, agentID)
		}
	}
	usageJSON := messageUsageJSON(usage)
	_ = s.messages.UpdateParts(
		reply.ID, content.String(),
		contentPartsJSON(
			content.String(), thinking.String(), toolCalls, toolResults,
		),
		usageJSON, status, errText,
	)
	if s.recordToolLogs != nil && (len(toolCalls) > 0 || len(toolResults) > 0) {
		_ = s.recordToolLogs(buildToolLogs(
			round.conversationID, agentID, reply.ID, toolCalls, toolResults,
		))
	}
	if s.sessionStats != nil && !interrupted {
		statsCtx, statsCancel := context.WithTimeout(
			context.Background(), 10*time.Second,
		)
		if stats, err := s.sessionStats(statsCtx, runner); err == nil &&
			stats != nil {
			if s.recordAgentUsage != nil {
				_ = s.recordAgentUsage(
					round.conversationID, agentID, *stats,
				)
			}
			s.emitFn("conversation:usage", UsageEvent{
				ConversationID: round.conversationID,
				AgentID:        agentID,
			})
		}
		statsCancel()
	}
	if runErr == nil && !blocked {
		success = true
		if s.advance != nil && maxSeq > 0 {
			_ = s.advance(round.conversationID, agentID, maxSeq)
		}
	}
	if s.conversations != nil {
		_ = s.conversations.Touch(round.conversationID)
	}
	reply.Content = content.String()
	reply.Status = status
	reply.Error = errText
	reply.UsageJSON = usageJSON
	updated := toAPIMessage(reply)
	if usageJSON != "" {
		updated.Usage = &MessageUsage{
			Input: usage.Input, Output: usage.Output,
			CacheRead: usage.CacheRead, CacheWrite: usage.CacheWrite,
			Total: usage.Total, Cost: usage.Cost,
		}
	}
	s.emitFn("conversation:message-updated", updated)
}

func (s *ChatService) requireToolsConfirmation(
	ctx context.Context, reply store.Message, agentID string,
) (bool, string, string) {
	if s.members == nil || s.toolsConfirmed == nil {
		return true, "", ""
	}
	conversationID := reply.ConversationID
	members, err := s.members(conversationID)
	if err != nil {
		return false, "error", err.Error()
	}
	var target *store.Agent
	for i := range members {
		if members[i].ID == agentID {
			target = &members[i]
			break
		}
	}
	if target == nil || target.IsSystem || target.ToolsLevel != "full" {
		return true, "", ""
	}
	confirmed, err := s.toolsConfirmed(conversationID, agentID)
	if err != nil {
		return false, "error", err.Error()
	}
	if confirmed {
		return true, "", ""
	}

	key := confirmationKey(conversationID, agentID)
	s.mu.Lock()
	pending := s.confirmations[key]
	fresh := pending == nil
	if fresh {
		pending = &toolConfirmation{done: make(chan struct{})}
		s.confirmations[key] = pending
	}
	s.mu.Unlock()
	if fresh {
		s.emitFn("conversation:tool-confirmation", ToolConfirmationEvent{
			ConversationID: conversationID,
			AgentID:        agentID,
			MessageID:      reply.ID,
		})
	}

	select {
	case <-pending.done:
		if !pending.allow {
			return false, "error", "用户未确认完整工具调用"
		}
		return true, "", ""
	case <-ctx.Done():
		s.mu.Lock()
		if s.confirmations[key] == pending {
			delete(s.confirmations, key)
		}
		s.mu.Unlock()
		return false, "stopped", ""
	}
}

func confirmationKey(conversationID, agentID string) string {
	return conversationID + "\x00" + agentID
}

func (s *ChatService) ConfirmTools(
	conversationID, agentID string, allow bool,
) error {
	key := confirmationKey(conversationID, agentID)
	s.mu.Lock()
	pending := s.confirmations[key]
	if pending == nil {
		s.mu.Unlock()
		return fmt.Errorf("no pending tool confirmation")
	}
	pending.allow = allow
	close(pending.done)
	delete(s.confirmations, key)
	s.mu.Unlock()

	if allow && s.setToolsConfirmed != nil {
		return s.setToolsConfirmed(conversationID, agentID)
	}
	return nil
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
			_ = s.messages.Update(queued.user.ID, queued.text, "done", "")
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

func (s *ChatService) transcriptPrompt(
	conversationID, agentID, fallbackText string, maxVisibleSeq int64,
) (string, int64) {
	if s.members == nil || s.cursor == nil {
		return fallbackText, 0
	}
	cursor, err := s.cursor(conversationID, agentID)
	if err != nil {
		cursor = 0
	}
	rows, err := s.messages.List(conversationID)
	if err != nil {
		return fallbackText, 0
	}
	visible := make([]store.Message, 0, len(rows))
	for _, row := range rows {
		if maxVisibleSeq > 0 && row.Seq > maxVisibleSeq {
			break
		}
		visible = append(visible, row)
	}
	members, err := s.members(conversationID)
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
	if names[leadAgentID] == "" {
		names[leadAgentID] = "主 Agent"
	}

	transcript := BuildTranscript(
		visible, names, agentID, cursor, targetName, targetRole,
	)
	if strings.TrimSpace(transcript.Text) == "" {
		return fallbackText, transcript.MaxSeq
	}
	return transcript.Text, transcript.MaxSeq
}

func (s *ChatService) resolveTarget(
	conversationID, agentID string,
) (store.Agent, error) {
	if s.members == nil {
		return store.Agent{}, fmt.Errorf("team routing is not configured")
	}
	members, err := s.members(conversationID)
	if err != nil {
		return store.Agent{}, err
	}
	for _, member := range members {
		if member.ID != agentID {
			continue
		}
		if agentID == leadAgentID {
			return member, nil
		}
		if member.IsSystem || !member.Enabled || member.ModelID == "" {
			return store.Agent{}, fmt.Errorf("agent is not available: %s", agentID)
		}
		return member, nil
	}
	return store.Agent{}, fmt.Errorf("agent is not part of this team: %s", agentID)
}

func (s *ChatService) RetryMessage(messageID string) error {
	message, err := s.messages.Get(messageID)
	if err != nil {
		return fmt.Errorf("message not found: %s", messageID)
	}
	if message.ConversationID == "" {
		return fmt.Errorf("message has no conversation")
	}
	if message.Role != "agent" {
		return fmt.Errorf("only agent replies can be retried")
	}
	if message.Status != "error" && message.Status != "stopped" {
		return fmt.Errorf("message is not retryable: %s", message.Status)
	}
	if message.AgentID == "" {
		return fmt.Errorf("message has no agent to retry")
	}

	rows, err := s.messages.List(message.ConversationID)
	if err != nil {
		return err
	}
	var user store.Message
	found := false
	for _, row := range rows {
		if row.Role == "user" && row.Seq < message.Seq {
			user = row
			found = true
		}
	}
	if !found {
		return fmt.Errorf("no user message to retry")
	}

	conversationID := message.ConversationID
	s.mu.Lock()
	if s.rounds[conversationID] != nil {
		s.mu.Unlock()
		return fmt.Errorf("conversation is busy")
	}
	round := newRound(conversationID, user, user.Content, nil)
	round.pending = 2
	s.rounds[conversationID] = round
	_ = s.messages.UpdateParts(message.ID, "", "[]", "", "streaming", "")
	message.Content = ""
	message.ContentJSON = "[]"
	message.Status = "streaming"
	message.Error = ""
	s.mu.Unlock()

	s.emitFn("conversation:message-updated", toAPIMessage(message))
	s.launchReply(round, message, message.AgentID, user.Content)
	s.finishPending(round)
	return nil
}

// ResendMessage reruns a user message whose queued round was lost. The same
// message is reopened so the transcript keeps a single copy of it.
func (s *ChatService) ResendMessage(messageID string) error {
	message, err := s.messages.Get(messageID)
	if err != nil {
		return fmt.Errorf("message not found: %s", messageID)
	}
	if message.Role != "user" {
		return fmt.Errorf("only user messages can be resent")
	}
	if message.Status != "error" {
		return fmt.Errorf("message is not resendable: %s", message.Status)
	}
	if strings.TrimSpace(message.Content) == "" {
		return fmt.Errorf("message is empty")
	}
	conversationID := message.ConversationID

	s.mu.Lock()
	if s.rounds[conversationID] != nil {
		s.mu.Unlock()
		return fmt.Errorf("conversation is busy")
	}
	if err := s.messages.Update(message.ID, message.Content, "done", ""); err != nil {
		s.mu.Unlock()
		return err
	}
	round := newRound(conversationID, message, message.Content, nil)
	s.rounds[conversationID] = round
	message.Status = "done"
	message.Error = ""
	s.mu.Unlock()

	s.emitFn("conversation:message-updated", toAPIMessage(message))
	if s.routingEnabled() {
		go s.beginRound(round)
	} else {
		s.beginRound(round)
	}
	return nil
}

func (s *ChatService) RerouteMessage(userMessageID, targetAgentID string) error {
	userMessage, err := s.messages.Get(userMessageID)
	if err != nil {
		return fmt.Errorf("message not found: %s", userMessageID)
	}
	conversationID := userMessage.ConversationID
	if _, err := s.resolveTarget(conversationID, targetAgentID); err != nil {
		return err
	}

	s.mu.Lock()
	round := s.rounds[conversationID]
	if round == nil || round.user.ID != userMessageID {
		s.mu.Unlock()
		return fmt.Errorf("message is no longer reroutable")
	}
	if round.completedTargets[targetAgentID] {
		s.mu.Unlock()
		return fmt.Errorf("target has already answered")
	}
	if _, active := round.activeReplies[targetAgentID]; active {
		s.mu.Unlock()
		return fmt.Errorf("target is already answering")
	}
	if len(round.activeReplies) == 0 {
		s.mu.Unlock()
		return fmt.Errorf("no active reply to reroute")
	}
	round.pending++
	cancels := make([]context.CancelFunc, 0, len(round.activeReplies))
	for replyID := range round.activeReplies {
		if cancel := s.active[replyID]; cancel != nil {
			cancels = append(cancels, cancel)
		}
	}
	s.mu.Unlock()

	for _, cancel := range cancels {
		cancel()
	}

	route := MessageRoute{
		Action:   "delegate",
		Targets:  []string{targetAgentID},
		Reason:   "换人回答",
		Rerouted: true,
	}
	if targetAgentID == leadAgentID {
		route = MessageRoute{
			Action: "answer", Reason: "换人回答", Rerouted: true,
		}
	}
	if payload, err := json.Marshal(route); err == nil {
		_ = s.messages.SetRoute(userMessageID, string(payload))
	}
	s.emitRoute(conversationID, userMessageID, "reroute", route)
	s.createAndLaunch(round, targetAgentID, round.text)
	return nil
}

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
	s.mu.Lock()
	_, active := s.active[messageID]
	s.mu.Unlock()
	if active {
		return fmt.Errorf("stop the message before deleting it")
	}
	if err := s.messages.SoftDelete(messageID); err != nil {
		return err
	}
	s.mu.Lock()
	for conversationID, queue := range s.queues {
		remaining := queue[:0]
		for _, queued := range queue {
			if queued.user.ID != messageID {
				remaining = append(remaining, queued)
			}
		}
		s.queues[conversationID] = remaining
	}
	s.mu.Unlock()
	s.emitFn("conversation:message-deleted", map[string]string{
		"messageId": messageID,
	})
	return nil
}
