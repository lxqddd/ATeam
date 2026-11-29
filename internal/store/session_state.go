package store

import (
	"database/sql"
	"time"
)

type SessionStateRepo struct {
	db *sql.DB
}

func NewSessionStateRepo(db *sql.DB) *SessionStateRepo {
	return &SessionStateRepo{db: db}
}

func (r *SessionStateRepo) Get(conversationID, agentID string) (string, error) {
	var path string
	err := r.db.QueryRow(
		`SELECT pi_session_path FROM conversation_agent_state
		 WHERE conversation_id=? AND agent_id=?`,
		conversationID, agentID,
	).Scan(&path)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return path, nil
}

func (r *SessionStateRepo) SetSessionPath(
	conversationID, agentID, path string,
) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := r.db.Exec(
		`INSERT INTO conversation_agent_state (
			conversation_id, agent_id, pi_session_path, last_delivered_seq, last_active_at
		) VALUES (?, ?, ?, 0, ?)
		ON CONFLICT(conversation_id, agent_id) DO UPDATE SET
			pi_session_path=excluded.pi_session_path,
			last_active_at=excluded.last_active_at`,
		conversationID, agentID, path, now,
	)
	return err
}

func (r *SessionStateRepo) Touch(conversationID, agentID string) error {
	_, err := r.db.Exec(
		`INSERT INTO conversation_agent_state (
			conversation_id, agent_id, pi_session_path, last_delivered_seq, last_active_at
		) VALUES (?, ?, '', 0, ?)
		ON CONFLICT(conversation_id, agent_id) DO UPDATE SET
			last_active_at=excluded.last_active_at`,
		conversationID, agentID, time.Now().UTC().Format(time.RFC3339),
	)
	return err
}
