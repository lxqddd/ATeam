package store

import (
	"errors"
	"testing"
)

func TestTeamRepoLifecycle(t *testing.T) {
	db := openTestDB(t)
	agents := NewAgentRepo(db)
	teams := NewTeamRepo(db)

	first, err := agents.Create(Agent{Name: "A", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	second, err := agents.Create(Agent{Name: "B", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}

	team, err := teams.Create(Team{Name: "Team", MemberIDs: []string{first.ID, second.ID}})
	if err != nil {
		t.Fatal(err)
	}
	if len(team.MemberIDs) != 2 || team.MemberIDs[0] != first.ID {
		t.Fatalf("unexpected members: %#v", team.MemberIDs)
	}

	team.Name = "Team 2"
	team.MemberIDs = []string{second.ID}
	if err := teams.Update(team); err != nil {
		t.Fatal(err)
	}
	updated, err := teams.Get(team.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Team 2" || len(updated.MemberIDs) != 1 ||
		updated.MemberIDs[0] != second.ID {
		t.Fatalf("unexpected updated team: %#v", updated)
	}

	list, err := teams.List()
	if err != nil || len(list) != 1 {
		t.Fatalf("unexpected teams: %#v %v", list, err)
	}

	if err := teams.Delete(team.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := teams.Get(team.ID); err == nil {
		t.Fatal("expected deleted team to be missing")
	}
}

func TestTeamDeleteRequiresConversationConfirmation(t *testing.T) {
	db := openTestDB(t)
	agents := NewAgentRepo(db)
	teams := NewTeamRepo(db)
	conversations := NewConversationRepo(db)
	messages := NewMessageRepo(db)

	agent, err := agents.Create(Agent{Name: "A", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	team, err := teams.Create(Team{Name: "Team", MemberIDs: []string{agent.ID}})
	if err != nil {
		t.Fatal(err)
	}
	conversation, err := conversations.Create(team.ID, "设计讨论", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := messages.Create(conversation.ID, "user", "", "hello", "done"); err != nil {
		t.Fatal(err)
	}

	if err := teams.Delete(team.ID, false); !errors.Is(err, ErrTeamHasConversations) {
		t.Fatalf("unconfirmed delete error = %v, want ErrTeamHasConversations", err)
	}
	if _, err := teams.Get(team.ID); err != nil {
		t.Fatal("team was deleted without confirmation")
	}
	if _, err := conversations.Get(conversation.ID); err != nil {
		t.Fatal("conversation was deleted without confirmation")
	}

	if err := teams.Delete(team.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := teams.Get(team.ID); err == nil {
		t.Fatal("expected deleted team to be missing")
	}
	if _, err := conversations.Get(conversation.ID); err == nil {
		t.Fatal("expected conversations to be deleted with the team")
	}
	var count int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM messages WHERE conversation_id=?`, conversation.ID,
	).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("messages left behind: %d", count)
	}
}
