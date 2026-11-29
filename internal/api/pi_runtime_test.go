package api

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/lxqddd/ATeam/internal/app"
	"github.com/lxqddd/ATeam/internal/secret"
	"github.com/lxqddd/ATeam/internal/store"
)

func TestPiRuntimeBuildSpec(t *testing.T) {
	t.Setenv("ATEAM_PI_BIN", "/tmp/fake-pi")
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}

	agents := store.NewAgentRepo(db)
	providers := store.NewProviderRepo(db)
	teams := store.NewTeamRepo(db)
	conversations := store.NewConversationRepo(db)
	state := store.NewSessionStateRepo(db)
	settings := store.NewSettingsRepo(db)
	secrets := secret.NewAuthFile(filepath.Join(t.TempDir(), "auth.json"))

	provider, err := providers.CreateProvider(store.Provider{
		Kind: "custom", ProviderKey: "fake", Name: "Fake",
		BaseURL: "http://127.0.0.1:8099/v1", APIType: "openai-completions",
		EnvVar: "ATEAM_PROVIDER_FAKE_KEY", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := secrets.SetKey(provider.ID, provider.ProviderKey, "sk-test"); err != nil {
		t.Fatal(err)
	}
	model, err := providers.UpsertModel(store.Model{
		ProviderID: provider.ID, ModelKey: "fake-model", DisplayName: "Fake Model",
		ContextWindow: 128000, MaxTokens: 4096, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	agentRow, err := agents.Create(store.Agent{
		Name: "架构师", Role: "架构", SystemPrompt: "You are the architect.",
		ModelID: model.ID, ThinkingLevel: "high", ToolsLevel: "readonly", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	team, err := teams.Create(store.Team{Name: "Team", MemberIDs: []string{agentRow.ID}})
	if err != nil {
		t.Fatal(err)
	}
	workspace := t.TempDir()
	conversation, err := conversations.Create(team.ID, "", workspace)
	if err != nil {
		t.Fatal(err)
	}

	dirs := app.Dirs{
		Root:     t.TempDir(),
		Pi:       filepath.Join(t.TempDir(), "pi"),
		Sessions: filepath.Join(t.TempDir(), "sessions"),
	}
	runtime := NewPiRuntime(dirs, agents, providers, conversations, state, settings, secrets)

	spec, err := runtime.buildSpec(conversation.ID, agentRow.ID)
	if err != nil {
		t.Fatal(err)
	}
	if spec.Dir != workspace {
		t.Fatalf("unexpected cwd: %s", spec.Dir)
	}
	args := strings.Join(spec.Args, " ")
	for _, expected := range []string{
		"--agent-dir", dirs.Pi,
		"--provider fake", "--model fake-model",
		"--system-prompt You are the architect.",
		"--thinking high",
		"--tools read,grep,find,ls",
		"--session-dir", dirs.Sessions,
		"--name 架构师",
	} {
		if !strings.Contains(args, expected) {
			t.Fatalf("args missing %q: %s", expected, args)
		}
	}
	if spec.Env["ATEAM_PROVIDER_FAKE_KEY"] != "sk-test" {
		t.Fatalf("unexpected env: %#v", spec.Env)
	}

	if err := state.SetSessionPath(conversation.ID, agentRow.ID, "/tmp/agent-session.jsonl"); err != nil {
		t.Fatal(err)
	}
	spec, err = runtime.buildSpec(conversation.ID, agentRow.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(spec.Args, " "), "--session /tmp/agent-session.jsonl") {
		t.Fatalf("session was not resumed: %v", spec.Args)
	}

	if err := settings.Set("leadModelId", model.ID); err != nil {
		t.Fatal(err)
	}
	leadSpec, err := runtime.buildSpec(conversation.ID, "__lead__")
	if err != nil {
		t.Fatal(err)
	}
	leadArgs := strings.Join(leadSpec.Args, " ")
	if !strings.Contains(leadArgs, "--no-tools") {
		t.Fatalf("lead should not have tools: %s", leadArgs)
	}
	if !strings.Contains(leadArgs, "主 Agent") {
		t.Fatalf("lead prompt missing: %s", leadArgs)
	}
}

func TestResolvePiBinaryPrefersEnv(t *testing.T) {
	t.Setenv("ATEAM_PI_BIN", "/opt/custom/pi")
	bin, err := ResolvePiBinary()
	if err != nil {
		t.Fatal(err)
	}
	if bin != "/opt/custom/pi" {
		t.Fatalf("bin = %q", bin)
	}
}

func TestSystemPromptFor(t *testing.T) {
	lead := systemPromptFor(store.Agent{IsSystem: true})
	if !strings.Contains(lead, "主 Agent") || !strings.Contains(lead, "DSML") ||
		!strings.Contains(lead, "没有工具") {
		t.Fatalf("unexpected lead prompt: %s", lead)
	}
	custom := systemPromptFor(store.Agent{
		Name: "A", Role: "B", SystemPrompt: "custom", ToolsLevel: "none",
	})
	if !strings.HasPrefix(custom, "custom") || !strings.Contains(custom, "没有工具") {
		t.Fatalf("unexpected custom prompt: %s", custom)
	}
	readonly := systemPromptFor(store.Agent{
		Name: "A", Role: "B", ToolsLevel: "readonly",
	})
	if !strings.Contains(readonly, "只读工具") {
		t.Fatalf("unexpected readonly prompt: %s", readonly)
	}
}
