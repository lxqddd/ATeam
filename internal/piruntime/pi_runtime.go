package piruntime

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/app"
	"github.com/lxqddd/ATeam/internal/pihost"
	providercfg "github.com/lxqddd/ATeam/internal/providers"
	"github.com/lxqddd/ATeam/internal/secret"
	"github.com/lxqddd/ATeam/internal/store"
)

const (
	piPoolLimit   = 6
	piIdleTTL     = 5 * time.Minute
	routeAgentKey = "__route__"
)

var (
	// abortTimeout bounds how long a stopping reply waits for pi to answer the
	// abort command.
	abortTimeout = 3 * time.Second
	// settleTimeout bounds how long pi may take to settle after an abort before
	// its process is terminated.
	settleTimeout = 3 * time.Second
)

const leadSystemPrompt = "你是 ATeam 的主 Agent。你负责在团队会话中决定由哪位成员回答；没有合适成员时自己回答。不要冒充其他成员，也不要输出路由信息。你没有工具，不能执行命令、读取文件或访问网络。禁止输出任何工具调用、XML/DSML 标记（例如 <｜DSML｜> 或 <|DSML|>）或伪代码；直接用自然语言回答。如果用户要求查看或修改项目，但没有可用工具，请说明需要创建具备相应工具的团队成员，不要尝试调用工具。"

type PiRuntime struct {
	dirs          app.Dirs
	agents        *store.AgentRepo
	providers     *store.ProviderRepo
	conversations *store.ConversationRepo
	state         *store.SessionStateRepo
	settings      *store.SettingsRepo
	secrets       secret.ProviderKeys
	pool          *piPool
}

func NewPiRuntime(
	dirs app.Dirs,
	agents *store.AgentRepo,
	providers *store.ProviderRepo,
	conversations *store.ConversationRepo,
	state *store.SessionStateRepo,
	settings *store.SettingsRepo,
	secrets secret.ProviderKeys,
	logger *slog.Logger,
) *PiRuntime {
	return &PiRuntime{
		dirs: dirs, agents: agents, providers: providers,
		conversations: conversations, state: state, settings: settings,
		secrets: secrets,
		pool:    newPiPool(piPoolLimit, piIdleTTL, logger),
	}
}

func (r *PiRuntime) Close() {
	r.pool.Close()
}

func (r *PiRuntime) Runner(
	ctx context.Context,
	conversationID, agentID string,
) (*agent.Runner, func(), error) {
	spec, signature, err := r.buildSpec(conversationID, agentID)
	if err != nil {
		return nil, nil, err
	}
	client, release, err := r.pool.Acquire(
		ctx,
		piPoolKey{ConversationID: conversationID, AgentID: agentID},
		signature,
		func(context.Context) (*pihost.Client, error) {
			client, err := pihost.Start(context.Background(), spec)
			if err != nil {
				return nil, err
			}
			if err := r.captureState(client, conversationID, agentID); err != nil {
				_ = client.Close()
				return nil, err
			}
			return client, nil
		},
	)
	if err != nil {
		return nil, nil, err
	}

	cleanup := func() { releasePooled(ctx, client, release) }
	return agent.NewRunner(AgentClient{Client: client}), cleanup, nil
}

func releasePooled(ctx context.Context, client *pihost.Client, release func()) {
	if ctx.Err() != nil {
		abortCtx, cancel := context.WithTimeout(context.Background(), abortTimeout)
		_ = client.Abort(abortCtx)
		cancel()

		settleCtx, settleCancel := context.WithTimeout(context.Background(), settleTimeout)
		if err := client.WaitSettled(settleCtx); err != nil {
			_ = client.Close()
		}
		settleCancel()
	}
	release()
}

func (r *PiRuntime) captureState(
	client *pihost.Client,
	conversationID, agentID string,
) error {
	stateCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	data, err := client.Call(stateCtx, pihost.Command{Type: "get_state"})
	if err != nil {
		return fmt.Errorf("read pi session state: %w", err)
	}
	var state struct {
		SessionFile string `json:"sessionFile"`
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return fmt.Errorf("decode pi state: %w", err)
	}
	if state.SessionFile != "" {
		if err := r.state.SetSessionPath(conversationID, agentID, state.SessionFile); err != nil {
			return err
		}
	}
	_ = r.state.Touch(conversationID, agentID)
	return nil
}

