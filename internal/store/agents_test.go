package store

import "testing"

func TestAgentRepoLifecycle(t *testing.T) {
	db := openTestDB(t)
	repo := NewAgentRepo(db)

	agent, err := repo.Create(Agent{
		Name: "架构师", Role: "架构", Description: "负责架构设计",
		SystemPrompt: "You are an architect.", ThinkingLevel: "medium",
		ToolsLevel: "readonly", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if agent.ID == "" || agent.IsSystem {
		t.Fatalf("unexpected agent: %#v", agent)
	}

	agents, err := repo.ListUserAgents()
	if err != nil || len(agents) != 1 {
		t.Fatalf("unexpected agents: %#v %v", agents, err)
	}

	agent.Name = "架构师 2"
	agent.ToolsLevel = "full"
	agent.Enabled = false
	if err := repo.Update(agent); err != nil {
		t.Fatal(err)
	}
	updated, err := repo.Get(agent.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "架构师 2" || updated.ToolsLevel != "full" || updated.Enabled {
		t.Fatalf("unexpected updated agent: %#v", updated)
	}

	if err := repo.SetEnabled(agent.ID, true); err != nil {
		t.Fatal(err)
	}
	updated, err = repo.Get(agent.ID)
	if err != nil || !updated.Enabled {
		t.Fatalf("unexpected enabled agent: %#v %v", updated, err)
	}

	if err := repo.Delete(agent.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Get(agent.ID); err == nil {
		t.Fatal("expected deleted agent to be missing")
	}
}

func TestListUserAgentsHidesSystemLead(t *testing.T) {
	db := openTestDB(t)
	repo := NewAgentRepo(db)

	agents, err := repo.ListUserAgents()
	if err != nil {
		t.Fatal(err)
	}
	if len(agents) != 0 {
		t.Fatalf("expected no user agents, got %#v", agents)
	}
	lead, err := repo.Get("__lead__")
	if err != nil {
		t.Fatal(err)
	}
	if !lead.IsSystem {
		t.Fatal("expected seeded lead to be a system agent")
	}
}
