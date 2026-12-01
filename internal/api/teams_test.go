package api

import (
	"path/filepath"
	"testing"

	"github.com/lxqddd/ATeam/internal/store"
)

func newTestTeamService(
	t *testing.T,
) (*TeamService, *store.AgentRepo, *store.ConversationRepo, *store.MessageRepo) {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	agents := store.NewAgentRepo(db)
	conversations := store.NewConversationRepo(db)
	return NewTeamService(
		store.NewTeamRepo(db), agents, conversations,
	), agents, conversations, store.NewMessageRepo(db)
}

func TestTeamServiceLifecycle(t *testing.T) {
	svc, agents, _, _ := newTestTeamService(t)
	first, err := agents.Create(store.Agent{Name: "A", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	second, err := agents.Create(store.Agent{Name: "B", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}

	team, err := svc.CreateTeam(TeamInput{
		Name: "Team", MemberIDs: []string{first.ID, second.ID, first.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(team.MemberIDs) != 2 {
		t.Fatalf("members were not deduplicated: %#v", team.MemberIDs)
	}

	updated, err := svc.UpdateTeam(team.ID, TeamInput{
		Name: "Team 2", MemberIDs: []string{second.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Team 2" || len(updated.MemberIDs) != 1 {
		t.Fatalf("unexpected updated team: %#v", updated)
	}

	teams, err := svc.ListTeams()
	if err != nil || len(teams) != 1 {
		t.Fatalf("unexpected teams: %#v %v", teams, err)
	}

	if err := svc.DeleteTeam(team.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetTeam(team.ID); err == nil {
		t.Fatal("expected deleted team to be missing")
	}
}

func TestTeamServiceDeleteRequiresConversationConfirmation(t *testing.T) {
	svc, agents, conversations, messages := newTestTeamService(t)
	agent, err := agents.Create(store.Agent{Name: "A", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	team, err := svc.CreateTeam(TeamInput{
		Name: "Team", MemberIDs: []string{agent.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	first, err := conversations.Create(team.ID, "设计讨论", "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := conversations.Create(team.ID, "上线计划", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := messages.Create(first.ID, "user", "", "hello", "done"); err != nil {
		t.Fatal(err)
	}

	impact, err := svc.GetTeamDeletionImpact(team.ID)
	if err != nil {
		t.Fatal(err)
	}
	if impact.ConversationCount != 2 || len(impact.Conversations) != 2 {
		t.Fatalf("unexpected impact: %#v", impact)
	}
	titles := map[string]bool{}
	for _, conversation := range impact.Conversations {
		titles[conversation.Title] = true
	}
	if !titles["设计讨论"] || !titles["上线计划"] {
		t.Fatalf("impact is missing conversation titles: %#v", impact.Conversations)
	}

	if err := svc.DeleteTeam(team.ID, false); err == nil {
		t.Fatal("expected delete without confirmation to fail")
	}
	if _, err := svc.GetTeam(team.ID); err != nil {
		t.Fatal("team was deleted without confirmation")
	}
	if _, err := conversations.Get(first.ID); err != nil {
		t.Fatal("conversation was deleted without confirmation")
	}

	if err := svc.DeleteTeam(team.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetTeam(team.ID); err == nil {
		t.Fatal("expected deleted team to be missing")
	}
	if _, err := conversations.Get(first.ID); err == nil {
		t.Fatal("expected conversation to be deleted with the team")
	}
	if _, err := conversations.Get(second.ID); err == nil {
		t.Fatal("expected conversation to be deleted with the team")
	}
	if rows, err := messages.List(first.ID); err != nil || len(rows) != 0 {
		t.Fatalf("messages left behind: %#v %v", rows, err)
	}
}

func TestTeamServiceDeletesTeamWithoutConversations(t *testing.T) {
	svc, agents, _, _ := newTestTeamService(t)
	agent, err := agents.Create(store.Agent{Name: "A", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	team, err := svc.CreateTeam(TeamInput{
		Name: "Empty", MemberIDs: []string{agent.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	impact, err := svc.GetTeamDeletionImpact(team.ID)
	if err != nil {
		t.Fatal(err)
	}
	if impact.ConversationCount != 0 {
		t.Fatalf("unexpected impact: %#v", impact)
	}
	if err := svc.DeleteTeam(team.ID, false); err != nil {
		t.Fatal(err)
	}
}

func TestTeamServiceValidation(t *testing.T) {
	svc, agents, _, _ := newTestTeamService(t)
	enabled, err := agents.Create(store.Agent{Name: "enabled", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	disabled, err := agents.Create(store.Agent{Name: "disabled", Enabled: false})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := svc.CreateTeam(TeamInput{Name: "empty"}); err == nil {
		t.Fatal("expected empty team error")
	}
	if _, err := svc.CreateTeam(TeamInput{
		Name: "system", MemberIDs: []string{"__lead__"},
	}); err == nil {
		t.Fatal("expected system agent error")
	}
	if _, err := svc.CreateTeam(TeamInput{
		Name: "disabled", MemberIDs: []string{disabled.ID},
	}); err == nil {
		t.Fatal("expected disabled agent error")
	}
	if _, err := svc.CreateTeam(TeamInput{
		Name: "missing", MemberIDs: []string{"missing"},
	}); err == nil {
		t.Fatal("expected missing agent error")
	}

	nine := make([]string, 0, 9)
	for i := 0; i < 9; i++ {
		agent, err := agents.Create(store.Agent{Name: "agent", Enabled: true})
		if err != nil {
			t.Fatal(err)
		}
		nine = append(nine, agent.ID)
	}
	if _, err := svc.CreateTeam(TeamInput{
		Name: "too-many", MemberIDs: nine,
	}); err == nil {
		t.Fatal("expected max member error")
	}

	if _, err := svc.CreateTeam(TeamInput{
		Name: "ok", MemberIDs: []string{enabled.ID},
	}); err != nil {
		t.Fatal(err)
	}
}
