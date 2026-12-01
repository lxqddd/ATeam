package chat

import (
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
