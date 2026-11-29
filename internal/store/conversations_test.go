package store

import (
	"strings"
	"testing"
)

func TestConversationRepoLifecycle(t *testing.T) {
	db := openTestDB(t)
	teams := NewTeamRepo(db)
	conversations := NewConversationRepo(db)
	messages := NewMessageRepo(db)

	team, err := teams.Create(Team{Name: "Team"})
	if err != nil {
		t.Fatal(err)
	}
	conversation, err := conversations.Create(team.ID, "", "/tmp/workspace")
	if err != nil {
		t.Fatal(err)
	}
	if conversation.Title != "" || conversation.WorkspacePath != "/tmp/workspace" {
		t.Fatalf("unexpected conversation: %#v", conversation)
	}

	list, err := conversations.List(false)
	if err != nil || len(list) != 1 {
		t.Fatalf("unexpected conversations: %#v %v", list, err)
	}

	changed, err := conversations.SetTitleIfEmpty(
		conversation.ID,
		"这是一个超过三十个字符的会话标题，用来验证标题会被截断到三十个字符以内。",
	)
	if err != nil || !changed {
		t.Fatalf("title was not set: %v %v", changed, err)
	}
	fetched, err := conversations.Get(conversation.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len([]rune(fetched.Title)) != 30 {
		t.Fatalf("title was not truncated: %q", fetched.Title)
	}

	if has, err := conversations.HasMessages(conversation.ID); err != nil || has {
		t.Fatalf("unexpected messages state: %v %v", has, err)
	}
	if _, err := messages.Create(conversation.ID, "user", "", "hello", "done"); err != nil {
		t.Fatal(err)
	}
	if _, err := messages.Create(conversation.ID, "agent", "__lead__", "hi", "done"); err != nil {
		t.Fatal(err)
	}
	if has, err := conversations.HasMessages(conversation.ID); err != nil || !has {
		t.Fatalf("expected messages: %v %v", has, err)
	}

	unread, err := conversations.UnreadCount(conversation.ID)
	if err != nil || unread != 1 {
		t.Fatalf("unexpected unread count: %d %v", unread, err)
	}
	if err := conversations.MarkRead(conversation.ID, 0); err != nil {
		t.Fatal(err)
	}
	unread, err = conversations.UnreadCount(conversation.ID)
	if err != nil || unread != 0 {
		t.Fatalf("unread count was not cleared: %d %v", unread, err)
	}

	if err := conversations.SetArchived(conversation.ID, true); err != nil {
		t.Fatal(err)
	}
	list, err = conversations.List(false)
	if err != nil || len(list) != 0 {
		t.Fatalf("archived conversation should be hidden: %#v %v", list, err)
	}
	list, err = conversations.List(true)
	if err != nil || len(list) != 1 {
		t.Fatalf("archived conversation should be listed: %#v %v", list, err)
	}

	if err := conversations.Delete(conversation.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := conversations.Get(conversation.ID); err == nil {
		t.Fatal("expected deleted conversation to be missing")
	}
}

func TestConversationTitleKeepsManualTitle(t *testing.T) {
	db := openTestDB(t)
	teams := NewTeamRepo(db)
	conversations := NewConversationRepo(db)

	team, err := teams.Create(Team{Name: "Team"})
	if err != nil {
		t.Fatal(err)
	}
	conversation, err := conversations.Create(team.ID, "手动标题", "")
	if err != nil {
		t.Fatal(err)
	}
	changed, err := conversations.SetTitleIfEmpty(conversation.ID, "first message")
	if err != nil || changed {
		t.Fatalf("manual title was overwritten: %v %v", changed, err)
	}
	if !strings.Contains(conversation.Title, "手动") {
		t.Fatalf("unexpected title: %s", conversation.Title)
	}
}
