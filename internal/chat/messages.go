package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/lxqddd/ATeam/internal/store"
)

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
	if err := s.messages.UpdateParts(message.ID, "", "[]", "", "streaming", ""); err != nil {
		s.logStoreError("messages.UpdateParts", conversationID, message.ID, err)
	}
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
		Reason:   reasonRerouteRequested,
		Rerouted: true,
	}
	if targetAgentID == leadAgentID {
		route = MessageRoute{
			Action: "answer", Reason: reasonRerouteRequested, Rerouted: true,
		}
	}
	if payload, err := json.Marshal(route); err == nil {
		if err := s.messages.SetRoute(userMessageID, string(payload)); err != nil {
			s.logStoreError("messages.SetRoute", conversationID, userMessageID, err)
		}
	}
	s.emitRoute(conversationID, userMessageID, "reroute", route)
	s.createAndLaunch(round, targetAgentID, round.text)
	return nil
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
	message, err := s.messages.Get(messageID)
	if err != nil {
		return err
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
		"messageId":      messageID,
		"conversationId": message.ConversationID,
	})
	s.emitUnread(message.ConversationID)
	return nil
}
