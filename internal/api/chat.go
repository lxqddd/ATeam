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
	Router            func(ctx context.Context, prompt string) (string, error)
	Cursor            func(conversationID, agentID string) (int64, error)
	Advance           func(conversationID, agentID string, seq int64) error
	ToolsConfirmed    func(conversationID, agentID string) (bool, error)
	SetToolsConfirmed func(conversationID, agentID string) error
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
	router            func(ctx context.Context, prompt string) (string, error)
	cursor            func(conversationID, agentID string) (int64, error)
	advance           func(conversationID, agentID string, seq int64) error
	toolsConfirmed    func(conversationID, agentID string) (bool, error)
	setToolsConfirmed func(conversationID, agentID string) error
	emitFn            func(name string, data any)

	mu            sync.Mutex
	active        map[string]context.CancelFunc
	round         *roundState
	queue         []queuedMessage
	confirmations map[string]*toolConfirmation
}

type queuedMessage struct {
	user     store.Message
	text     string
	mentions []string
}

type roundState struct {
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
		toolsConfirmed:    opts.ToolsConfirmed,
		setToolsConfirmed: opts.SetToolsConfirmed,
		emitFn:            emitEvent,
		active:            map[string]context.CancelFunc{},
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
	return s.sendMessage(text, nil)
}

func (s *ChatService) SendMessageWithMentions(
	text string, mentions []string,
) (string, error) {
	return s.sendMessage(text, mentions)
}

