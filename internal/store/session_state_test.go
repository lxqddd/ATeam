package store

import (
	"path/filepath"
	"testing"
)

func TestSessionStateRepo(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}

	repo := NewSessionStateRepo(db)
	path, err := repo.Get("__default__", "__lead__")
	if err != nil || path != "" {
		t.Fatalf("unexpected initial path: %q %v", path, err)
	}
	if err := repo.SetSessionPath("__default__", "__lead__", "/tmp/session.jsonl"); err != nil {
		t.Fatal(err)
	}
	path, err = repo.Get("__default__", "__lead__")
	if err != nil || path != "/tmp/session.jsonl" {
		t.Fatalf("unexpected path: %q %v", path, err)
	}
	if err := repo.Touch("__default__", "__lead__"); err != nil {
		t.Fatal(err)
	}

	confirmed, err := repo.ToolsConfirmed("__default__", "__lead__")
	if err != nil || confirmed {
		t.Fatalf("unexpected initial confirmation: %v %v", confirmed, err)
	}
	if err := repo.SetToolsConfirmed("__default__", "__lead__"); err != nil {
		t.Fatal(err)
	}
	confirmed, err = repo.ToolsConfirmed("__default__", "__lead__")
	if err != nil || !confirmed {
		t.Fatalf("confirmation not persisted: %v %v", confirmed, err)
	}
}
