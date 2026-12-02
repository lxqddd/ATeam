package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lxqddd/ATeam/internal/app"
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
	svc := NewProviderService(repo, settings, secrets, t.TempDir(), app.NewRedactor(), nil)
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

func modelByKey(t *testing.T, models []store.Model, key string) store.Model {
	t.Helper()
	for _, model := range models {
		if model.ModelKey == key {
			return model
		}
	}
	t.Fatalf("model %q not found in %#v", key, models)
	return store.Model{}
}

func TestFetchModelsKeepsDisabledModelsDisabled(t *testing.T) {
	svc, repo, _, _ := newTestProviderService(t)
	provider, err := svc.AddPreset("bailian")
	if err != nil {
		t.Fatal(err)
	}
	catalog := []ModelInfo{
		{ID: "qwen-max", Name: "Qwen Max", ContextWindow: 131072, MaxTokens: 8192, Input: []string{"text"}},
		{ID: "qwen-plus", Name: "Qwen Plus", ContextWindow: 131072, MaxTokens: 8192, Input: []string{"text"}},
	}
	svc.fetchFn = func(
		context.Context, store.Provider, map[string]string, string,
	) ([]ModelInfo, error) {
		return catalog, nil
	}
	models, err := svc.FetchModels(provider.ID)
	if err != nil {
		t.Fatal(err)
	}
	plus := modelByKey(t, models, "qwen-plus")
	if err := repo.SetModelEnabled(plus.ID, false); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.FetchModels(provider.ID); err != nil {
		t.Fatal(err)
	}
	models, err = repo.ListModels(provider.ID)
	if err != nil {
		t.Fatal(err)
	}
	if modelByKey(t, models, "qwen-plus").Enabled {
		t.Fatal("fetch re-enabled a disabled model")
	}
	if !modelByKey(t, models, "qwen-max").Enabled {
		t.Fatal("fetch disabled an enabled model")
	}
}