func (r *PiRuntime) Route(ctx context.Context, conversationID, prompt string) (string, error) {
	modelID, ok, err := r.settings.Get("leadModelId")
	if err != nil {
		return "", err
	}
	if !ok || strings.TrimSpace(modelID) == "" {
		return "", fmt.Errorf("lead model is not configured")
	}
	model, err := r.providers.GetModel(modelID)
	if err != nil {
		return "", fmt.Errorf("lead model not found: %s", modelID)
	}
	if !model.Enabled {
		return "", fmt.Errorf("lead model is disabled: %s", model.ModelKey)
	}
	provider, err := r.providers.GetProvider(model.ProviderID)
	if err != nil {
		return "", fmt.Errorf("lead provider not found: %s", model.ModelKey)
	}
	if !provider.Enabled {
		return "", fmt.Errorf("lead provider is disabled: %s", provider.Name)
	}
	env, err := providercfg.EnvFor([]store.Provider{provider}, r.secrets)
	if err != nil {
		return "", err
	}
	spec, err := Spec(
		r.dirs.Pi, provider.ProviderKey, model.ModelKey, leadSystemPrompt, env,
	)
	if err != nil {
		return "", err
	}
	signature := launchSignature(spec, env,
		provider.ProviderKey, provider.BaseURL, provider.APIType,
		provider.CompatJSON, provider.EnvVar, model.ModelKey, leadSystemPrompt,
	)

	client, release, err := r.pool.Acquire(
		ctx,
		piPoolKey{ConversationID: conversationID, AgentID: routeAgentKey},
		signature,
		func(context.Context) (*pihost.Client, error) {
			return pihost.Start(context.Background(), spec)
		},
	)
	if err != nil {
		return "", err
	}
	defer releasePooled(ctx, client, release)

	var reply strings.Builder
	err = agent.NewRunner(AgentClient{Client: client}).Run(ctx, prompt, func(event agent.StreamEvent) {
		if event.Kind == agent.KindTextDelta {
			reply.WriteString(event.Delta)
		}
	})
	if err != nil {
		return "", err
	}
	return reply.String(), nil
}

func (r *PiRuntime) ResetSession(conversationID, agentID string) error {
	path, err := r.state.Get(conversationID, agentID)
	if err != nil {
		return err
	}
	if path != "" && strings.HasSuffix(path, ".jsonl") {
		_ = os.Remove(path)
	}
	if err := r.state.Reset(conversationID, agentID); err != nil {
		return err
	}
	r.pool.Evict(piPoolKey{ConversationID: conversationID, AgentID: agentID})
	return nil
}

func (r *PiRuntime) buildSpec(
	conversationID, agentID string,
) (pihost.Spec, string, error) {
	agentRow, err := r.agents.Get(agentID)
	if err != nil {
		return pihost.Spec{}, "", fmt.Errorf("agent not found: %s", agentID)
	}
	modelID := agentRow.ModelID
	if modelID == "" && agentRow.IsSystem {
		if value, ok, err := r.settings.Get("leadModelId"); err == nil && ok {
			modelID = value
		}
	}
	if modelID == "" {
		return pihost.Spec{}, "", fmt.Errorf("agent has no model configured")
	}
	model, err := r.providers.GetModel(modelID)
	if err != nil {
		return pihost.Spec{}, "", fmt.Errorf("model not found: %s", modelID)
	}
	if !model.Enabled {
		return pihost.Spec{}, "", fmt.Errorf("model is disabled: %s", model.ModelKey)
	}
	provider, err := r.providers.GetProvider(model.ProviderID)
	if err != nil {
		return pihost.Spec{}, "", fmt.Errorf("provider not found for model: %s", model.ModelKey)
	}
	if !provider.Enabled {
		return pihost.Spec{}, "", fmt.Errorf("provider is disabled: %s", provider.Name)
	}

	conversation, err := r.conversations.Get(conversationID)
	if err != nil {
		return pihost.Spec{}, "", fmt.Errorf("conversation not found: %s", conversationID)
	}
	sessionPath, err := r.state.Get(conversationID, agentID)
	if err != nil {
		return pihost.Spec{}, "", err
	}

	args := []string{
		"--mode", "rpc",
		"--agent-dir", r.dirs.Pi,
		"--provider", provider.ProviderKey,
		"--model", model.ModelKey,
		"--system-prompt", systemPromptFor(agentRow),
		"--no-context-files",
		"--no-extensions",
		"--no-skills",
		"--no-prompt-templates",
		"--no-themes",
		"--no-mcp",
	}
	if agentRow.ThinkingLevel != "" {
		args = append(args, "--thinking", agentRow.ThinkingLevel)
	}
	switch {
	case agentRow.IsSystem || agentRow.ToolsLevel == "none":
		args = append(args, "--no-tools")
	case agentRow.ToolsLevel == "readonly":
		args = append(args, "--tools", "read,grep,find,ls")
	}
	if sessionPath != "" {
		args = append(args, "--session", sessionPath)
	} else {
		args = append(
			args,
			"--session-dir", r.dirs.Sessions,
			"--name", agentRow.Name,
		)
	}

	env, err := providercfg.EnvFor([]store.Provider{provider}, r.secrets)
	if err != nil {
		return pihost.Spec{}, "", err
	}
	env["PI_OFFLINE"] = "1"
	env["PI_TELEMETRY"] = "0"
	env["PI_SKIP_VERSION_CHECK"] = "1"

	dir := r.dirs.Root
	if conversation.WorkspacePath != "" {
		if info, err := os.Stat(conversation.WorkspacePath); err == nil && info.IsDir() {
			dir = conversation.WorkspacePath
		}
	}

	bin, err := ResolvePiBinary()
	if err != nil {
		return pihost.Spec{}, "", err
	}

	spec := pihost.Spec{
		Bin:  bin,
		Args: args,
		Dir:  dir,
		Env:  env,
	}
	signature := launchSignature(spec, env,
		provider.ProviderKey, provider.BaseURL, provider.APIType,
		provider.CompatJSON, provider.EnvVar, model.ModelKey,
		agentRow.ThinkingLevel, agentRow.ToolsLevel,
		systemPromptFor(agentRow),
	)
	return spec, signature, nil
}

