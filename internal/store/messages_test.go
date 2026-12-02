package store

import (
	"fmt"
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

func TestListRange(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}

	repo := NewMessageRepo(db)
	var deletedID string
	for i := 1; i <= 5; i++ {
		message, err := repo.Create(
			"__default__", "user", "", fmt.Sprintf("m%d", i), "done",
		)
		if err != nil {
			t.Fatal(err)
		}
		if i == 4 {
			deletedID = message.ID
		}
	}
	if err := repo.SoftDelete(deletedID); err != nil {
		t.Fatal(err)
	}

	seqs := func(messages []Message) []int64 {
		got := make([]int64, len(messages))
		for i, message := range messages {
			got[i] = message.Seq
		}
		return got
	}
	for _, tc := range []struct {
		name     string
		from, to int64
		want     []int64
	}{
		{"all when unbounded", 0, 0, []int64{1, 2, 3, 5}},
		{"exclusive from and inclusive to", 2, 4, []int64{3}},
		{"bounded above", 0, 2, []int64{1, 2}},
		{"bounded below", 4, 0, []int64{5}},
		{"past the end", 5, 0, []int64{}},
		{"empty range", 3, 3, []int64{}},
	} {
		messages, err := repo.ListRange("__default__", tc.from, tc.to)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		got := seqs(messages)
		if len(got) != len(tc.want) {
			t.Fatalf("%s: seqs = %v, want %v", tc.name, got, tc.want)
		}
		for i := range tc.want {
			if got[i] != tc.want[i] {
				t.Fatalf("%s: seqs = %v, want %v", tc.name, got, tc.want)
			}
		}
	}

	if messages, err := repo.ListRange("other", 0, 0); err != nil {
		t.Fatal(err)
	} else if len(messages) != 0 {
		t.Fatalf("other conversation returned %#v", messages)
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
