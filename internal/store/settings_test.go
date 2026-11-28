package store

import (
	"path/filepath"
	"testing"
)

func TestSettingsRoundtrip(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}

	repo := NewSettingsRepo(db)
	if err := repo.Set("theme", "sunset"); err != nil {
		t.Fatal(err)
	}
	value, ok, err := repo.Get("theme")
	if err != nil || !ok || value != "sunset" {
		t.Fatalf("unexpected get: value=%q ok=%v err=%v", value, ok, err)
	}
	all, err := repo.All()
	if err != nil || all["theme"] != "sunset" {
		t.Fatalf("unexpected all: %v err=%v", all, err)
	}
}
