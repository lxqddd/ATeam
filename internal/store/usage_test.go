package store

import (
	"path/filepath"
	"testing"
)

func TestUsageRepoUpsertAndList(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}

	repo := NewUsageRepo(db)
	contextTokens := int64(500)
	percent := 50.0
	if err := repo.Upsert(AgentUsage{
		ConversationID: "__default__", AgentID: "__lead__",
		InputTokens: 100, OutputTokens: 20, TotalTokens: 120,
		Cost: 0.5, ContextTokens: &contextTokens, ContextWindow: 1000,
		ContextPercent: &percent,
	}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Upsert(AgentUsage{
		ConversationID: "__default__", AgentID: "__lead__",
		InputTokens: 200, OutputTokens: 40, TotalTokens: 240,
		Cost: 0.7, ContextWindow: 1000,
	}); err != nil {
		t.Fatal(err)
	}

	usages, err := repo.List("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if len(usages) != 1 {
		t.Fatalf("got %d usages, want 1", len(usages))
	}
	usage := usages[0]
	if usage.TotalTokens != 240 || usage.Cost != 0.7 {
		t.Fatalf("unexpected usage: %#v", usage)
	}
	if usage.ContextPercent != nil || usage.ContextTokens != nil {
		t.Fatalf("context should be cleared: %#v", usage)
	}
}
