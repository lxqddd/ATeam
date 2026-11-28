package store

import (
	"path/filepath"
	"testing"
)

func TestMessageLifecycle(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}

	repo := NewMessageRepo(db)
	user, err := repo.Create("__default__", "user", "", "hello", "done")
	if err != nil {
		t.Fatal(err)
	}
	agent, err := repo.Create("__default__", "agent", "__lead__", "", "streaming")
	if err != nil {
		t.Fatal(err)
	}
	if user.Seq != 1 || agent.Seq != 2 {
		t.Fatalf("unexpected seq: user=%d agent=%d", user.Seq, agent.Seq)
	}

	if err := repo.Update(agent.ID, "hi there", "done", ""); err != nil {
		t.Fatal(err)
	}
	list, err := repo.List("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[1].Content != "hi there" || list[1].Status != "done" {
		t.Fatalf("unexpected messages: %#v", list)
	}

	if err := repo.SoftDelete(agent.ID); err != nil {
		t.Fatal(err)
	}
	list, err = repo.List("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != user.ID {
		t.Fatalf("soft delete did not hide message: %#v", list)
	}
}

func TestMarkInterruptedStreaming(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}

	repo := NewMessageRepo(db)
	message, err := repo.Create("__default__", "agent", "__lead__", "", "streaming")
	if err != nil {
		t.Fatal(err)
	}
	count, err := repo.MarkInterruptedStreaming()
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("updated %d messages, want 1", count)
	}
	list, err := repo.List("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if list[0].Status != "error" || list[0].Error != "应用上次退出时中断" {
		t.Fatalf("unexpected message: %#v", list[0])
	}
	_ = message
}