// launchSignature identifies the configuration a pooled pi process was started
// with, so a process is only reused while that configuration is unchanged.
// Without it, edits to an agent's prompt, model or tools, a provider endpoint
// or a rotated API key would keep running on the old process until it exits or
// the idle TTL reclaims it.
func launchSignature(spec pihost.Spec, env map[string]string, parts ...string) string {
	hash := sha256.New()
	write := func(values ...string) {
		for _, value := range values {
			_, _ = hash.Write([]byte(value))
			_, _ = hash.Write([]byte{0})
		}
	}
	write(spec.Bin, spec.Dir)
	keys := make([]string, 0, len(env))
	for key := range env {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		write(key + "=" + env[key])
	}
	write(parts...)
	return hex.EncodeToString(hash.Sum(nil))
}

func systemPromptFor(agentRow store.Agent) string {
	if agentRow.IsSystem {
		return leadSystemPrompt
	}
	prompt := agentRow.SystemPrompt
	if strings.TrimSpace(prompt) == "" {
		role := agentRow.Role
		if role == "" {
			role = "团队成员"
		}
		prompt = fmt.Sprintf(
			"你是团队中的%s（%s）。%s", agentRow.Name, role, agentRow.Description,
		)
	}
	return strings.TrimSpace(prompt) + "\n\n" + toolPolicyFor(agentRow)
}

func toolPolicyFor(agentRow store.Agent) string {
	switch {
	case agentRow.IsSystem || agentRow.ToolsLevel == "none":
		return "你没有工具，不能执行命令、读取文件或访问网络。禁止输出任何工具调用、XML/DSML 标记或伪代码；直接用自然语言回答。如果任务需要查看或修改项目，请说明需要具备相应工具的成员，不要尝试调用工具。"
	case agentRow.ToolsLevel == "readonly":
		return "你只能使用只读工具（read、grep、find、ls）。不要尝试执行命令或修改文件，也不要输出原始工具调用标记或 DSML/XML。"
	default:
		return "工具调用由运行时处理；不要输出原始工具调用标记、XML 或 DSML。"
	}
}

func ResolvePiBinary() (string, error) {
	if value := strings.TrimSpace(os.Getenv("ATEAM_PI_BIN")); value != "" {
		return value, nil
	}
	if bin, err := exec.LookPath("pi"); err == nil {
		return bin, nil
	}
	executable, err := os.Executable()
	if err == nil {
		executable, _ = filepath.EvalSymlinks(executable)
		base := filepath.Dir(executable)
		for _, candidate := range []string{
			filepath.Join(base, "pi-runtime", "pi", "pi"),
			filepath.Join(base, "..", "Resources", "pi-runtime", "pi", "pi"),
		} {
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				return candidate, nil
			}
		}
	}
	return "", fmt.Errorf(
		"pi runtime not found; reinstall ATeam or set ATEAM_PI_BIN",
	)
}

func PiVersion() (string, error) {
	bin, err := ResolvePiBinary()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, bin, "--version").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}
