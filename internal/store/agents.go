package store

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Agent struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	AvatarPath    string `json:"avatarPath"`
	Role          string `json:"role"`
	Description   string `json:"description"`
	SystemPrompt  string `json:"systemPrompt"`
	ModelID       string `json:"modelId,omitempty"`
	ThinkingLevel string `json:"thinkingLevel"`
	ToolsLevel    string `json:"toolsLevel"`
	Enabled       bool   `json:"enabled"`
	IsSystem      bool   `json:"isSystem"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
}

type AgentRepo struct {
	db *sql.DB
}

func NewAgentRepo(db *sql.DB) *AgentRepo {
	return &AgentRepo{db: db}
}

func (r *AgentRepo) Create(agent Agent) (Agent, error) {
	if agent.ID == "" {
		agent.ID = uuid.NewString()
	}
	if agent.ThinkingLevel == "" {
		agent.ThinkingLevel = "off"
	}
	if agent.ToolsLevel == "" {
		agent.ToolsLevel = "none"
	}
	now := time.Now().UTC().Format(time.RFC3339)
	agent.CreatedAt = now
	agent.UpdatedAt = now
	_, err := r.db.Exec(
		`INSERT INTO agents (
			id, name, avatar_path, role, description, system_prompt, model_id,
			thinking_level, tools_level, enabled, is_system, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		agent.ID, agent.Name, agent.AvatarPath, agent.Role, agent.Description,
		agent.SystemPrompt, nullable(agent.ModelID), agent.ThinkingLevel,
		agent.ToolsLevel, boolInt(agent.Enabled), boolInt(agent.IsSystem),
		now, now,
	)
	if err != nil {
		return Agent{}, err
	}
	return agent, nil
}

func (r *AgentRepo) Update(agent Agent) error {
	_, err := r.db.Exec(
		`UPDATE agents SET
			name=?, avatar_path=?, role=?, description=?, system_prompt=?,
			model_id=?, thinking_level=?, tools_level=?, enabled=?, updated_at=?
		 WHERE id=?`,
		agent.Name, agent.AvatarPath, agent.Role, agent.Description,
		agent.SystemPrompt, nullable(agent.ModelID), agent.ThinkingLevel,
		agent.ToolsLevel, boolInt(agent.Enabled),
		time.Now().UTC().Format(time.RFC3339), agent.ID,
	)
	return err
}

func (r *AgentRepo) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM agents WHERE id=?`, id)
	return err
}

func (r *AgentRepo) Get(id string) (Agent, error) {
	row := r.db.QueryRow(
		`SELECT id, name, avatar_path, role, description, system_prompt,
		        COALESCE(model_id,''), thinking_level, tools_level, enabled,
		        is_system, created_at, updated_at
		 FROM agents WHERE id=?`,
		id,
	)
	return scanAgent(row)
}

func (r *AgentRepo) ListUserAgents() ([]Agent, error) {
	rows, err := r.db.Query(
		`SELECT id, name, avatar_path, role, description, system_prompt,
		        COALESCE(model_id,''), thinking_level, tools_level, enabled,
		        is_system, created_at, updated_at
		 FROM agents WHERE is_system=0 ORDER BY created_at ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Agent{}
	for rows.Next() {
		agent, err := scanAgent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, agent)
	}
	return out, rows.Err()
}

func (r *AgentRepo) SetEnabled(id string, enabled bool) error {
	_, err := r.db.Exec(
		`UPDATE agents SET enabled=?, updated_at=? WHERE id=?`,
		boolInt(enabled), time.Now().UTC().Format(time.RFC3339), id,
	)
	return err
}

func (r *AgentRepo) TeamCount(id string) (int, error) {
	var count int
	err := r.db.QueryRow(
		`SELECT COUNT(*) FROM team_members WHERE agent_id=?`, id,
	).Scan(&count)
	return count, err
}

func scanAgent(scanner interface{ Scan(...any) error }) (Agent, error) {
	var agent Agent
	var enabled, isSystem int
	err := scanner.Scan(
		&agent.ID, &agent.Name, &agent.AvatarPath, &agent.Role, &agent.Description,
		&agent.SystemPrompt, &agent.ModelID, &agent.ThinkingLevel, &agent.ToolsLevel,
		&enabled, &isSystem, &agent.CreatedAt, &agent.UpdatedAt,
	)
	agent.Enabled = enabled != 0
	agent.IsSystem = isSystem != 0
	return agent, err
}
