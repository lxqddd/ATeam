package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lxqddd/ATeam/internal/secret"
	"github.com/lxqddd/ATeam/internal/store"
)

func newTestProviderService(t *testing.T) (*ProviderService, *store.ProviderRepo, *store.SettingsRepo, *sql.DB) {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	repo := store.NewProviderRepo(db)
	settings := store.NewSettingsRepo(db)
	secrets := secret.NewAuthFile(filepath.Join(t.TempDir(), "auth.json"))
	svc := NewProviderService(repo, settings, secrets, t.TempDir())
	return svc, repo, settings, db
}

func TestProviderServicePresets(t *testing.T) {
	svc, _, _, _ := newTestProviderService(t)

	deepseek, err := svc.AddPreset("deepseek")
	if err != nil {
		t.Fatal(err)
	}
	if deepseek.Kind != "preset" || deepseek.ProviderKey != "deepseek" ||
		deepseek.EnvVar != "DEEPSEEK_API_KEY" || !deepseek.Enabled {
		t.Fatalf("unexpected deepseek provider: %#v", deepseek)
	}

	bailian, err := svc.AddPreset("bailian")
	if err != nil {
		t.Fatal(err)
	}
	if bailian.Kind != "custom" || bailian.ProviderKey != "bailian" ||
		bailian.EnvVar != "ATEAM_PROVIDER_BAILIAN_KEY" {
		t.Fatalf("unexpected bailian provider: %#v", bailian)
	}
	if !strings.Contains(bailian.CompatJSON, "qwen") {
		t.Fatalf("unexpected bailian compat: %s", bailian.CompatJSON)
	}

	custom, err := svc.CreateProvider(ProviderInput{
		Name: "My Provider", BaseURL: "https://example.com/v1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if custom.ProviderKey != "my-provider" ||
		custom.EnvVar != "ATEAM_PROVIDER_MY_PROVIDER_KEY" {
		t.Fatalf("unexpected custom provider: %#v", custom)
	}
}

func TestProviderServiceDeleteProtection(t *testing.T) {
	svc, repo, settings, db := newTestProviderService(t)

	provider, err := svc.AddPreset("deepseek")
	if err != nil {
		t.Fatal(err)
	}
	model, err := repo.UpsertModel(store.Model{
		ProviderID: provider.ID, ModelKey: "deepseek-chat",
		DisplayName: "DeepSeek Chat", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(
		`INSERT INTO agents (
			id, name, model_id, tools_level, enabled, is_system, created_at, updated_at
		) VALUES ('a1', 'Agent A', ?, 'none', 1, 0, datetime('now'), datetime('now'))`,
		model.ID,
	); err != nil {
		t.Fatal(err)
	}

	if err := svc.DeleteProvider(provider.ID); err == nil ||
		!strings.Contains(err.Error(), "Agent A") {
		t.Fatalf("expected agent reference error, got %v", err)
	}
	if err := svc.DeleteModel(model.ID); err == nil ||
		!strings.Contains(err.Error(), "Agent A") {
		t.Fatalf("expected model reference error, got %v", err)
	}

	if _, err := db.Exec(`DELETE FROM agents WHERE id='a1'`); err != nil {
		t.Fatal(err)
	}
	if err := settings.Set("leadModelId", model.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteModel(model.ID); err == nil ||
		!strings.Contains(err.Error(), "lead agent") {
		t.Fatalf("expected lead reference error, got %v", err)
	}
	if err := settings.Set("leadModelId", ""); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteProvider(provider.ID); err != nil {
		t.Fatal(err)
	}
}

func TestPickTestModelPrefersDeepSeek(t *testing.T) {
	models := []store.Model{
		{ModelKey: "qwen-max", DisplayName: "Qwen Max", Enabled: true},
		{ModelKey: "deepseek-chat", DisplayName: "DeepSeek", Enabled: true},
	}
	model, ok := pickTestModel(models)
	if !ok || model.ModelKey != "deepseek-chat" {
		t.Fatalf("unexpected model: %#v %v", model, ok)
	}
	if _, ok := pickTestModel([]store.Model{{Enabled: false}}); ok {
		t.Fatal("expected no enabled model")
	}
}

func TestTestProviderStoresStatus(t *testing.T) {
	svc, repo, _, _ := newTestProviderService(t)
	provider, err := svc.AddPreset("deepseek")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.UpsertModel(store.Model{
		ProviderID: provider.ID, ModelKey: "deepseek-chat",
		DisplayName: "DeepSeek Chat", Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	svc.testFn = func(
		context.Context, store.Provider, store.Model,
		map[string]string, string,
	) (ProviderTestResult, error) {
		return ProviderTestResult{Success: true, LatencyMS: 12, Model: "deepseek-chat", Reply: "OK"}, nil
	}

	result, err := svc.TestProvider(provider.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success || result.LatencyMS != 12 {
		t.Fatalf("unexpected result: %#v", result)
	}
	updated, err := repo.GetProvider(provider.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.LastTestStatus != "ok" || updated.LastTestModel != "deepseek-chat" {
		t.Fatalf("unexpected test status: %#v", updated)
	}
}

func TestFetchModelsMergesAndDisablesMissing(t *testing.T) {
	svc, repo, _, _ := newTestProviderService(t)
	provider, err := svc.AddPreset("bailian")
	if err != nil {
		t.Fatal(err)
	}

	svc.fetchFn = func(
		context.Context, store.Provider, map[string]string, string,
	) ([]ModelInfo, error) {
		return []ModelInfo{
			{ID: "qwen-max", Name: "Qwen Max", ContextWindow: 131072, MaxTokens: 8192, Input: []string{"text"}},
			{ID: "qwen-plus", Name: "Qwen Plus", ContextWindow: 131072, MaxTokens: 8192, Input: []string{"text"}},
		}, nil
	}
	models, err := svc.FetchModels(provider.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 2 {
		t.Fatalf("unexpected models: %#v", models)
	}

	svc.fetchFn = func(
		context.Context, store.Provider, map[string]string, string,
	) ([]ModelInfo, error) {
		return []ModelInfo{
			{ID: "qwen-max", Name: "Qwen Max", ContextWindow: 131072, MaxTokens: 8192, Input: []string{"text"}},
		}, nil
	}
	if _, err := svc.FetchModels(provider.ID); err != nil {
		t.Fatal(err)
	}
	models, err = repo.ListModels(provider.ID)
	if err != nil {
		t.Fatal(err)
	}
	byKey := map[string]store.Model{}
	for _, model := range models {
		byKey[model.ModelKey] = model
	}
	if !byKey["qwen-max"].Enabled {
		t.Fatal("qwen-max should stay enabled")
	}
	if byKey["qwen-plus"].Enabled {
		t.Fatal("qwen-plus should be disabled after disappearing")
	}
}

func TestSaveProviderKeyUsesSecretStore(t *testing.T) {
	svc, _, _, _ := newTestProviderService(t)
	provider, err := svc.AddPreset("deepseek")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SaveProviderKey(provider.ID, "sk-test"); err != nil {
		t.Fatal(err)
	}
	value, err := svc.secrets.GetKey(provider.ID, provider.ProviderKey)
	if err != nil || value != "sk-test" {
		t.Fatalf("unexpected secret: %q %v", value, err)
	}
}

func TestProviderKeySavedToAuthFile(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	authPath := filepath.Join(dir, "auth.json")
	secrets := secret.NewStore(authPath, filepath.Join(dir, "secrets.json"))
	repo := store.NewProviderRepo(db)
	svc := NewProviderService(repo, store.NewSettingsRepo(db), secrets, t.TempDir())
	provider, err := svc.AddPreset("deepseek")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SaveProviderKey(provider.ID, "sk-file"); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(authPath)
	if err != nil {
		t.Fatal(err)
	}
	var file map[string]struct {
		Type string `json:"type"`
		Key  string `json:"key"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	if file["deepseek"].Type != "api" || file["deepseek"].Key != "sk-file" {
		t.Fatalf("unexpected auth file: %s", raw)
	}
	info, err := os.Stat(authPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("auth mode = %o", info.Mode().Perm())
	}
	if _, err := os.Stat(filepath.Join(dir, "secrets.json")); !os.IsNotExist(err) {
		t.Fatal("legacy secrets.json should not be created")
	}
}

func TestProviderKeyMovesWhenProviderKeyChanges(t *testing.T) {
	svc, _, _, _ := newTestProviderService(t)
	provider, err := svc.AddPreset("deepseek")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SaveProviderKey(provider.ID, "sk-test"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateProvider(provider.ID, ProviderInput{
		Name: provider.Name, Kind: provider.Kind, ProviderKey: "deepseek-next",
		BaseURL: provider.BaseURL, APIType: provider.APIType,
		EnvVar: provider.EnvVar, CompatJSON: provider.CompatJSON, Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	value, err := svc.secrets.GetKey(provider.ID, "deepseek-next")
	if err != nil || value != "sk-test" {
		t.Fatalf("moved secret missing: %q %v", value, err)
	}
	if _, err := svc.secrets.GetKey(provider.ID, "deepseek"); err == nil {
		t.Fatal("old provider key still has a secret")
	}
}

func TestSaveModel(t *testing.T) {
	svc, repo, _, _ := newTestProviderService(t)
	provider, err := svc.AddPreset("bailian")
	if err != nil {
		t.Fatal(err)
	}
	model, err := svc.SaveModel(ModelInput{
		ProviderID: provider.ID, ModelKey: "qwen-max", DisplayName: "Qwen Max",
		ContextWindow: 131072, MaxTokens: 8192, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if model.ModelKey != "qwen-max" || !model.Enabled {
		t.Fatalf("unexpected model: %#v", model)
	}
	models, err := repo.ListModels(provider.ID)
	if err != nil || len(models) != 1 {
		t.Fatalf("unexpected models: %#v %v", models, err)
	}
}
