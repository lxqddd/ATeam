package store

import (
	"path/filepath"
	"testing"
)

// TestMigrateRebuildKeepsConversationData starts from a database created by
// the pre-rebuild migrations, then checks that the conversations table rebuild
// keeps every conversation, message and tool log and restricts team deletes.
func TestMigrateRebuildKeepsConversationData(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "old.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	if _, err := db.Exec(`CREATE TABLE schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL
	)`); err != nil {
		t.Fatal(err)
	}
	names, err := migrationNames()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		version, err := migrationVersion(name)
		if err != nil {
			t.Fatal(err)
		}
		if version >= 9 {
			continue
		}
		body, err := migrations.ReadFile("migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		tx, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(string(body)); err != nil {
			t.Fatalf("apply %s: %v", name, err)
		}
		if _, err := tx.Exec(
			`INSERT INTO schema_migrations(version, applied_at) VALUES (?, datetime('now'))`,
			version,
		); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}

	for _, statement := range []string{
		`INSERT INTO teams (id, name, created_at, updated_at)
		 VALUES ('t-old', '旧团队', datetime('now'), datetime('now'))`,
		`INSERT INTO conversations (
			id, team_id, title, workspace_path, archived, last_read_seq,
			created_at, updated_at
		 ) VALUES ('c-old', 't-old', '历史会话', '', 0, 0,
			datetime('now'), datetime('now'))`,
		`INSERT INTO messages (
			id, conversation_id, seq, role, content_json, content_text,
			status, route_json, usage_json, error, created_at, updated_at
		 ) VALUES ('m-old', 'c-old', 1, 'user', '[]', 'hello', 'done', '', '', '',
			datetime('now'), datetime('now'))`,
		`INSERT INTO tool_logs (
			id, conversation_id, agent_id, message_id, tool_call_id, tool_name,
			arguments, result, is_error, created_at, updated_at
		 ) VALUES ('l-old', 'c-old', '__lead__', 'm-old', '', 'read', '', '', 0,
			datetime('now'), datetime('now'))`,
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("seed old data: %v", err)
		}
	}

	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}

	for table, want := range map[string]int{
		"conversations": 2, // 旧会话 + 默认会话
		"messages":      1,
		"tool_logs":     1,
	} {
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != want {
			t.Fatalf("%s rows = %d, want %d", table, count, want)
		}
	}

	var onDelete string
	if err := db.QueryRow(
		`SELECT on_delete FROM pragma_foreign_key_list('conversations')
		 WHERE "table"='teams'`,
	).Scan(&onDelete); err != nil {
		t.Fatal(err)
	}
	if onDelete != "RESTRICT" {
		t.Fatalf("conversations.team_id on_delete = %q, want RESTRICT", onDelete)
	}

	if _, err := db.Exec(`DELETE FROM teams WHERE id='t-old'`); err == nil {
		t.Fatal("deleting a team with conversations should be rejected")
	}

	rows, err := db.Query(`PRAGMA foreign_key_check`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if rows.Next() {
		t.Fatal("foreign key check reported violations")
	}
}
