package store

import "testing"

func TestProviderRepoLifecycle(t *testing.T) {
	db := openTestDB(t)
	repo := NewProviderRepo(db)

	deepseek, err := repo.CreateProvider(Provider{
		Kind: "preset", PresetKey: "deepseek", ProviderKey: "deepseek",
		Name: "DeepSeek", BaseURL: "https://api.deepseek.com",
		APIType: "openai-completions", EnvVar: "DEEPSEEK_API_KEY", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	bailian, err := repo.CreateProvider(Provider{
		Kind: "custom", PresetKey: "bailian", ProviderKey: "bailian",
		Name: "百炼", BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
		APIType: "openai-completions", CompatJSON: `{"thinkingFormat":"qwen"}`, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := repo.CreateProvider(Provider{
		Kind: "custom", ProviderKey: "bailian", Name: "duplicate",
	}); err == nil {
		t.Fatal("expected duplicate provider_key error")
	}

	model, err := repo.UpsertModel(Model{
		ProviderID: bailian.ID, ModelKey: "qwen-max", DisplayName: "Qwen Max",
		ContextWindow: 131072, MaxTokens: 8192,
		InputModalities: `["text"]`, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	updated, err := repo.UpsertModel(Model{
		ProviderID: bailian.ID, ModelKey: "qwen-max", DisplayName: "Qwen Max 2",
		ContextWindow: 131072, MaxTokens: 8192,
		InputModalities: `["text"]`, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != model.ID || updated.DisplayName != "Qwen Max 2" {
		t.Fatalf("unexpected upsert: %#v", updated)
	}

	models, err := repo.ListModels(bailian.ID)
	if err != nil || len(models) != 1 {
		t.Fatalf("unexpected models: %#v %v", models, err)
	}

	if err := repo.SetModelEnabled(model.ID, false); err != nil {
		t.Fatal(err)
	}
	models, err = repo.ListModels(bailian.ID)
	if err != nil || models[0].Enabled {
		t.Fatalf("model was not disabled: %#v %v", models, err)
	}

	if err := repo.SetProviderTestResult(bailian.ID, "ok", "qwen-max"); err != nil {
		t.Fatal(err)
	}
	fetched, err := repo.GetProvider(bailian.ID)
	if err != nil || fetched.LastTestStatus != "ok" || fetched.LastTestModel != "qwen-max" {
		t.Fatalf("unexpected test result: %#v %v", fetched, err)
	}

	providers, err := repo.ListProviders()
	if err != nil || len(providers) != 2 {
		t.Fatalf("unexpected providers: %#v %v", providers, err)
	}
	if providers[0].ID != deepseek.ID {
		t.Fatalf("unexpected provider order: %#v", providers)
	}

	if err := repo.DeleteProvider(bailian.ID); err != nil {
		t.Fatal(err)
	}
	models, err = repo.ListModels(bailian.ID)
	if err != nil || len(models) != 0 {
		t.Fatalf("models were not cascaded: %#v %v", models, err)
	}
}
