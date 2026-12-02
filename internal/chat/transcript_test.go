package chat

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lxqddd/ATeam/internal/store"
)

func TestBuildTranscriptIncremental(t *testing.T) {
	messages := []store.Message{
		{Seq: 1, Role: "user", Content: "hi"},
		{Seq: 2, Role: "agent", AgentID: "a", Content: "own reply"},
		{
			Seq: 3, Role: "agent", AgentID: "b", Content: "other reply",
			ContentJSON: `[{"type":"text","text":"other reply"},{"type":"toolCall","name":"read","arguments":{"path":"a.go"}}]`,
		},
		{Seq: 4, Role: "system", Content: "system note"},
		{Seq: 5, Role: "agent", AgentID: "b", Content: "deleted", Status: "deleted"},
		{Seq: 6, Role: "user", Content: "next"},
	}
	names := map[string]string{"a": "Alice", "b": "Bob"}

	transcript := BuildTranscript(messages, names, "a", 1, "Alice", "架构师")
	if transcript.MaxSeq != 6 {
		t.Fatalf("max seq = %d, want 6", transcript.MaxSeq)
	}
	for _, want := range []string{
		"[Bob] other reply", "[工具调用] read", `"path":"a.go"`,
		"[用户] next", "Alice（架构师）",
	} {
		if !strings.Contains(transcript.Text, want) {
			t.Fatalf("transcript missing %q:\n%s", want, transcript.Text)
		}
	}
	for _, unwanted := range []string{"own reply", "system note", "deleted"} {
		if strings.Contains(transcript.Text, unwanted) {
			t.Fatalf("transcript contains %q:\n%s", unwanted, transcript.Text)
		}
	}
}

func TestBuildTranscriptSkipsMessagesAtOrBeforeCursor(t *testing.T) {
	messages := []store.Message{
		{Seq: 1, Role: "user", Content: "old"},
		{Seq: 2, Role: "agent", AgentID: "b", Content: "old reply"},
	}
	transcript := BuildTranscript(
		messages, map[string]string{"b": "Bob"}, "a", 2, "Alice", "架构师",
	)
	if transcript.Text != "" {
		t.Fatalf("expected empty transcript, got %q", transcript.Text)
	}
	if transcript.MaxSeq != 2 {
		t.Fatalf("max seq = %d, want 2", transcript.MaxSeq)
	}
}

func TestBuildTranscriptDoesNotAdvancePastStreamingReply(t *testing.T) {
	messages := []store.Message{
		{Seq: 1, Role: "user", Content: "hi"},
		{Seq: 2, Role: "agent", AgentID: "b", Status: "streaming", Content: ""},
	}
	names := map[string]string{"a": "Alice", "b": "Bob"}

	first := BuildTranscript(messages, names, "a", 0, "Alice", "架构师")
	if first.MaxSeq != 1 {
		t.Fatalf("max seq = %d, want 1", first.MaxSeq)
	}

	messages[1].Content = "late answer"
	messages[1].Status = "done"
	second := BuildTranscript(messages, names, "a", first.MaxSeq, "Alice", "架构师")
	if !strings.Contains(second.Text, "late answer") {
		t.Fatalf("streaming reply was lost:\n%s", second.Text)
	}
}

// referenceTranscriptPrompt mirrors the original implementation: list every
// message, cut at maxVisibleSeq in memory, then build the transcript. The real
// transcriptPrompt must keep producing identical output.
func referenceTranscriptPrompt(
	t *testing.T,
	repo *store.MessageRepo,
	members []store.Agent,
	agentID string,
	cursor, maxVisibleSeq int64,
	fallback string,
) (string, int64) {
	t.Helper()
	rows, err := repo.List("__default__")
	if err != nil {
		t.Fatal(err)
	}
	visible := make([]store.Message, 0, len(rows))
	for _, row := range rows {
		if maxVisibleSeq > 0 && row.Seq > maxVisibleSeq {
			break
		}
		visible = append(visible, row)
	}
	names := make(map[string]string, len(members)+1)
	targetName, targetRole := "主 Agent", "主 Agent"
	for _, member := range members {
		names[member.ID] = member.Name
		if member.ID == agentID {
			targetName = member.Name
			if member.Role != "" {
				targetRole = member.Role
			}
		}
	}
	if names[leadAgentID] == "" {
		names[leadAgentID] = "主 Agent"
	}
	transcript := BuildTranscript(
		visible, names, agentID, cursor, targetName, targetRole,
	)
	if strings.TrimSpace(transcript.Text) == "" {
		return fallback, transcript.MaxSeq
	}
	return transcript.Text, transcript.MaxSeq
}

