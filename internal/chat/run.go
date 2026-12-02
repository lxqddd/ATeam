package chat

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/store"
)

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
			"code":           errorMessageCreateFailed,
			"message":        err.Error(),
		})
		s.finishPending(round)
		return
	}
	s.emitFn("conversation:message-created", toAPIMessage(reply))
	s.emitUnread(round.conversationID)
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
		if err := s.messages.UpdateParts(reply.ID, "", "[]", "", status, errText); err != nil {
			s.logStoreError("messages.UpdateParts", round.conversationID, reply.ID, err)
		}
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
		if updateErr := s.messages.Update(reply.ID, "", "error", err.Error()); updateErr != nil {
			s.logStoreError("messages.Update", round.conversationID, reply.ID, updateErr)
		}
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
	var markupScanner toolMarkupScanner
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
			if markupScanner.Scan(event.Delta) {
				blocked = true
				return
			}
			batcher.Add(Delta{
				ConversationID: round.conversationID,
				MessageID:      reply.ID, Kind: "text", Delta: event.Delta,
			})
		case agent.KindThinkingDelta:
			thinking.WriteString(event.Delta)
			batcher.Add(Delta{
				ConversationID: round.conversationID,
				MessageID:      reply.ID, Kind: "thinking", Delta: event.Delta,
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
			if err := s.resetSession(round.conversationID, agentID); err != nil {
				s.logStoreError("resetSession", round.conversationID, reply.ID, err)
			}
		}
	}
	usageJSON := messageUsageJSON(usage)
	if err := s.messages.UpdateParts(
		reply.ID, content.String(),
		contentPartsJSON(
			content.String(), thinking.String(), toolCalls, toolResults,
		),
		usageJSON, status, errText,
	); err != nil {
		s.logStoreError("messages.UpdateParts", round.conversationID, reply.ID, err)
	}
	if s.recordToolLogs != nil && (len(toolCalls) > 0 || len(toolResults) > 0) {
		if err := s.recordToolLogs(buildToolLogs(
			round.conversationID, agentID, reply.ID, toolCalls, toolResults,
		)); err != nil {
			s.logStoreError("recordToolLogs", round.conversationID, reply.ID, err)
		}
	}
	if s.sessionStats != nil && !interrupted {
		statsCtx, statsCancel := context.WithTimeout(
			context.Background(), 10*time.Second,
		)
		if stats, err := s.sessionStats(statsCtx, runner); err == nil &&
			stats != nil {
			if s.recordAgentUsage != nil {
				if err := s.recordAgentUsage(
					round.conversationID, agentID, *stats,
				); err != nil {
					s.logStoreError(
						"recordAgentUsage", round.conversationID, reply.ID, err,
					)
				}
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
			if err := s.advance(round.conversationID, agentID, maxSeq); err != nil {
				s.logStoreError("sessionState.Advance", round.conversationID, reply.ID, err)
			}
		}
	}
	if s.conversations != nil {
		if err := s.conversations.Touch(round.conversationID); err != nil {
			s.logStoreError("conversations.Touch", round.conversationID, reply.ID, err)
		}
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
	visible, err := s.messages.ListRange(conversationID, cursor, maxVisibleSeq)
	if err != nil {
		return fallbackText, 0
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
