package store

import (
	"database/sql"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Conversation struct {
	ID            string `json:"id"`
	TeamID        string `json:"teamId"`
	Title         string `json:"title"`
	WorkspacePath string `json:"workspacePath"`
	Archived      bool   `json:"archived"`
	LastReadSeq   int64  `json:"lastReadSeq"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
}

type ConversationRepo struct {
	db *sql.DB
}

func NewConversationRepo(db *sql.DB) *ConversationRepo {
	return &ConversationRepo{db: db}
}

func (r *ConversationRepo) Create(
	teamID, title, workspacePath string,
) (Conversation, error) {
	id := uuid.NewString()
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := r.db.Exec(
		`INSERT INTO conversations (
			id, team_id, title, workspace_path, archived, last_read_seq,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, 0, 0, ?, ?)`,
		id, teamID, title, workspacePath, now, now,
	)
	if err != nil {
		return Conversation{}, err
	}
	return r.Get(id)
}

func (r *ConversationRepo) Get(id string) (Conversation, error) {
	row := r.db.QueryRow(
		`SELECT id, team_id, title, workspace_path, archived, last_read_seq,
		        created_at, updated_at
		 FROM conversations WHERE id=?`,
		id,
	)
	return scanConversation(row)
}

func (r *ConversationRepo) List(includeArchived bool) ([]Conversation, error) {
	query := `SELECT c.id, c.team_id, c.title, c.workspace_path, c.archived,
	                 c.last_read_seq, c.created_at, c.updated_at
	          FROM conversations c
	          JOIN teams t ON c.team_id=t.id
	          WHERE t.is_system=0`
	if !includeArchived {
		query += ` AND c.archived=0`
	}
	query += ` ORDER BY c.updated_at DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Conversation{}
	for rows.Next() {
		conversation, err := scanConversation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, conversation)
	}
	return out, rows.Err()
}

func (r *ConversationRepo) ListByTeam(teamID string) ([]Conversation, error) {
	rows, err := r.db.Query(
		`SELECT id, team_id, title, workspace_path, archived, last_read_seq,
		        created_at, updated_at
		 FROM conversations WHERE team_id=?
		 ORDER BY updated_at DESC`,
		teamID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Conversation{}
	for rows.Next() {
		conversation, err := scanConversation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, conversation)
	}
	return out, rows.Err()
}

func (r *ConversationRepo) Rename(id, title string) error {
	_, err := r.db.Exec(
		`UPDATE conversations SET title=?, updated_at=? WHERE id=?`,
		title, time.Now().UTC().Format(time.RFC3339), id,
	)
	return err
}

func (r *ConversationRepo) SetArchived(id string, archived bool) error {
	_, err := r.db.Exec(
		`UPDATE conversations SET archived=?, updated_at=? WHERE id=?`,
		boolInt(archived), time.Now().UTC().Format(time.RFC3339), id,
	)
	return err
}

func (r *ConversationRepo) SetWorkspace(id, path string) error {
	_, err := r.db.Exec(
		`UPDATE conversations SET workspace_path=?, updated_at=? WHERE id=?`,
		path, time.Now().UTC().Format(time.RFC3339), id,
	)
	return err
}

func (r *ConversationRepo) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM conversations WHERE id=?`, id)
	return err
}

func (r *ConversationRepo) HasMessages(id string) (bool, error) {
	var count int
	err := r.db.QueryRow(
		`SELECT COUNT(*) FROM messages WHERE conversation_id=? AND status <> 'deleted'`,
		id,
	).Scan(&count)
	return count > 0, err
}

func (r *ConversationRepo) MarkRead(id string, seq int64) error {
	if seq <= 0 {
		if err := r.db.QueryRow(
			`SELECT COALESCE(MAX(seq),0) FROM messages WHERE conversation_id=?`, id,
		).Scan(&seq); err != nil {
			return err
		}
	}
	_, err := r.db.Exec(
		`UPDATE conversations SET last_read_seq=MAX(last_read_seq, ?) WHERE id=?`,
		seq, id,
	)
	return err
}

func (r *ConversationRepo) UnreadCount(id string) (int, error) {
	var count int
	err := r.db.QueryRow(
		`SELECT COUNT(*) FROM messages
		 WHERE conversation_id=? AND role='agent' AND status <> 'deleted'
		   AND seq > (SELECT last_read_seq FROM conversations WHERE id=?)`,
		id, id,
	).Scan(&count)
	return count, err
}

func (r *ConversationRepo) SetTitleIfEmpty(id, text string) (bool, error) {
	var title string
	if err := r.db.QueryRow(
		`SELECT title FROM conversations WHERE id=?`, id,
	).Scan(&title); err != nil {
		return false, err
	}
	if strings.TrimSpace(title) != "" {
		return false, nil
	}
	runes := []rune(strings.TrimSpace(text))
	if len(runes) > 30 {
		runes = runes[:30]
	}
	if len(runes) == 0 {
		return false, nil
	}
	if err := r.Rename(id, string(runes)); err != nil {
		return false, err
	}
	return true, nil
}

func (r *ConversationRepo) Touch(id string) error {
	_, err := r.db.Exec(
		`UPDATE conversations SET updated_at=? WHERE id=?`,
		time.Now().UTC().Format(time.RFC3339), id,
	)
	return err
}

func scanConversation(scanner interface{ Scan(...any) error }) (Conversation, error) {
	var conversation Conversation
	var archived int
	err := scanner.Scan(
		&conversation.ID, &conversation.TeamID, &conversation.Title,
		&conversation.WorkspacePath, &archived, &conversation.LastReadSeq,
		&conversation.CreatedAt, &conversation.UpdatedAt,
	)
	conversation.Archived = archived != 0
	return conversation, err
}
