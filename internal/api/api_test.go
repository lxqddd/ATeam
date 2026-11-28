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

	svc := NewSettingsService(store.NewSettingsRepo(db), "test-data-dir")
	if err := svc.SetTheme("sunset"); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetTheme("not-a-theme"); err == nil {
		t.Fatal("expected invalid theme error")
	}
	if err := svc.SetLeadModel("model-1"); err != nil {
		t.Fatal(err)
	}
	settings, err := svc.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if settings.Theme != "sunset" {
		t.Fatalf("unexpected theme: %s", settings.Theme)
	}
	if settings.LeadModelID != "model-1" {
		t.Fatalf("unexpected lead model: %s", settings.LeadModelID)
	}
	if settings.Locale != "zh-CN" {
		t.Fatalf("unexpected locale: %s", settings.Locale)
	}
}
