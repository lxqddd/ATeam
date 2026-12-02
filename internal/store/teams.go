package store

import (
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrTeamHasConversations rejects deleting a team while its conversations
// still exist unless the caller explicitly confirms deleting them.
var ErrTeamHasConversations = errors.New("team still has conversations")

type Team struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	MemberIDs []string `json:"memberIds"`
	IsSystem  bool     `json:"isSystem"`
	CreatedAt string   `json:"createdAt"`
	UpdatedAt string   `json:"updatedAt"`
}

type TeamRepo struct {
	db *sql.DB
}

func NewTeamRepo(db *sql.DB) *TeamRepo {
	return &TeamRepo{db: db}
}

func (r *TeamRepo) Create(team Team) (Team, error) {
	if team.ID == "" {
		team.ID = uuid.NewString()
	}
	now := time.Now().UTC().Format(time.RFC3339)
	team.CreatedAt = now
	team.UpdatedAt = now

	tx, err := r.db.Begin()
	if err != nil {
		return Team{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(
		`INSERT INTO teams (id, name, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		team.ID, team.Name, now, now,
	); err != nil {
		return Team{}, err
	}
	if err := insertTeamMembers(tx, team.ID, team.MemberIDs); err != nil {
		return Team{}, err
	}
	if err := tx.Commit(); err != nil {
		return Team{}, err
	}
	return team, nil
}

func (r *TeamRepo) Update(team Team) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	team.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if _, err := tx.Exec(
		`UPDATE teams SET name=?, updated_at=? WHERE id=?`,
		team.Name, team.UpdatedAt, team.ID,
	); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM team_members WHERE team_id=?`, team.ID); err != nil {
		return err
	}
	if err := insertTeamMembers(tx, team.ID, team.MemberIDs); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *TeamRepo) Delete(id string, deleteConversations bool) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var count int
	if err := tx.QueryRow(
		`SELECT COUNT(*) FROM conversations WHERE team_id=?`, id,
	).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		if !deleteConversations {
			return ErrTeamHasConversations
		}
		if _, err := tx.Exec(
			`DELETE FROM conversations WHERE team_id=?`, id,
		); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM teams WHERE id=?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *TeamRepo) Get(id string) (Team, error) {
	var team Team
	var isSystem int
	err := r.db.QueryRow(
		`SELECT id, name, is_system, created_at, updated_at FROM teams WHERE id=?`, id,
	).Scan(&team.ID, &team.Name, &isSystem, &team.CreatedAt, &team.UpdatedAt)
	if err != nil {
		return Team{}, err
	}
	team.IsSystem = isSystem != 0
	members, err := r.loadMemberIDs(id)
	if err != nil {
		return Team{}, err
	}
	team.MemberIDs = members
	return team, nil
}

func (r *TeamRepo) List() ([]Team, error) {
	rows, err := r.db.Query(
		`SELECT id, name, is_system, created_at, updated_at
		 FROM teams WHERE is_system=0 ORDER BY created_at ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	teams := []Team{}
	for rows.Next() {
		var team Team
		var isSystem int
		if err := rows.Scan(
			&team.ID, &team.Name, &isSystem, &team.CreatedAt, &team.UpdatedAt,
		); err != nil {
			return nil, err
		}
		team.IsSystem = isSystem != 0
		teams = append(teams, team)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range teams {
		members, err := r.loadMemberIDs(teams[i].ID)
		if err != nil {
			return nil, err
		}
		teams[i].MemberIDs = members
	}
	return teams, nil
}

func (r *TeamRepo) loadMemberIDs(teamID string) ([]string, error) {
	rows, err := r.db.Query(
		`SELECT agent_id FROM team_members
		 WHERE team_id=? ORDER BY sort_order ASC, agent_id ASC`,
		teamID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func insertTeamMembers(tx *sql.Tx, teamID string, agentIDs []string) error {
	for index, agentID := range agentIDs {
		if _, err := tx.Exec(
			`INSERT INTO team_members (team_id, agent_id, sort_order) VALUES (?, ?, ?)`,
			teamID, agentID, index,
		); err != nil {
			return err
		}
	}
	return nil
}
