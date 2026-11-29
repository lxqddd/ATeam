package store

import (
	"path/filepath"
	"testing"
)

func TestToolLogRepo(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}

	messages := NewMessageRepo(db)
	message, err := messages.Create("__default__", "agent", "__lead__", "", "done")
	if err != nil {
		t.Fatal(err)
	}
	repo := NewToolLogRepo(db)
	if err := repo.CreateMany([]ToolLog{
		{
			ConversationID: "__default__", AgentID: "__lead__",
			MessageID: message.ID, ToolCallID: "c1", ToolName: "read",
			Arguments: `{"path":"a.go"}`, Result: "body",
		},
		{
			ConversationID: "__default__", AgentID: "__lead__",
			MessageID: message.ID, ToolCallID: "c2", ToolName: "bash",
			Arguments: `{"command":"ls"}`, Result: "failed", IsError: true,
		},
	}); err != nil {
		t.Fatal(err)
	}

	logs, err := repo.List("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 2 {
		t.Fatalf("got %d logs, want 2", len(logs))
	}
	if logs[0].ToolName != "read" || logs[0].Result != "body" || logs[0].IsError {
		t.Fatalf("unexpected first log: %#v", logs[0])
	}
	if !logs[1].IsError {
		t.Fatalf("unexpected second log: %#v", logs[1])
	}
}
