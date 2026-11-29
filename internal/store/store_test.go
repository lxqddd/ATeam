package store

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestMigrateCreatesSchema(t *testing.T) {
	db := openTestDB(t)

	for _, table := range []string{
		"agents", "teams", "team_members", "conversations", "messages",
		"conversation_agent_state", "providers", "models", "app_settings",
	} {
		var name string
		err := db.QueryRow(
			`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, table,
		).Scan(&name)
		if err != nil {
			t.Fatalf("missing table %s: %v", table, err)
		}
	}

	var isSystem int
	if err := db.QueryRow(
		`SELECT is_system FROM agents WHERE id='__lead__'`,
	).Scan(&isSystem); err != nil {
		t.Fatalf("missing seeded lead agent: %v", err)
	}
	if isSystem != 1 {
		t.Fatalf("lead agent is_system = %d, want 1", isSystem)
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	db := openTestDB(t)
	if err := Migrate(db); err != nil {
		t.Fatalf("second migrate failed: %v", err)
	}
}

func TestOpenEnablesWAL(t *testing.T) {
	db := openTestDB(t)
	var mode string
	if err := db.QueryRow(`PRAGMA journal_mode`).Scan(&mode); err != nil {
		t.Fatal(err)
	}
	if mode != "wal" {
		t.Fatalf("journal_mode = %q, want wal", mode)
	}
}

func TestBackupDatabaseAndPrune(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ateam.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	if err := backupDatabase(db, 5); err != nil {
		t.Fatal(err)
	}
	backupPath := path + ".bak-5"
	info, err := os.Stat(backupPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() == 0 {
		t.Fatal("backup is empty")
	}
	for _, version := range []string{"1", "2", "4"} {
		if err := os.WriteFile(path+".bak-"+version, []byte("old"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := pruneBackups(path, 2); err != nil {
		t.Fatal(err)
	}
	for _, version := range []string{"5", "4"} {
		if _, err := os.Stat(path + ".bak-" + version); err != nil {
			t.Fatalf("expected backup %s: %v", version, err)
		}
	}
	for _, version := range []string{"1", "2"} {
		if _, err := os.Stat(path + ".bak-" + version); !os.IsNotExist(err) {
			t.Fatalf("backup %s should be pruned: %v", version, err)
		}
	}
}
