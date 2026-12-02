package api

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/lxqddd/ATeam/internal/store"
)

func newTestConversationService(
	t *testing.T,
) (*ConversationService, *store.ConversationRepo, *store.AgentRepo, *store.MessageRepo, *sql.DB) {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	conversations := store.NewConversationRepo(db)
	agents := store.NewAgentRepo(db)
	messages := store.NewMessageRepo(db)
	service := NewConversationService(conversations, store.NewTeamRepo(db))
	return service, conversations, agents, messages, db
}

func TestConversationServiceLifecycle(t *testing.T) {
	svc, _, agents, messages, db := newTestConversationService(t)
	agent, err := agents.Create(store.Agent{Name: "A", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	team, err := NewTeamService(
		store.NewTeamRepo(db), agents, store.NewConversationRepo(db),
	).CreateTeam(TeamInput{
		Name: "Team", MemberIDs: []string{agent.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	conversation, err := svc.CreateConversation(team.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if conversation.Title != "" || conversation.Unread != 0 {
		t.Fatalf("unexpected conversation: %#v", conversation)
	}

	if err := svc.RenameConversation(conversation.ID, "  手动标题  "); err != nil {
		t.Fatal(err)
	}
	fetched, err := svc.GetConversation(conversation.ID)
	if err != nil || fetched.Title != "手动标题" {
		t.Fatalf("unexpected renamed conversation: %#v %v", fetched, err)
	}

	workspace := t.TempDir()
	if err := svc.UpdateConversationWorkspace(conversation.ID, workspace); err != nil {
		t.Fatal(err)
	}

	if _, err := messages.Create(conversation.ID, "user", "", "hello", "done"); err != nil {
		t.Fatal(err)
	}
	if _, err := messages.Create(conversation.ID, "agent", "__lead__", "hi", "done"); err != nil {
		t.Fatal(err)
	}
	fetched, err = svc.GetConversation(conversation.ID)
	if err != nil || fetched.Unread != 1 {
		t.Fatalf("unexpected unread conversation: %#v %v", fetched, err)
	}
	if err := svc.UpdateConversationWorkspace(conversation.ID, ""); err == nil {
		t.Fatal("expected workspace lock error")
	}
	if err := svc.MarkConversationRead(conversation.ID, 0); err != nil {
		t.Fatal(err)
	}
	fetched, err = svc.GetConversation(conversation.ID)
	if err != nil || fetched.Unread != 0 {
		t.Fatalf("unread was not cleared: %#v %v", fetched, err)
	}

	if err := svc.SetConversationArchived(conversation.ID, true); err != nil {
		t.Fatal(err)
	}
	list, err := svc.ListConversations(false)
	if err != nil || len(list) != 0 {
		t.Fatalf("archived conversation should be hidden: %#v %v", list, err)
	}
	list, err = svc.ListConversations(true)
	if err != nil || len(list) != 1 {
		t.Fatalf("archived conversation should be listed: %#v %v", list, err)
	}

	if err := svc.DeleteConversation(conversation.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetConversation(conversation.ID); err == nil {
		t.Fatal("expected deleted conversation to be missing")
	}
}

func TestConversationServiceValidation(t *testing.T) {
	svc, _, agents, _, db := newTestConversationService(t)
	agent, err := agents.Create(store.Agent{Name: "A", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	team, err := NewTeamService(
		store.NewTeamRepo(db), agents, store.NewConversationRepo(db),
	).CreateTeam(TeamInput{
		Name: "Team", MemberIDs: []string{agent.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := svc.CreateConversation(team.ID, "/does/not/exist"); err == nil {
		t.Fatal("expected invalid workspace error")
	}
	if _, err := svc.CreateConversation("__local__", ""); err == nil {
		t.Fatal("expected system team error")
	}
	if _, err := svc.CreateConversation("missing", ""); err == nil {
		t.Fatal("expected missing team error")
	}
	if err := svc.MarkConversationRead("__default__", 0); err == nil {
		t.Fatal("expected system conversation error")
	}
}

func TestMarkConversationReadEmitsUnread(t *testing.T) {
	svc, _, agents, messages, db := newTestConversationService(t)
	agent, err := agents.Create(store.Agent{Name: "A", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	team, err := NewTeamService(
		store.NewTeamRepo(db), agents, store.NewConversationRepo(db),
	).CreateTeam(TeamInput{Name: "Team", MemberIDs: []string{agent.ID}})
	if err != nil {
		t.Fatal(err)
	}
	conversation, err := svc.CreateConversation(team.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := messages.Create(conversation.ID, "agent", "__lead__", "hi", "done"); err != nil {
		t.Fatal(err)
	}

	var emitted []conversationUnreadEvent
	svc.emitFn = func(name string, data any) {
		if name != "conversation:unread" {
			return
		}
		if event, ok := data.(conversationUnreadEvent); ok {
			emitted = append(emitted, event)
		}
	}
	if err := svc.MarkConversationRead(conversation.ID, 0); err != nil {
		t.Fatal(err)
	}
	if len(emitted) != 1 {
		t.Fatalf("emitted %d unread events, want 1", len(emitted))
	}
	if emitted[0].ConversationID != conversation.ID || emitted[0].Count != 0 {
		t.Fatalf("unexpected unread event: %#v", emitted[0])
	}
}
