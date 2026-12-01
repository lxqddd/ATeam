package piruntime

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/lxqddd/ATeam/internal/pihost"
	providercfg "github.com/lxqddd/ATeam/internal/providers"
	"github.com/lxqddd/ATeam/internal/store"
)

const leadSystemPrompt = "你是 ATeam 的主 Agent。你负责在团队会话中决定由哪位成员回答；没有合适成员时自己回答。不要冒充其他成员，也不要输出路由信息。你没有工具，不能执行命令、读取文件或访问网络。禁止输出任何工具调用、XML/DSML 标记（例如 <｜DSML｜> 或 <|DSML|>）或伪代码；直接用自然语言回答。如果用户要求查看或修改项目，但没有可用工具，请说明需要创建具备相应工具的团队成员，不要尝试调用工具。"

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
