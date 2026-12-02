package chat

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/lxqddd/ATeam/internal/router"
	"github.com/lxqddd/ATeam/internal/store"
)

func (s *ChatService) routingEnabled() bool {
	return s.members != nil && s.router != nil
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
			Reason:  reasonUserSpecified,
		}
	case s.routingEnabled():
		route = s.decideRoute(round.conversationID, round.user, round.text)
	default:
		agentID, err := s.responder(round.conversationID)
		if err != nil {
			s.emitFn("conversation:error", map[string]string{
				"conversationId": round.conversationID,
				"code":           errorResponderFailed,
				"message":        err.Error(),
			})
			s.finishPending(round)
			return
		}
		route = MessageRoute{
			Action:  "delegate",
			Targets: []string{agentID},
			Reason:  reasonDefaultResponder,
		}
	}

	if s.routingEnabled() {
		if payload, err := json.Marshal(route); err == nil {
			if err := s.messages.SetRoute(round.user.ID, string(payload)); err != nil {
				s.logStoreError("messages.SetRoute", round.conversationID, round.user.ID, err)
			}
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
		return fallbackRoute(reasonMembersUnavailable, err)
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
			Reason:   reasonNoAvailableMembers,
			Fallback: true,
		}
	}

	recent, err := s.messages.List(conversationID)
	if err != nil {
		return fallbackRoute(reasonHistoryUnavailable, err)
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
		return fallbackRoute(reasonRouterUnavailable, err)
	}

	valid := make(map[string]bool, len(roster))
	for _, member := range roster {
		valid[member.ID] = true
	}
	decision, err := router.ParseRouteDecision(reply, valid)
	if err != nil {
		return fallbackRoute(reasonRouterInvalid, err)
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
