package store

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type ToolLog struct {
	ID             string `json:"id"`
	ConversationID string `json:"conversationId"`
	AgentID        string `json:"agentId"`
	MessageID      string `json:"messageId"`
	ToolCallID     string `json:"toolCallId"`
	ToolName       string `json:"toolName"`
	Arguments      string `json:"arguments"`
	Result         string `json:"result"`
	IsError        bool   `json:"isError"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
}

type ToolLogRepo struct {
	db *sql.DB
}

func NewToolLogRepo(db *sql.DB) *ToolLogRepo {
	return &ToolLogRepo{db: db}
}

func (r *ToolLogRepo) CreateMany(logs []ToolLog) error {
	for _, log := range logs {
		now := time.Now().UTC().Format(time.RFC3339)
		if log.ID == "" {
			log.ID = uuid.NewString()
		}
		if _, err := r.db.Exec(
			`INSERT INTO tool_logs (
				id, conversation_id, agent_id, message_id, tool_call_id,
				tool_name, arguments, result, is_error, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			log.ID, log.ConversationID, log.AgentID, log.MessageID,
			log.ToolCallID, log.ToolName, log.Arguments, log.Result,
			boolInt(log.IsError), now, now,
		); err != nil {
			return err
		}
	}
	return nil
}

func (r *ToolLogRepo) List(conversationID string) ([]ToolLog, error) {
	rows, err := r.db.Query(
		`SELECT id, conversation_id, agent_id, message_id, tool_call_id,
		        tool_name, arguments, result, is_error, created_at, updated_at
		 FROM tool_logs
		 WHERE conversation_id=?
		 ORDER BY created_at ASC`,
		conversationID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := []ToolLog{}
	for rows.Next() {
		var log ToolLog
		var isError int
		if err := rows.Scan(
			&log.ID, &log.ConversationID, &log.AgentID, &log.MessageID,
			&log.ToolCallID, &log.ToolName, &log.Arguments, &log.Result,
			&isError, &log.CreatedAt, &log.UpdatedAt,
		); err != nil {
			return nil, err
		}
		log.IsError = isError != 0
		logs = append(logs, log)
	}
	return logs, rows.Err()
}
