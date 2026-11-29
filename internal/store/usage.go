package store

import (
	"database/sql"
	"time"
)

type AgentUsage struct {
	ConversationID   string   `json:"conversationId"`
	AgentID          string   `json:"agentId"`
	InputTokens      int64    `json:"inputTokens"`
	OutputTokens     int64    `json:"outputTokens"`
	CacheReadTokens  int64    `json:"cacheReadTokens"`
	CacheWriteTokens int64    `json:"cacheWriteTokens"`
	TotalTokens      int64    `json:"totalTokens"`
	Cost             float64  `json:"cost"`
	ContextTokens    *int64   `json:"contextTokens,omitempty"`
	ContextWindow    int64    `json:"contextWindow"`
	ContextPercent   *float64 `json:"contextPercent,omitempty"`
	UpdatedAt        string   `json:"updatedAt"`
}

type UsageRepo struct {
	db *sql.DB
}

func NewUsageRepo(db *sql.DB) *UsageRepo {
	return &UsageRepo{db: db}
}

func (r *UsageRepo) Upsert(usage AgentUsage) error {
	var contextTokens any
	if usage.ContextTokens != nil {
		contextTokens = *usage.ContextTokens
	}
	var contextPercent any
	if usage.ContextPercent != nil {
		contextPercent = *usage.ContextPercent
	}
	_, err := r.db.Exec(
		`INSERT INTO agent_usage (
			conversation_id, agent_id, input_tokens, output_tokens,
			cache_read_tokens, cache_write_tokens, total_tokens, cost,
			context_tokens, context_window, context_percent, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(conversation_id, agent_id) DO UPDATE SET
			input_tokens=excluded.input_tokens,
			output_tokens=excluded.output_tokens,
			cache_read_tokens=excluded.cache_read_tokens,
			cache_write_tokens=excluded.cache_write_tokens,
			total_tokens=excluded.total_tokens,
			cost=excluded.cost,
			context_tokens=excluded.context_tokens,
			context_window=excluded.context_window,
			context_percent=excluded.context_percent,
			updated_at=excluded.updated_at`,
		usage.ConversationID, usage.AgentID, usage.InputTokens,
		usage.OutputTokens, usage.CacheReadTokens, usage.CacheWriteTokens,
		usage.TotalTokens, usage.Cost, contextTokens, usage.ContextWindow,
		contextPercent, time.Now().UTC().Format(time.RFC3339),
	)
	return err
}

func (r *UsageRepo) List(conversationID string) ([]AgentUsage, error) {
	rows, err := r.db.Query(
		`SELECT conversation_id, agent_id, input_tokens, output_tokens,
		        cache_read_tokens, cache_write_tokens, total_tokens, cost,
		        context_tokens, context_window, context_percent, updated_at
		 FROM agent_usage
		 WHERE conversation_id=?
		 ORDER BY updated_at DESC`,
		conversationID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	usages := []AgentUsage{}
	for rows.Next() {
		var usage AgentUsage
		var contextTokens sql.NullInt64
		var contextPercent sql.NullFloat64
		if err := rows.Scan(
			&usage.ConversationID, &usage.AgentID, &usage.InputTokens,
			&usage.OutputTokens, &usage.CacheReadTokens,
			&usage.CacheWriteTokens, &usage.TotalTokens, &usage.Cost,
			&contextTokens, &usage.ContextWindow, &contextPercent,
			&usage.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if contextTokens.Valid {
			value := contextTokens.Int64
			usage.ContextTokens = &value
		}
		if contextPercent.Valid {
			value := contextPercent.Float64
			usage.ContextPercent = &value
		}
		usages = append(usages, usage)
	}
	return usages, rows.Err()
}
