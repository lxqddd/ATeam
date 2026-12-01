package piruntime

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/app"
	"github.com/lxqddd/ATeam/internal/secret"
	"github.com/lxqddd/ATeam/internal/store"
)

type piRuntimeEnv struct {
	runtime        *PiRuntime
	conversationID string
	agentID        string
	modelID        string
	providerID     string
	agents         *store.AgentRepo
	settings       *store.SettingsRepo
	providers      *store.ProviderRepo
	secrets        *secret.AuthFile
}

func newPiRuntimeTestEnv(t *testing.T) *piRuntimeEnv {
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
	conversation, err := conversations.Create(team.ID, "", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	dirs := app.Dirs{
		Root:     t.TempDir(),
		Pi:       filepath.Join(t.TempDir(), "pi"),
		Sessions: filepath.Join(t.TempDir(), "sessions"),
	}
	runtime := NewPiRuntime(
		dirs, agents, providers, conversations, state, settings, secrets, testLogger(),
	)
	t.Cleanup(runtime.Close)
	return &piRuntimeEnv{
		runtime: runtime, conversationID: conversation.ID, agentID: agentRow.ID,
		modelID: model.ID, providerID: provider.ID, agents: agents,
		settings: settings, providers: providers, secrets: secrets,
	}
}

func fakeStartCount(t *testing.T, bin string) int {
	t.Helper()
	data, err := os.ReadFile(bin + ".start.log")
	if err != nil {
		t.Fatal(err)
	}
	return strings.Count(string(data), "start")
}

func TestPiRuntimeRestartsAfterCrash(t *testing.T) {
	bin := buildFakePi(t)
	t.Setenv("ATEAM_PI_BIN", bin)
	if err := os.WriteFile(bin+".crash-once", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	env := newPiRuntimeTestEnv(t)

	runner, release, err := env.runtime.Runner(
		context.Background(), env.conversationID, env.agentID,
	)
	if err != nil {
		t.Fatal(err)
	}
	crashErr := runner.Run(context.Background(), "boom", func(agent.StreamEvent) {})
	release()
	if crashErr == nil {
		t.Fatal("expected crash error")
	}

	retry, releaseAgain, err := env.runtime.Runner(
		context.Background(), env.conversationID, env.agentID,
	)
	if err != nil {
		t.Fatal(err)
	}
	var reply strings.Builder
	runErr := retry.Run(context.Background(), "hello", func(event agent.StreamEvent) {
		if event.Kind == agent.KindTextDelta {
			reply.WriteString(event.Delta)
		}
	})
	releaseAgain()
	if runErr != nil {
		t.Fatal(runErr)
	}
	if !strings.Contains(reply.String(), "Fake reply to: hello") {
		t.Fatalf("unexpected retry reply: %q", reply.String())
	}

	if starts := fakeStartCount(t, bin); starts != 2 {
		t.Fatalf("process starts = %d, want 2", starts)
	}
}

func TestPiRuntimeOnlyInjectsCurrentProviderKey(t *testing.T) {
	t.Setenv("ATEAM_PI_BIN", "/tmp/fake-pi")
	env := newPiRuntimeTestEnv(t)
	other, err := env.providers.CreateProvider(store.Provider{
		Kind: "custom", ProviderKey: "other", Name: "Other",
		BaseURL: "http://127.0.0.1:8099/v1", APIType: "openai-completions",
		EnvVar: "OTHER_PROVIDER_KEY", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := env.secrets.SetKey(other.ID, other.ProviderKey, "other-key"); err != nil {
		t.Fatal(err)
	}

	spec, _, err := env.runtime.buildSpec(env.conversationID, env.agentID)
	if err != nil {
		t.Fatal(err)
	}
	if spec.Env["ATEAM_PROVIDER_FAKE_KEY"] != "sk-test" {
		t.Fatalf("current provider key missing: %#v", spec.Env)
	}
	if _, ok := spec.Env["OTHER_PROVIDER_KEY"]; ok {
		t.Fatalf("other provider key leaked into pi env: %#v", spec.Env)
	}
}

func TestPiRuntimeRouteInjectsOnlyLeadProviderKey(t *testing.T) {
	bin := buildFakePi(t)
	t.Setenv("ATEAM_PI_BIN", bin)
	env := newPiRuntimeTestEnv(t)
	other, err := env.providers.CreateProvider(store.Provider{
		Kind: "custom", ProviderKey: "other", Name: "Other",
		BaseURL: "http://127.0.0.1:8099/v1", APIType: "openai-completions",
		EnvVar: "OTHER_PROVIDER_KEY", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := env.secrets.SetKey(other.ID, other.ProviderKey, "other-key"); err != nil {
		t.Fatal(err)
	}
	if err := env.settings.Set("leadModelId", env.modelID); err != nil {
		t.Fatal(err)
	}

	if _, err := env.runtime.Route(context.Background(), env.conversationID, "hello"); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(bin + ".env.log")
	if err != nil {
		t.Fatal(err)
	}
	childEnv := string(data)
	if !strings.Contains(childEnv, "ATEAM_PROVIDER_FAKE_KEY=sk-test") {
		t.Fatalf("lead provider key missing")
	}
	if strings.Contains(childEnv, "OTHER_PROVIDER_KEY=") {
		t.Fatalf("other provider key leaked into pi env")
	}
}

func TestPiRuntimeAbortKeepsProcessForNextMessage(t *testing.T) {
	bin := buildFakePi(t)
	t.Setenv("ATEAM_PI_BIN", bin)
	env := newPiRuntimeTestEnv(t)

	ctx, cancel := context.WithCancel(context.Background())
	_, release, err := env.runtime.Runner(ctx, env.conversationID, env.agentID)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	release()

	data, err := os.ReadFile(bin + ".abort.log")
	if err != nil || !strings.Contains(string(data), "abort") {
		t.Fatal("stop did not send an abort to pi")
	}

	runner, releaseAgain, err := env.runtime.Runner(
		context.Background(), env.conversationID, env.agentID,
	)
	if err != nil {
		t.Fatal(err)
	}
	var reply strings.Builder
	runErr := runner.Run(context.Background(), "hello", func(event agent.StreamEvent) {
		if event.Kind == agent.KindTextDelta {
			reply.WriteString(event.Delta)
		}
	})
	releaseAgain()
	if runErr != nil {
		t.Fatal(runErr)
	}
	if !strings.Contains(reply.String(), "Fake reply to: hello") {
		t.Fatalf("unexpected reply after abort: %q", reply.String())
	}
	if starts := fakeStartCount(t, bin); starts != 1 {
		t.Fatalf("process starts = %d, want 1 (abort must not kill pi)", starts)
	}
}

func TestPiRuntimeReusesRouteProcess(t *testing.T) {
	bin := buildFakePi(t)
	t.Setenv("ATEAM_PI_BIN", bin)
	env := newPiRuntimeTestEnv(t)
	if err := env.settings.Set("leadModelId", env.modelID); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 2; i++ {
		reply, err := env.runtime.Route(
			context.Background(), env.conversationID, "who should answer?",
		)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(reply, "Fake reply") {
			t.Fatalf("unexpected route reply: %q", reply)
		}
	}

	if starts := fakeStartCount(t, bin); starts != 1 {
		t.Fatalf("route process starts = %d, want 1", starts)
	}
}

func TestPiRuntimeReusesProcessAcrossMessages(t *testing.T) {
	bin := buildFakePi(t)
	t.Setenv("ATEAM_PI_BIN", bin)
	env := newPiRuntimeTestEnv(t)

	for i := 0; i < 2; i++ {
		runner, release, err := env.runtime.Runner(
			context.Background(), env.conversationID, env.agentID,
		)
		if err != nil {
			t.Fatal(err)
		}
		var reply strings.Builder
		runErr := runner.Run(context.Background(), "hello", func(event agent.StreamEvent) {
			if event.Kind == agent.KindTextDelta {
				reply.WriteString(event.Delta)
			}
		})
		release()
		if runErr != nil {
			t.Fatal(runErr)
		}
		if !strings.Contains(reply.String(), "Fake reply to: hello") {
			t.Fatalf("unexpected reply: %q", reply.String())
		}
	}

	if starts := fakeStartCount(t, bin); starts != 1 {
		t.Fatalf("process starts = %d, want 1", starts)
	}
}

func TestPiRuntimeRestartsWhenAgentConfigChanges(t *testing.T) {
	bin := buildFakePi(t)
	t.Setenv("ATEAM_PI_BIN", bin)
	env := newPiRuntimeTestEnv(t)

	run := func(prompt string) {
		t.Helper()
		runner, release, err := env.runtime.Runner(
			context.Background(), env.conversationID, env.agentID,
		)
		if err != nil {
			t.Fatal(err)
		}
		defer release()
		if err := runner.Run(
			context.Background(), prompt, func(agent.StreamEvent) {},
		); err != nil {
			t.Fatal(err)
		}
	}

	run("hello")

	agentRow, err := env.agents.Get(env.agentID)
	if err != nil {
		t.Fatal(err)
	}
	agentRow.SystemPrompt = "You are the reviewer."
	if err := env.agents.Update(agentRow); err != nil {
		t.Fatal(err)
	}

	run("hello again")
	if starts := fakeStartCount(t, bin); starts != 2 {
		t.Fatalf(
			"process starts = %d, want 2 after agent config change", starts,
		)
	}
}

func TestPiRuntimeRestartsWhenProviderKeyChanges(t *testing.T) {
	bin := buildFakePi(t)
	t.Setenv("ATEAM_PI_BIN", bin)
	env := newPiRuntimeTestEnv(t)

	run := func(prompt string) {
		t.Helper()
		runner, release, err := env.runtime.Runner(
			context.Background(), env.conversationID, env.agentID,
		)
		if err != nil {
			t.Fatal(err)
		}
		defer release()
		if err := runner.Run(
			context.Background(), prompt, func(agent.StreamEvent) {},
		); err != nil {
			t.Fatal(err)
		}
	}

	run("hello")
	if err := env.secrets.SetKey(env.providerID, "fake", "sk-rotated"); err != nil {
		t.Fatal(err)
	}

	run("hello again")
	if starts := fakeStartCount(t, bin); starts != 2 {
		t.Fatalf(
			"process starts = %d, want 2 after provider key change", starts,
		)
	}
}

func TestPiRuntimeRouteRestartsWhenLeadModelChanges(t *testing.T) {
	bin := buildFakePi(t)
	t.Setenv("ATEAM_PI_BIN", bin)
	env := newPiRuntimeTestEnv(t)
	if err := env.settings.Set("leadModelId", env.modelID); err != nil {
		t.Fatal(err)
	}
	if _, err := env.runtime.Route(
		context.Background(), env.conversationID, "hello",
	); err != nil {
		t.Fatal(err)
	}

	other, err := env.providers.UpsertModel(store.Model{
		ProviderID: env.providerID, ModelKey: "fake-model-2",
		DisplayName: "Fake Model 2", ContextWindow: 128000, MaxTokens: 4096,
		Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := env.settings.Set("leadModelId", other.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := env.runtime.Route(
		context.Background(), env.conversationID, "hello again",
	); err != nil {
		t.Fatal(err)
	}

	if starts := fakeStartCount(t, bin); starts != 2 {
		t.Fatalf("route process starts = %d, want 2 after lead model change", starts)
	}
}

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
	runtime := NewPiRuntime(dirs, agents, providers, conversations, state, settings, secrets, testLogger())

	spec, _, err := runtime.buildSpec(conversation.ID, agentRow.ID)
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
	for key, want := range map[string]string{
		"PI_OFFLINE": "1", "PI_TELEMETRY": "0", "PI_SKIP_VERSION_CHECK": "1",
	} {
		if spec.Env[key] != want {
			t.Fatalf("%s = %q, want %q", key, spec.Env[key], want)
		}
	}

	if err := state.SetSessionPath(conversation.ID, agentRow.ID, "/tmp/agent-session.jsonl"); err != nil {
		t.Fatal(err)
	}
	spec, _, err = runtime.buildSpec(conversation.ID, agentRow.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(spec.Args, " "), "--session /tmp/agent-session.jsonl") {
		t.Fatalf("session was not resumed: %v", spec.Args)
	}

	if err := settings.Set("leadModelId", model.ID); err != nil {
		t.Fatal(err)
	}
	leadSpec, _, err := runtime.buildSpec(conversation.ID, "__lead__")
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
