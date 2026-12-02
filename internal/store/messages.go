package store

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Message struct {
	ID             string `json:"id"`
	ConversationID string `json:"conversationId"`
	Seq            int64  `json:"seq"`
	Role           string `json:"role"`
	AgentID        string `json:"agentId,omitempty"`
	Content        string `json:"content"`
	ContentJSON    string `json:"contentJson,omitempty"`
	Status         string `json:"status"`
	RouteJSON      string `json:"routeJson,omitempty"`
	UsageJSON      string `json:"usageJson,omitempty"`
	Error          string `json:"error,omitempty"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
}

type MessageRepo struct {
	db *sql.DB
}

func NewMessageRepo(db *sql.DB) *MessageRepo {
	return &MessageRepo{db: db}
}

func (r *MessageRepo) Create(
	conversationID, role, agentID, content, status string,
) (Message, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return Message{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var seq int64
	if err := tx.QueryRow(
		`SELECT COALESCE(MAX(seq),0)+1 FROM messages WHERE conversation_id=?`,
		conversationID,
	).Scan(&seq); err != nil {
		return Message{}, err
	}

	id := uuid.NewString()
	now := time.Now().UTC().Format(time.RFC3339)
	contentJSON, err := textParts(content)
	if err != nil {
		return Message{}, err
	}

	var agent any
	if agentID != "" {
		agent = agentID
	}
	if _, err := tx.Exec(
		`INSERT INTO messages (
			id, conversation_id, seq, role, agent_id, content_json, content_text,
			status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, conversationID, seq, role, agent, contentJSON, content, status, now, now,
	); err != nil {
		return Message{}, err
	}
	if err := tx.Commit(); err != nil {
		return Message{}, err
	}

	return Message{
		ID: id, ConversationID: conversationID, Seq: seq, Role: role,
		AgentID: agentID, Content: content, ContentJSON: contentJSON,
		Status: status, CreatedAt: now, UpdatedAt: now,
	}, nil
}

func (r *MessageRepo) Get(id string) (Message, error) {
	var message Message
	err := r.db.QueryRow(
		`SELECT id, conversation_id, seq, role, COALESCE(agent_id,''),
		        content_text, COALESCE(content_json,'[]'), status,
		        COALESCE(route_json,''), COALESCE(usage_json,''), error,
		        created_at, updated_at
		 FROM messages WHERE id=?`,
		id,
	).Scan(
		&message.ID, &message.ConversationID, &message.Seq, &message.Role,
		&message.AgentID, &message.Content, &message.ContentJSON,
		&message.Status, &message.RouteJSON, &message.UsageJSON, &message.Error,
		&message.CreatedAt, &message.UpdatedAt,
	)
	return message, err
}

func (r *MessageRepo) List(conversationID string) ([]Message, error) {
	return r.ListRange(conversationID, 0, 0)
}

// ListRange returns non-deleted messages ordered by seq, keeping only
// seq > fromExclusive and, when toInclusive > 0, seq <= toInclusive.
func (r *MessageRepo) ListRange(
	conversationID string, fromExclusive, toInclusive int64,
) ([]Message, error) {
	query := `SELECT id, conversation_id, seq, role, COALESCE(agent_id,''),
		        content_text, COALESCE(content_json,'[]'), status,
		        COALESCE(route_json,''), COALESCE(usage_json,''), error,
		        created_at, updated_at
		 FROM messages
		 WHERE conversation_id=? AND status <> 'deleted' AND seq > ?`
	args := []any{conversationID, fromExclusive}
	if toInclusive > 0 {
		query += ` AND seq <= ?`
		args = append(args, toInclusive)
	}
	query += ` ORDER BY seq ASC`

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := []Message{}
	for rows.Next() {
		var message Message
		if err := rows.Scan(
			&message.ID, &message.ConversationID, &message.Seq, &message.Role,
			&message.AgentID, &message.Content, &message.ContentJSON,
			&message.Status, &message.RouteJSON, &message.UsageJSON,
			&message.Error, &message.CreatedAt, &message.UpdatedAt,
		); err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	return messages, rows.Err()
}

func (r *MessageRepo) Update(id, content, status, errText string) error {
	contentJSON, err := textParts(content)
	if err != nil {
		return err
	}
	return r.UpdateParts(id, content, contentJSON, "", status, errText)
}

func (r *MessageRepo) UpdateParts(
	id, content, contentJSON, usageJSON, status, errText string,
) error {
	_, err := r.db.Exec(
		`UPDATE messages
		 SET content_json=?, content_text=?, usage_json=?, status=?, error=?,
		     updated_at=?
		 WHERE id=?`,
		contentJSON, content, usageJSON, status, errText,
		time.Now().UTC().Format(time.RFC3339), id,
	)
	return err
}

// FailPendingUserMessages marks user messages that never started as failed,
// for example when a queued message lost its in-memory queue to a restart.
func (r *MessageRepo) FailPendingUserMessages(reason string) (int64, error) {
	result, err := r.db.Exec(
		`UPDATE messages SET status='error', error=?, updated_at=?
		 WHERE role='user' AND status='pending'`,
		reason, time.Now().UTC().Format(time.RFC3339),
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (r *MessageRepo) SoftDelete(id string) error {
	_, err := r.db.Exec(
		`UPDATE messages SET status='deleted', updated_at=? WHERE id=?`,
		time.Now().UTC().Format(time.RFC3339), id,
	)
	return err
}

func (r *MessageRepo) LastAgentID(conversationID string) (string, error) {
	var agentID string
	err := r.db.QueryRow(
		`SELECT COALESCE(agent_id,'') FROM messages
		 WHERE conversation_id=? AND role='agent' AND status <> 'deleted'
		 ORDER BY seq DESC LIMIT 1`,
		conversationID,
	).Scan(&agentID)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return agentID, err
}

func (r *MessageRepo) SetRoute(id, routeJSON string) error {
	_, err := r.db.Exec(
		`UPDATE messages SET route_json=?, updated_at=? WHERE id=?`,
		routeJSON, time.Now().UTC().Format(time.RFC3339), id,
	)
	return err
}

func (r *MessageRepo) MarkInterruptedStreaming() (int64, error) {
	result, err := r.db.Exec(
		`UPDATE messages
		 SET status='error', error=?, updated_at=?
		 WHERE status='streaming'`,
		"应用上次退出时中断", time.Now().UTC().Format(time.RFC3339),
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func textParts(content string) (string, error) {
	if content == "" {
		return "[]", nil
	}
	parts := []map[string]string{{"type": "text", "text": content}}
	encoded, err := json.Marshal(parts)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}
