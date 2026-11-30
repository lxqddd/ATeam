package api

import (
	"context"
	"encoding/json"

	"github.com/lxqddd/ATeam/internal/pihost"
)

type piAgentClient struct {
	client *pihost.Client
}

func (c piAgentClient) Prompt(ctx context.Context, text string) error {
	return c.client.Prompt(ctx, text)
}

func (c piAgentClient) Events() <-chan json.RawMessage {
	return c.client.Events()
}

func (c piAgentClient) ExitError() error {
	return c.client.ExitError()
}

func (c piAgentClient) Call(ctx context.Context, command string) (json.RawMessage, error) {
	return c.client.Call(ctx, pihost.Command{Type: command})
}

func (c piAgentClient) Close() error {
	return c.client.Close()
}