func TestTranscriptPromptMatchesReference(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	repo := store.NewMessageRepo(db)
	agents := store.NewAgentRepo(db)
	for _, agent := range []store.Agent{
		{ID: "a", Name: "Alice", Role: "架构师", Enabled: true},
		{ID: "b", Name: "Bob", Enabled: true},
	} {
		if _, err := agents.Create(agent); err != nil {
			t.Fatal(err)
		}
	}

	seed := []struct {
		role, agentID, content, status string
	}{
		{"user", "", "hello", "done"},
		{"agent", "a", "own reply", "done"},
		{"agent", "b", "bob reply", "done"},
		{"system", "", "system note", "done"},
		{"agent", "b", "deleted reply", "done"},
		{"user", "", "next question", "done"},
	}
	var deletedID string
	for _, entry := range seed {
		created, err := repo.Create(
			"__default__", entry.role, entry.agentID, entry.content, entry.status,
		)
		if err != nil {
			t.Fatal(err)
		}
		if entry.content == "deleted reply" {
			deletedID = created.ID
		}
	}
	if err := repo.SoftDelete(deletedID); err != nil {
		t.Fatal(err)
	}

	members := []store.Agent{
		{ID: leadAgentID, Name: "主 Agent"},
		{ID: "a", Name: "Alice", Role: "架构师"},
		{ID: "b", Name: "Bob"},
	}
	for _, cursor := range []int64{0, 1, 2, 3, 5, 6, 7} {
		for _, maxVisibleSeq := range []int64{0, 1, 2, 4, 6, 100} {
			svc := &ChatService{
				messages: repo,
				members: func(string) ([]store.Agent, error) {
					return members, nil
				},
				cursor: func(string, string) (int64, error) {
					return cursor, nil
				},
			}
			gotText, gotSeq := svc.transcriptPrompt(
				"__default__", "a", "fallback", maxVisibleSeq,
			)
			wantText, wantSeq := referenceTranscriptPrompt(
				t, repo, members, "a", cursor, maxVisibleSeq, "fallback",
			)
			if gotText != wantText || gotSeq != wantSeq {
				t.Fatalf(
					"cursor=%d maxVisibleSeq=%d:\n got (%q, %d)\nwant (%q, %d)",
					cursor, maxVisibleSeq, gotText, gotSeq, wantText, wantSeq,
				)
			}
		}
	}
}

func TestTranscriptPromptTreatsCursorErrorAsZero(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	repo := store.NewMessageRepo(db)
	if _, err := repo.Create("__default__", "user", "", "hello", "done"); err != nil {
		t.Fatal(err)
	}
	members := []store.Agent{{ID: leadAgentID, Name: "主 Agent"}}
	svc := &ChatService{
		messages: repo,
		members: func(string) ([]store.Agent, error) {
			return members, nil
		},
		cursor: func(string, string) (int64, error) {
			return 0, errors.New("cursor unavailable")
		},
	}
	gotText, gotSeq := svc.transcriptPrompt("__default__", "a", "fallback", 0)
	wantText, wantSeq := referenceTranscriptPrompt(
		t, repo, members, "a", 0, 0, "fallback",
	)
	if gotText != wantText || gotSeq != wantSeq {
		t.Fatalf("got (%q, %d), want (%q, %d)", gotText, gotSeq, wantText, wantSeq)
	}
}
