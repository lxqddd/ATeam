package api

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/pihost"
)

func TestChatWithFakePiProcess(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "fakepi")
	build := exec.Command("go", "build", "-o", bin, "github.com/lxqddd/ATeam/cmd/fakepi")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build fakepi: %v\n%s", err, out)
	}

	svc := newTestChatService(t, func(ctx context.Context, _, _ string) (*agent.Runner, func(), error) {
		client, err := pihost.Start(ctx, pihost.Spec{Bin: bin})
		if err != nil {
			return nil, nil, err
		}
		return agent.NewRunner(piAgentClient{client}), func() { _ = client.Close() }, nil
	})

	var mu sync.Mutex
	var content strings.Builder
	done := make(chan struct{})
	svc.emitFn = func(name string, data any) {
		switch value := data.(type) {
		case Delta:
			mu.Lock()
			content.WriteString(value.Delta)
			mu.Unlock()
		case Message:
			if value.Role == "agent" && value.Status == "done" {
				close(done)
			}
		}
	}

	if _, err := svc.SendMessage("__default__", "integration", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("timeout waiting for fake pi completion")
	}

	mu.Lock()
	defer mu.Unlock()
	if !strings.Contains(content.String(), "Fake reply to: integration") {
		t.Fatalf("unexpected content: %q", content.String())
	}

	messages, err := svc.GetMessages("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 || messages[1].Status != "done" {
		t.Fatalf("unexpected persisted messages: %#v", messages)
	}
}
