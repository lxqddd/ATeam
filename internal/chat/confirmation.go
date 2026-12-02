package chat

import (
	"context"
	"fmt"

	"github.com/lxqddd/ATeam/internal/store"
)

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
			return false, "error", errorToolConfirmationIncomplete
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
