package api

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lxqddd/ATeam/internal/store"
)

func newTestAgentService(t *testing.T) (*AgentService, *store.AgentRepo, *store.ProviderRepo, *sql.DB) {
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
	providers := store.NewProviderRepo(db)
	return NewAgentService(agents, providers), agents, providers, db
}

func createAgentTestModel(t *testing.T, repo *store.ProviderRepo) (store.Provider, store.Model) {
	t.Helper()
	provider, err := repo.CreateProvider(store.Provider{
		Kind: "preset", PresetKey: "deepseek", ProviderKey: "deepseek",
		Name: "DeepSeek", BaseURL: "https://api.deepseek.com",
		APIType: "openai-completions", EnvVar: "DEEPSEEK_API_KEY", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	model, err := repo.UpsertModel(store.Model{
		ProviderID: provider.ID, ModelKey: "deepseek-chat",
		DisplayName: "DeepSeek Chat", ContextWindow: 128000,
		MaxTokens: 8192, InputModalities: `["text"]`, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return provider, model
}

func TestAgentServiceLifecycle(t *testing.T) {
	svc, _, providers, _ := newTestAgentService(t)
	_, model := createAgentTestModel(t, providers)

	agent, err := svc.CreateAgent(AgentInput{
		Name: "架构师", Role: "架构", Description: "负责架构设计",
		SystemPrompt: "You are an architect.", ModelID: model.ID,
		ThinkingLevel: "medium", ToolsLevel: "readonly", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if agent.ModelID != model.ID || agent.ThinkingLevel != "medium" {
		t.Fatalf("unexpected agent: %#v", agent)
	}

	agents, err := svc.ListAgents()
	if err != nil || len(agents) != 1 {
		t.Fatalf("unexpected agents: %#v %v", agents, err)
	}

	updated, err := svc.UpdateAgent(agent.ID, AgentInput{
		Name: "架构师", Role: "首席架构", Description: "负责架构与评审",
		SystemPrompt: "You are a chief architect.", ModelID: model.ID,
		ThinkingLevel: "high", ToolsLevel: "full", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Role != "首席架构" || updated.ThinkingLevel != "high" ||
		updated.ToolsLevel != "full" {
		t.Fatalf("unexpected updated agent: %#v", updated)
	}

	duplicate, err := svc.DuplicateAgent(agent.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(duplicate.Name, "副本") || duplicate.ID == agent.ID {
		t.Fatalf("unexpected duplicate: %#v", duplicate)
	}
	agents, err = svc.ListAgents()
	if err != nil || len(agents) != 2 {
		t.Fatalf("unexpected agents after duplicate: %#v %v", agents, err)
	}

	if err := svc.SetAgentEnabled(agent.ID, false); err != nil {
		t.Fatal(err)
	}
	fetched, err := svc.GetAgent(agent.ID)
	if err != nil || fetched.Enabled {
		t.Fatalf("agent was not disabled: %#v %v", fetched, err)
	}

	if err := svc.DeleteAgent(agent.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetAgent(agent.ID); err == nil {
		t.Fatal("expected deleted agent to be missing")
	}
}

func TestAgentServiceValidatesModelAndSystemAgent(t *testing.T) {
	svc, _, providers, db := newTestAgentService(t)
	provider, model := createAgentTestModel(t, providers)

	if _, err := svc.CreateAgent(AgentInput{
		Name: "bad", ModelID: "missing", Enabled: true,
	}); err == nil {
		t.Fatal("expected missing model error")
	}

	provider.Enabled = false
	if err := providers.UpdateProvider(provider); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateAgent(AgentInput{
		Name: "disabled-provider", ModelID: model.ID, Enabled: true,
	}); err == nil {
		t.Fatal("expected disabled provider error")
	}
	provider.Enabled = true
	if err := providers.UpdateProvider(provider); err != nil {
		t.Fatal(err)
	}
	if err := providers.SetModelEnabled(model.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateAgent(AgentInput{
		Name: "disabled-model", ModelID: model.ID, Enabled: true,
	}); err == nil {
		t.Fatal("expected disabled model error")
	}

	if _, err := svc.UpdateAgent("__lead__", AgentInput{Name: "lead"}); err == nil {
		t.Fatal("expected system agent update error")
	}
	if err := svc.DeleteAgent("__lead__"); err == nil {
		t.Fatal("expected system agent delete error")
	}

	agent, err := svc.CreateAgent(AgentInput{Name: "member", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(
		`INSERT INTO teams (id, name, created_at, updated_at)
		 VALUES ('t1', 'Team', datetime('now'), datetime('now'))`,
	); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(
		`INSERT INTO team_members (team_id, agent_id, sort_order) VALUES ('t1', ?, 0)`,
		agent.ID,
	); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteAgent(agent.ID); err == nil ||
		!strings.Contains(err.Error(), "team") {
		t.Fatalf("expected team membership error, got %v", err)
	}
	if _, err := db.Exec(`DELETE FROM team_members WHERE agent_id=?`, agent.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteAgent(agent.ID); err != nil {
		t.Fatal(err)
	}
}
