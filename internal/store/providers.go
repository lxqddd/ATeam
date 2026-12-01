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
