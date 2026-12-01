package piruntime

import (
	"context"
	"path/filepath"

	"github.com/lxqddd/ATeam/internal/pihost"
)

// Spec builds the pi RPC process spec used for a session or a one-off call.
func Spec(
	piDir, providerKey, modelKey, systemPrompt string,
	env map[string]string,
) (pihost.Spec, error) {
	bin, err := ResolvePiBinary()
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

// Start launches a one-off pi process.
func Start(
	ctx context.Context,
	piDir, providerKey, modelKey, systemPrompt string,
	env map[string]string,
) (*pihost.Client, error) {
	spec, err := Spec(piDir, providerKey, modelKey, systemPrompt, env)
	if err != nil {
		return nil, err
	}
	return pihost.Start(ctx, spec)
}
