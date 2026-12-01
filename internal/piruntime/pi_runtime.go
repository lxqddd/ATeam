package piruntime

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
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
