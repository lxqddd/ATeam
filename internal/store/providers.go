package store

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Provider struct {
	ID             string `json:"id"`
	Kind           string `json:"kind"`
	PresetKey      string `json:"presetKey,omitempty"`
	ProviderKey    string `json:"providerKey"`
	Name           string `json:"name"`
	BaseURL        string `json:"baseUrl"`
	APIType        string `json:"apiType"`
	EnvVar         string `json:"envVar"`
	CompatJSON     string `json:"compatJson,omitempty"`
	Enabled        bool   `json:"enabled"`
	LastTestStatus string `json:"lastTestStatus,omitempty"`
	LastTestModel  string `json:"lastTestModel,omitempty"`
	LastTestedAt   string `json:"lastTestedAt,omitempty"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
}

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
}

type ProviderRepo struct {
	db *sql.DB
}

func NewProviderRepo(db *sql.DB) *ProviderRepo {
	return &ProviderRepo{db: db}
}

func (r *ProviderRepo) CreateProvider(provider Provider) (Provider, error) {
	if provider.ID == "" {
		provider.ID = uuid.NewString()
	}
	now := time.Now().UTC().Format(time.RFC3339)
	provider.CreatedAt = now
	provider.UpdatedAt = now
	if provider.CompatJSON == "" {
		provider.CompatJSON = "{}"
	}
	_, err := r.db.Exec(
		`INSERT INTO providers (
			id, kind, preset_key, provider_key, name, base_url, api_type, env_var,
			compat_json, enabled, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		provider.ID, provider.Kind, nullable(provider.PresetKey), provider.ProviderKey,
		provider.Name, provider.BaseURL, provider.APIType, provider.EnvVar,
		provider.CompatJSON, boolInt(provider.Enabled), now, now,
	)
	if err != nil {
		return Provider{}, err
	}
	return provider, nil
}

func (r *ProviderRepo) UpdateProvider(provider Provider) error {
	if provider.CompatJSON == "" {
		provider.CompatJSON = "{}"
	}
	_, err := r.db.Exec(
		`UPDATE providers SET
			kind=?, preset_key=?, provider_key=?, name=?, base_url=?, api_type=?,
			env_var=?, compat_json=?, enabled=?, updated_at=?
		 WHERE id=?`,
		provider.Kind, nullable(provider.PresetKey), provider.ProviderKey,
		provider.Name, provider.BaseURL, provider.APIType, provider.EnvVar,
		provider.CompatJSON, boolInt(provider.Enabled),
		time.Now().UTC().Format(time.RFC3339), provider.ID,
	)
	return err
}

func (r *ProviderRepo) DeleteProvider(id string) error {
	_, err := r.db.Exec(`DELETE FROM providers WHERE id=?`, id)
	return err
}

func (r *ProviderRepo) GetProvider(id string) (Provider, error) {
	row := r.db.QueryRow(
		`SELECT id, kind, COALESCE(preset_key,''), provider_key, name, base_url,
		        api_type, env_var, compat_json, enabled, last_test_status,
		        last_test_model, last_tested_at, created_at, updated_at
		 FROM providers WHERE id=?`,
		id,
	)
	return scanProvider(row)
}

func (r *ProviderRepo) ListProviders() ([]Provider, error) {
	rows, err := r.db.Query(
		`SELECT id, kind, COALESCE(preset_key,''), provider_key, name, base_url,
		        api_type, env_var, compat_json, enabled, last_test_status,
		        last_test_model, last_tested_at, created_at, updated_at
		 FROM providers ORDER BY created_at ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Provider{}
	for rows.Next() {
		provider, err := scanProvider(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, provider)
	}
	return out, rows.Err()
}

func (r *ProviderRepo) SetProviderTestResult(id, status, model string) error {
	_, err := r.db.Exec(
		`UPDATE providers
		 SET last_test_status=?, last_test_model=?, last_tested_at=?, updated_at=?
		 WHERE id=?`,
		status, model, time.Now().UTC().Format(time.RFC3339),
		time.Now().UTC().Format(time.RFC3339), id,
	)
	return err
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
	_, err := r.db.Exec(
		`INSERT INTO models (
			id, provider_id, model_key, display_name, context_window, max_tokens,
			reasoning, input_modalities, cost_json, enabled
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(provider_id, model_key) DO UPDATE SET
			display_name=excluded.display_name,
			context_window=excluded.context_window,
			max_tokens=excluded.max_tokens,
			reasoning=excluded.reasoning,
			input_modalities=excluded.input_modalities,
			cost_json=excluded.cost_json,
			enabled=excluded.enabled`,
		model.ID, model.ProviderID, model.ModelKey, model.DisplayName,
		model.ContextWindow, model.MaxTokens, boolInt(model.Reasoning),
		model.InputModalities, model.CostJSON, boolInt(model.Enabled),
	)
	if err != nil {
		return Model{}, err
	}
	return r.modelByKey(model.ProviderID, model.ModelKey)
}

func (r *ProviderRepo) modelByKey(providerID, modelKey string) (Model, error) {
	row := r.db.QueryRow(
		`SELECT id, provider_id, model_key, display_name, context_window,
		        max_tokens, reasoning, input_modalities, cost_json, enabled
		 FROM models WHERE provider_id=? AND model_key=?`,
		providerID, modelKey,
	)
	return scanModel(row)
}

func (r *ProviderRepo) ListModels(providerID string) ([]Model, error) {
	rows, err := r.db.Query(
		`SELECT id, provider_id, model_key, display_name, context_window,
		        max_tokens, reasoning, input_modalities, cost_json, enabled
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

func (r *ProviderRepo) SetModelEnabled(id string, enabled bool) error {
	_, err := r.db.Exec(`UPDATE models SET enabled=? WHERE id=?`, boolInt(enabled), id)
	return err
}

func scanProvider(scanner interface{ Scan(...any) error }) (Provider, error) {
	var provider Provider
	var enabled int
	err := scanner.Scan(
		&provider.ID, &provider.Kind, &provider.PresetKey, &provider.ProviderKey,
		&provider.Name, &provider.BaseURL, &provider.APIType, &provider.EnvVar,
		&provider.CompatJSON, &enabled, &provider.LastTestStatus,
		&provider.LastTestModel, &provider.LastTestedAt,
		&provider.CreatedAt, &provider.UpdatedAt,
	)
	provider.Enabled = enabled != 0
	return provider, err
}

func scanModel(scanner interface{ Scan(...any) error }) (Model, error) {
	var model Model
	var reasoning, enabled int
	err := scanner.Scan(
		&model.ID, &model.ProviderID, &model.ModelKey, &model.DisplayName,
		&model.ContextWindow, &model.MaxTokens, &reasoning,
		&model.InputModalities, &model.CostJSON, &enabled,
	)
	model.Reasoning = reasoning != 0
	model.Enabled = enabled != 0
	return model, err
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
