package api

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"time"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/pihost"
	"github.com/lxqddd/ATeam/internal/store"
)

func piBinary() (string, error) {
	return ResolvePiBinary()
}

func piSpec(
	piDir, providerKey, modelKey, systemPrompt string,
	env map[string]string,
) (pihost.Spec, error) {
	bin, err := piBinary()
	if err != nil {
		return pihost.Spec{}, err
	}
	args := []string{
		"--mode", "rpc",
		"--agent-dir", piDir,
		"--no-session",
		"--no-tools",
		"--no-context-files",
		"--no-extensions",
		"--no-skills",
		"--no-prompt-templates",
		"--no-themes",
		"--no-mcp",
	}
	if providerKey != "" && modelKey != "" {
		args = append(args, "--provider", providerKey, "--model", modelKey)
	}
	if systemPrompt != "" {
		args = append(args, "--system-prompt", systemPrompt)
	}
	childEnv := map[string]string{
		"PI_OFFLINE":            "1",
		"PI_TELEMETRY":          "0",
		"PI_SKIP_VERSION_CHECK": "1",
	}
	for key, value := range env {
		childEnv[key] = value
	}
	return pihost.Spec{
		Bin:  bin,
		Args: args,
		Dir:  filepath.Dir(piDir),
		Env:  childEnv,
	}, nil
}

func startPi(
	ctx context.Context,
	piDir, providerKey, modelKey, systemPrompt string,
	env map[string]string,
) (*pihost.Client, error) {
	spec, err := piSpec(piDir, providerKey, modelKey, systemPrompt, env)
	if err != nil {
		return nil, err
	}
	return pihost.Start(ctx, spec)
}

func runProviderTest(
	ctx context.Context,
	provider store.Provider,
	model store.Model,
	env map[string]string,
	piDir string,
) (ProviderTestResult, error) {
	client, err := startPi(
		ctx, piDir, provider.ProviderKey, model.ModelKey,
		"You are a connectivity test. Reply with OK.", env,
	)
	if err != nil {
		return ProviderTestResult{Model: model.ModelKey}, err
	}
	defer client.Close()

	runner := agent.NewRunner(piAgentClient{client})
	start := time.Now()
	var reply strings.Builder
	err = runner.Run(ctx, "Reply with OK.", func(event agent.StreamEvent) {
		if event.Kind == agent.KindTextDelta {
			reply.WriteString(event.Delta)
		}
	})
	if err != nil {
		return ProviderTestResult{
			Model: model.ModelKey, Error: err.Error(),
		}, err
	}
	return ProviderTestResult{
		Success:   true,
		LatencyMS: time.Since(start).Milliseconds(),
		Model:     model.ModelKey,
		Reply:     reply.String(),
	}, nil
}

func runFetchModels(
	ctx context.Context,
	provider store.Provider,
	env map[string]string,
	piDir string,
) ([]ModelInfo, error) {
	client, err := startPi(ctx, piDir, "", "", "", env)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	data, err := client.Call(ctx, pihost.Command{Type: "get_available_models"})
	if err != nil {
		return nil, err
	}
	var payload struct {
		Models []ModelInfo `json:"models"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	filtered := make([]ModelInfo, 0, len(payload.Models))
	for _, model := range payload.Models {
		if provider.ProviderKey == "" || model.Provider == provider.ProviderKey {
			filtered = append(filtered, model)
		}
	}
	return filtered, nil
}
