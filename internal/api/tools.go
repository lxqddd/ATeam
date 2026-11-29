package api

import (
	"fmt"
	"strings"

	"github.com/lxqddd/ATeam/internal/store"
)

type ToolService struct {
	logs *store.ToolLogRepo
}

func NewToolService(logs *store.ToolLogRepo) *ToolService {
	return &ToolService{logs: logs}
}

func (s *ToolService) ListToolLogs(conversationID string) ([]store.ToolLog, error) {
	if strings.TrimSpace(conversationID) == "" {
		return nil, fmt.Errorf("conversation is required")
	}
	return s.logs.List(conversationID)
}