func (s *ChatService) sendMessage(text string, mentions []string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("message is empty")
	}
	if len([]rune(text)) > 32000 {
		return "", fmt.Errorf("message exceeds 32000 characters")
	}
	resolved, err := s.resolveMentions(mentions)
	if err != nil {
		return "", err
	}

	s.mu.Lock()
	queued := s.round != nil
	status := "done"
	if queued {
		status = "pending"
	}
	user, err := s.messages.Create(s.conversationID, "user", "", text, status)
	if err != nil {
		s.mu.Unlock()
		return "", err
	}
	if s.conversations != nil {
		_, _ = s.conversations.SetTitleIfEmpty(s.conversationID, text)
		_ = s.conversations.Touch(s.conversationID)
	}
	var round *roundState
	if queued {
		s.queue = append(s.queue, queuedMessage{
			user: user, text: text, mentions: resolved,
		})
	} else {
		round = newRound(user, text, resolved)
		s.round = round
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

func (s *ChatService) resolveMentions(mentions []string) ([]string, error) {
	if len(mentions) == 0 {
		return nil, nil
	}
	if s.members == nil {
		return nil, fmt.Errorf("team routing is not configured")
	}
	members, err := s.members(s.conversationID)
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

func newRound(user store.Message, text string, mentions []string) *roundState {
	return &roundState{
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
		s.emitRoute(round.user.ID, "started", MessageRoute{})
	}

	switch {
	case len(round.mentions) > 0:
		route = MessageRoute{
			Action:  "delegate",
			Targets: round.mentions,
			Reason:  "用户直接指定",
		}
	case s.routingEnabled():
		route = s.decideRoute(round.user, round.text)
	default:
		agentID, err := s.responder(s.conversationID)
		if err != nil {
			s.emitFn("conversation:error", map[string]string{
				"conversationId": s.conversationID,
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
		s.emitRoute(round.user.ID, "done", route)
	}
	for _, target := range route.targets() {
		s.startReply(round, target, round.text)
	}
	s.finishPending(round)
}

func (s *ChatService) emitRoute(
	userMessageID, status string, route MessageRoute,
) {
	s.emitFn("conversation:routing", RoutingEvent{
		ConversationID: s.conversationID,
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

func (s *ChatService) startReply(round *roundState, agentID, text string) {
	s.mu.Lock()
	if s.round != round {
		s.mu.Unlock()
		return
	}
	round.pending++
	s.mu.Unlock()
	s.createAndLaunch(round, agentID, text)
}

func (s *ChatService) createAndLaunch(round *roundState, agentID, text string) {
	reply, err := s.messages.Create(
		s.conversationID, "agent", agentID, "", "streaming",
	)
	if err != nil {
		s.emitFn("conversation:error", map[string]string{
			"conversationId": s.conversationID,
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
	if s.round != round {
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
		s.finishPending(round)
	}()

	if ok, status, errText := s.requireToolsConfirmation(ctx, reply, agentID); !ok {
		_ = s.messages.UpdateParts(reply.ID, "", "[]", status, errText)
		reply.Content = ""
		reply.ContentJSON = "[]"
		reply.Status = status
		reply.Error = errText
		s.emitFn("conversation:message-updated", toAPIMessage(reply))
		return
	}

	prompt, maxSeq := s.transcriptPrompt(agentID, fallbackText, round.user.Seq)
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
			if event.ToolCall == nil {
				return
			}
			toolCalls = append(toolCalls, *event.ToolCall)
			args := json.RawMessage(event.ToolCall.Arguments)
			if len(args) == 0 || !json.Valid(args) {
				args = json.RawMessage(`{}`)
			}
			s.emitFn("conversation:message-part", MessagePartEvent{
				MessageID: reply.ID,
				Part: messagePart{
					Type: "toolCall", Name: event.ToolCall.Name, Arguments: args,
				},
			})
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
	if runErr == nil {
		success = true
		if s.advance != nil && maxSeq > 0 {
			_ = s.advance(s.conversationID, agentID, maxSeq)
		}
	}
	if s.conversations != nil {
		_ = s.conversations.Touch(s.conversationID)
	}
	reply.Content = content.String()
	reply.Status = status
	reply.Error = errText
	s.emitFn("conversation:message-updated", toAPIMessage(reply))
}

func (s *ChatService) requireToolsConfirmation(
	ctx context.Context, reply store.Message, agentID string,
) (bool, string, string) {
	if s.members == nil || s.toolsConfirmed == nil {
		return true, "", ""
	}
	members, err := s.members(s.conversationID)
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
	confirmed, err := s.toolsConfirmed(s.conversationID, agentID)
	if err != nil {
		return false, "error", err.Error()
	}
	if confirmed {
		return true, "", ""
	}

	key := confirmationKey(s.conversationID, agentID)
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
			ConversationID: s.conversationID,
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

	s.mu.Lock()
	if s.round != round {
		s.mu.Unlock()
		return
	}
	round.pending--
	if round.pending <= 0 {
		s.round = nil
		if len(s.queue) > 0 {
			queued := s.queue[0]
			s.queue = s.queue[1:]
			next = newRound(queued.user, queued.text, queued.mentions)
			s.round = next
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
	agentID, fallbackText string, maxVisibleSeq int64,
) (string, int64) {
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
	visible := make([]store.Message, 0, len(rows))
	for _, row := range rows {
		if maxVisibleSeq > 0 && row.Seq > maxVisibleSeq {
			break
		}
		visible = append(visible, row)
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

func (s *ChatService) resolveTarget(agentID string) (store.Agent, error) {
	if s.members == nil {
		return store.Agent{}, fmt.Errorf("team routing is not configured")
	}
	members, err := s.members(s.conversationID)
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
	if message.ConversationID != s.conversationID {
		return fmt.Errorf("message belongs to another conversation")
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

	rows, err := s.messages.List(s.conversationID)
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

	s.mu.Lock()
	if s.round != nil {
		s.mu.Unlock()
		return fmt.Errorf("conversation is busy")
	}
	round := newRound(user, user.Content, nil)
	round.pending = 2
	s.round = round
	_ = s.messages.UpdateParts(message.ID, "", "[]", "streaming", "")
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

func (s *ChatService) RerouteMessage(userMessageID, targetAgentID string) error {
	if _, err := s.resolveTarget(targetAgentID); err != nil {
		return err
	}

	s.mu.Lock()
	round := s.round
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
	s.emitRoute(userMessageID, "reroute", route)
	s.createAndLaunch(round, targetAgentID, round.text)
	return nil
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
	remaining := s.queue[:0]
	for _, queued := range s.queue {
		if queued.user.ID != messageID {
			remaining = append(remaining, queued)
		}
	}
	s.queue = remaining
	s.mu.Unlock()
	s.emitFn("conversation:message-deleted", map[string]string{
		"messageId": messageID,
	})
	return nil
}
