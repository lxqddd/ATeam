package api

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/pihost"
	"github.com/lxqddd/ATeam/internal/piruntime"
	"github.com/lxqddd/ATeam/internal/store"
)

func runProviderTest(
	ctx context.Context,
	provider store.Provider,
	model store.Model,
	env map[string]string,
	piDir string,
) (ProviderTestResult, error) {
	client, err := piruntime.Start(
		ctx, piDir, provider.ProviderKey, model.ModelKey,
		"You are a connectivity test. Reply with OK.", env,
	)
	if err != nil {
		return ProviderTestResult{Model: model.ModelKey}, err
	}
	defer client.Close()

	runner := agent.NewRunner(piruntime.AgentClient{Client: client})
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
	client, err := piruntime.Start(ctx, piDir, "", "", "", env)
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
