package api

import (
	"fmt"
	"strings"

	"github.com/lxqddd/ATeam/internal/store"
)

type UsageService struct {
	usage *store.UsageRepo
}

func NewUsageService(usage *store.UsageRepo) *UsageService {
	return &UsageService{usage: usage}
}

func (s *UsageService) ListAgentUsage(
	conversationID string,
) ([]store.AgentUsage, error) {
	if strings.TrimSpace(conversationID) == "" {
		return nil, fmt.Errorf("conversation is required")
	}
	return s.usage.List(conversationID)
}
