package api

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/pihost"
	"github.com/lxqddd/ATeam/internal/store"
)

func piBinary() (string, error) {
	if bin := os.Getenv("ATEAM_PI_BIN"); bin != "" {
		return bin, nil
	}
	bin, err := exec.LookPath("pi")
	if err != nil {
		return "", fmt.Errorf("pi runtime not found; set ATEAM_PI_BIN")
	}
	return bin, nil
}

func startPi(
	ctx context.Context,
	piDir, providerKey, modelKey, systemPrompt string,
	env map[string]string,
) (*pihost.Client, error) {
	bin, err := piBinary()
	if err != nil {
		return nil, err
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
	return pihost.Start(ctx, pihost.Spec{
		Bin:  bin,
		Args: args,
		Dir:  filepath.Dir(piDir),
		Env:  childEnv,
	})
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