func TestFetchModelsPreservesManualOverrides(t *testing.T) {
	svc, repo, _, _ := newTestProviderService(t)
	provider, err := svc.AddPreset("bailian")
	if err != nil {
		t.Fatal(err)
	}
	svc.fetchFn = func(
		context.Context, store.Provider, map[string]string, string,
	) ([]ModelInfo, error) {
		return []ModelInfo{{
			ID: "qwen-max", Name: "Qwen Max", ContextWindow: 131072,
			MaxTokens: 8192, Input: []string{"text"},
			Cost: json.RawMessage(`{"input":2}`),
		}}, nil
	}
	if _, err := svc.FetchModels(provider.ID); err != nil {
		t.Fatal(err)
	}

	saved, err := svc.SaveModel(ModelInput{
		ProviderID: provider.ID, ModelKey: "qwen-max", DisplayName: "My Qwen",
		ContextWindow: 64000, MaxTokens: 4096, Reasoning: true,
		InputModalities: []string{"text", "image"}, CostJSON: `{"input":1}`,
		Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Source != store.ModelSourceManual {
		t.Fatalf("manual save source = %q, want %q", saved.Source, store.ModelSourceManual)
	}

	svc.fetchFn = func(
		context.Context, store.Provider, map[string]string, string,
	) ([]ModelInfo, error) {
		return []ModelInfo{{
			ID: "qwen-max", Name: "Qwen Max 2", ContextWindow: 200000,
			MaxTokens: 16384, Input: []string{"text"},
			Cost: json.RawMessage(`{"input":2}`),
		}}, nil
	}
	if _, err := svc.FetchModels(provider.ID); err != nil {
		t.Fatal(err)
	}
	models, err := repo.ListModels(provider.ID)
	if err != nil {
		t.Fatal(err)
	}
	model := modelByKey(t, models, "qwen-max")
	if model.DisplayName != "My Qwen" || model.ContextWindow != 64000 ||
		model.MaxTokens != 4096 {
		t.Fatalf("manual overrides were overwritten: %#v", model)
	}
	if !model.Enabled {
		t.Fatal("manual model was disabled by a fetch")
	}
}

func TestFetchModelsAddsNewModelsEnabled(t *testing.T) {
	svc, _, _, _ := newTestProviderService(t)
	provider, err := svc.AddPreset("bailian")
	if err != nil {
		t.Fatal(err)
	}
	svc.fetchFn = func(
		context.Context, store.Provider, map[string]string, string,
	) ([]ModelInfo, error) {
		return []ModelInfo{
			{ID: "qwen-max", Name: "Qwen Max", Input: []string{"text"}},
			{ID: "qwen-plus", Name: "Qwen Plus", Input: []string{"text"}},
		}, nil
	}
	models, err := svc.FetchModels(provider.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 2 {
		t.Fatalf("unexpected models: %#v", models)
	}
	for _, model := range models {
		if !model.Enabled {
			t.Fatalf("new model %s is not enabled", model.ModelKey)
		}
		if model.Source != store.ModelSourceFetch {
			t.Fatalf("model %s source = %q, want %q", model.ModelKey, model.Source, store.ModelSourceFetch)
		}
	}
}

func TestFetchModelsKeepsManualModelsNotInCatalog(t *testing.T) {
	svc, repo, _, _ := newTestProviderService(t)
	provider, err := svc.AddPreset("bailian")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SaveModel(ModelInput{
		ProviderID: provider.ID, ModelKey: "local-only", DisplayName: "Local",
		ContextWindow: 32000, MaxTokens: 4096,
		InputModalities: []string{"text"}, Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	svc.fetchFn = func(
		context.Context, store.Provider, map[string]string, string,
	) ([]ModelInfo, error) {
		return []ModelInfo{{ID: "qwen-max", Name: "Qwen Max", Input: []string{"text"}}}, nil
	}
	if _, err := svc.FetchModels(provider.ID); err != nil {
		t.Fatal(err)
	}
	models, err := repo.ListModels(provider.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !modelByKey(t, models, "local-only").Enabled {
		t.Fatal("manual model was disabled because the catalog omitted it")
	}
}

func TestMergeFetchedModel(t *testing.T) {
	t.Run("new model joins enabled with id fallbacks", func(t *testing.T) {
		model := mergeFetchedModel("p1", nil, ModelInfo{ID: "m1"})
		if model.ModelKey != "m1" || model.DisplayName != "m1" || !model.Enabled ||
			model.Source != store.ModelSourceFetch {
			t.Fatalf("unexpected merge: %#v", model)
		}
	})

	t.Run("fetched row refreshes catalog and keeps enabled", func(t *testing.T) {
		existing := store.Model{
			ID: "row", ProviderID: "p1", ModelKey: "m1", DisplayName: "Old",
			ContextWindow: 8000, MaxTokens: 1000, Enabled: false,
			InputModalities: `["text"]`, CostJSON: `{"input":1}`,
			Source: store.ModelSourceFetch,
		}
		model := mergeFetchedModel("p1", &existing, ModelInfo{
			ID: "m1", Name: "New", ContextWindow: 32000, MaxTokens: 4000,
			Input: []string{"text", "image"},
			Cost:  json.RawMessage(`{"input":2}`),
		})
		if model.ID != "row" || model.DisplayName != "New" ||
			model.ContextWindow != 32000 || model.MaxTokens != 4000 ||
			model.Enabled || model.Source != store.ModelSourceFetch ||
			model.InputModalities != `["text","image"]` ||
			model.CostJSON != `{"input":2}` {
			t.Fatalf("unexpected merge: %#v", model)
		}
	})

	t.Run("absent catalog facts keep stored values", func(t *testing.T) {
		existing := store.Model{
			ID: "row", ProviderID: "p1", ModelKey: "m1", DisplayName: "Keep",
			ContextWindow: 64000, MaxTokens: 4096, Enabled: true,
			InputModalities: `["text","image"]`, CostJSON: `{"input":3}`,
			Source: store.ModelSourceFetch,
		}
		model := mergeFetchedModel("p1", &existing, ModelInfo{
			ID: "m1", Cost: json.RawMessage("null"),
		})
		if model.DisplayName != "Keep" || model.ContextWindow != 64000 ||
			model.MaxTokens != 4096 || model.InputModalities != `["text","image"]` ||
			model.CostJSON != `{"input":3}` {
			t.Fatalf("catalog gaps erased stored values: %#v", model)
		}
	})

	t.Run("manual row is untouched", func(t *testing.T) {
		existing := store.Model{
			ID: "row", ProviderID: "p1", ModelKey: "m1", DisplayName: "Mine",
			ContextWindow: 1000, MaxTokens: 100, Enabled: true,
			Source: store.ModelSourceManual,
		}
		model := mergeFetchedModel("p1", &existing, ModelInfo{
			ID: "m1", Name: "Theirs", ContextWindow: 9000, MaxTokens: 900,
		})
		if model != existing {
			t.Fatalf("manual model changed: %#v", model)
		}
	})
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
	svc := NewProviderService(repo, store.NewSettingsRepo(db), secrets, t.TempDir(), app.NewRedactor(), nil)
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

func TestProviderTestRedactsKeyFromError(t *testing.T) {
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
	const key = "sk-test-abcdefgh12345678"
	if err := svc.secrets.SetKey(provider.ID, provider.ProviderKey, key); err != nil {
		t.Fatal(err)
	}
	svc.testFn = func(
		_ context.Context, _ store.Provider, _ store.Model,
		env map[string]string, _ string,
	) (ProviderTestResult, error) {
		return ProviderTestResult{}, fmt.Errorf(
			"401 unauthorized: key=%s", env["DEEPSEEK_API_KEY"],
		)
	}

	result, err := svc.TestProvider(provider.ID)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(result.Error, key) {
		t.Fatalf("key leaked into test result: %s", result.Error)
	}
	if !strings.Contains(result.Error, "401 unauthorized") {
		t.Fatalf("non-sensitive error was lost: %s", result.Error)
	}
}

func TestFetchModelsRedactsKeyFromError(t *testing.T) {
	svc, _, _, _ := newTestProviderService(t)
	provider, err := svc.AddPreset("deepseek")
	if err != nil {
		t.Fatal(err)
	}
	const key = "sk-test-abcdefgh12345678"
	if err := svc.secrets.SetKey(provider.ID, provider.ProviderKey, key); err != nil {
		t.Fatal(err)
	}
	svc.fetchFn = func(
		_ context.Context, _ store.Provider, env map[string]string, _ string,
	) ([]ModelInfo, error) {
		return nil, fmt.Errorf("bad key %s", env["DEEPSEEK_API_KEY"])
	}

	_, err = svc.FetchModels(provider.ID)
	if err == nil {
		t.Fatal("expected fetch error")
	}
	if strings.Contains(err.Error(), key) {
		t.Fatalf("key leaked into error: %v", err)
	}
	if !strings.Contains(err.Error(), "bad key") {
		t.Fatalf("non-sensitive error was lost: %v", err)
	}
}
