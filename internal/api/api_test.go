package api

import (
	"path/filepath"
	"testing"

	"github.com/lxqddd/ATeam/internal/store"
)

func TestSetThemeValidation(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}

	svc := NewSettingsService(store.NewSettingsRepo(db), store.NewProviderRepo(db), "test-data-dir")
	if err := svc.SetTheme("sunset"); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetTheme("not-a-theme"); err == nil {
		t.Fatal("expected invalid theme error")
	}

	providers := store.NewProviderRepo(db)
	provider, err := providers.CreateProvider(store.Provider{
		Kind: "preset", PresetKey: "deepseek", ProviderKey: "deepseek",
		Name: "DeepSeek", APIType: "openai-completions",
		EnvVar: "DEEPSEEK_API_KEY", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	model, err := providers.UpsertModel(store.Model{
		ProviderID: provider.ID, ModelKey: "deepseek-chat",
		DisplayName: "DeepSeek Chat", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SetLeadModel("missing"); err == nil {
		t.Fatal("expected missing model error")
	}
	if err := svc.SetLeadModel(model.ID); err != nil {
		t.Fatal(err)
	}
	settings, err := svc.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if settings.Theme != "sunset" {
		t.Fatalf("unexpected theme: %s", settings.Theme)
	}
	if settings.LeadModelID != model.ID {
		t.Fatalf("unexpected lead model: %s", settings.LeadModelID)
	}
	if settings.Locale != "zh-CN" {
		t.Fatalf("unexpected locale: %s", settings.Locale)
	}
	if settings.BackgroundDim != defaultBackgroundDim ||
		settings.BackgroundBlur != defaultBackgroundBlur {
		t.Fatalf(
			"unexpected background defaults: %v %v",
			settings.BackgroundDim, settings.BackgroundBlur,
		)
	}
	if err := svc.SetLocale("fr-FR"); err == nil {
		t.Fatal("expected invalid locale error")
	}
	if err := svc.SetLocale("en-US"); err != nil {
		t.Fatal(err)
	}
	settings, err = svc.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if settings.Locale != "en-US" {
		t.Fatalf("unexpected locale: %s", settings.Locale)
	}
}
