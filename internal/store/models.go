package store

import (
	"strings"

	"github.com/google/uuid"
)

const (
	// ModelSourceFetch marks models that came from provider introspection.
	ModelSourceFetch = "fetch"
	// ModelSourceManual marks models the user configured by hand.
	ModelSourceManual = "manual"
)

type Model struct {
	ID              string `json:"id"`
	ProviderID      string `json:"providerId"`
	ModelKey        string `json:"modelKey"`
	DisplayName     string `json:"displayName"`
	ContextWindow   int    `json:"contextWindow"`
	MaxTokens       int    `json:"maxTokens"`
	Reasoning       bool   `json:"reasoning"`
	InputModalities string `json:"inputModalities"`
	CostJSON        string `json:"costJson"`
	Enabled         bool   `json:"enabled"`
	Source          string `json:"source"`
}

func (r *ProviderRepo) UpsertModel(model Model) (Model, error) {
	if model.ID == "" {
		model.ID = uuid.NewString()
	}
	if model.InputModalities == "" {
		model.InputModalities = `["text"]`
	}
	if model.CostJSON == "" {
		model.CostJSON = "{}"
	}
	if model.ContextWindow == 0 {
		model.ContextWindow = 128000
	}
	if model.MaxTokens == 0 {
		model.MaxTokens = 16384
	}
	if model.Source == "" {
		model.Source = ModelSourceFetch
	}
	_, err := r.db.Exec(
		`INSERT INTO models (
			id, provider_id, model_key, display_name, context_window, max_tokens,
			reasoning, input_modalities, cost_json, enabled, source
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(provider_id, model_key) DO UPDATE SET
			display_name=excluded.display_name,
			context_window=excluded.context_window,
			max_tokens=excluded.max_tokens,
			reasoning=excluded.reasoning,
			input_modalities=excluded.input_modalities,
			cost_json=excluded.cost_json,
			enabled=excluded.enabled,
			source=excluded.source`,
		model.ID, model.ProviderID, model.ModelKey, model.DisplayName,
		model.ContextWindow, model.MaxTokens, boolInt(model.Reasoning),
		model.InputModalities, model.CostJSON, boolInt(model.Enabled),
		model.Source,
	)
	if err != nil {
		return Model{}, err
	}
	return r.modelByKey(model.ProviderID, model.ModelKey)
}

func (r *ProviderRepo) modelByKey(providerID, modelKey string) (Model, error) {
	row := r.db.QueryRow(
		`SELECT id, provider_id, model_key, display_name, context_window,
		        max_tokens, reasoning, input_modalities, cost_json, enabled, source
		 FROM models WHERE provider_id=? AND model_key=?`,
		providerID, modelKey,
	)
	return scanModel(row)
}

func (r *ProviderRepo) ListModels(providerID string) ([]Model, error) {
	rows, err := r.db.Query(
		`SELECT id, provider_id, model_key, display_name, context_window,
		        max_tokens, reasoning, input_modalities, cost_json, enabled, source
		 FROM models WHERE provider_id=? ORDER BY display_name ASC, model_key ASC`,
		providerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Model{}
	for rows.Next() {
		model, err := scanModel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, model)
	}
	return out, rows.Err()
}

func (r *ProviderRepo) DeleteModel(id string) error {
	_, err := r.db.Exec(`DELETE FROM models WHERE id=?`, id)
	return err
}

func (r *ProviderRepo) GetModel(id string) (Model, error) {
	row := r.db.QueryRow(
		`SELECT id, provider_id, model_key, display_name, context_window,
		        max_tokens, reasoning, input_modalities, cost_json, enabled, source
		 FROM models WHERE id=?`,
		id,
	)
	return scanModel(row)
}

func (r *ProviderRepo) DisableMissingFetchedModels(providerID string, keepKeys []string) error {
	// Manual rows are user-defined; a provider catalog that omits them must not
	// switch them off.
	if len(keepKeys) == 0 {
		_, err := r.db.Exec(
			`UPDATE models SET enabled=0 WHERE provider_id=? AND source=?`,
			providerID, ModelSourceFetch,
		)
		return err
	}
	placeholders := make([]string, len(keepKeys))
	args := make([]any, 0, len(keepKeys)+2)
	args = append(args, providerID, ModelSourceFetch)
	for i, key := range keepKeys {
		placeholders[i] = "?"
		args = append(args, key)
	}
	_, err := r.db.Exec(
		`UPDATE models SET enabled=0
		 WHERE provider_id=? AND source=? AND model_key NOT IN (`+strings.Join(placeholders, ",")+`)`,
		args...,
	)
	return err
}

func (r *ProviderRepo) SetModelEnabled(id string, enabled bool) error {
	_, err := r.db.Exec(`UPDATE models SET enabled=? WHERE id=?`, boolInt(enabled), id)
	return err
}

func scanModel(scanner interface{ Scan(...any) error }) (Model, error) {
	var model Model
	var reasoning, enabled int
	err := scanner.Scan(
		&model.ID, &model.ProviderID, &model.ModelKey, &model.DisplayName,
		&model.ContextWindow, &model.MaxTokens, &reasoning,
		&model.InputModalities, &model.CostJSON, &enabled, &model.Source,
	)
	model.Reasoning = reasoning != 0
	model.Enabled = enabled != 0
	return model, err
}
