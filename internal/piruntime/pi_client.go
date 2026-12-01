package piruntime

import (
	"context"
	"encoding/json"

	"github.com/lxqddd/ATeam/internal/pihost"
)

// AgentClient adapts a pi host client to the agent runtime's client contract.
type AgentClient struct {
	Client *pihost.Client
}

func (c AgentClient) Prompt(ctx context.Context, text string) error {
	return c.Client.Prompt(ctx, text)
}

func (c AgentClient) Events() <-chan json.RawMessage {
	return c.Client.Events()
}

func (c AgentClient) ExitError() error {
	return c.Client.ExitError()
}

func (c AgentClient) Call(ctx context.Context, command string) (json.RawMessage, error) {
	return c.Client.Call(ctx, pihost.Command{Type: command})
}

func (c AgentClient) Close() error {
	return c.Client.Close()
}
