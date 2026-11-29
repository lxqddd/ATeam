package pihost

import (
	"bufio"
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func startFake(t *testing.T) *Client {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "fakepi")
	cmd := exec.Command("go", "build", "-o", bin, "github.com/lxqddd/ATeam/cmd/fakepi")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fakepi: %v\n%s", err, out)
	}
	client, err := Start(context.Background(), Spec{Bin: bin})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	return client
}

func TestPromptStreamsEvents(t *testing.T) {
	client := startFake(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Prompt(ctx, "hello"); err != nil {
		t.Fatal(err)
	}

	var deltas []string
	deadline := time.After(5 * time.Second)
	for {
		select {
		case raw, ok := <-client.Events():
			if !ok {
				t.Fatal("event stream closed before agent_settled")
			}
			var event struct {
				Type                  string `json:"type"`
				AssistantMessageEvent *struct {
					Type  string `json:"type"`
					Delta string `json:"delta"`
				} `json:"assistantMessageEvent"`
			}
			if err := json.Unmarshal(raw, &event); err != nil {
				t.Fatal(err)
			}
			if event.AssistantMessageEvent != nil && event.AssistantMessageEvent.Type == "text_delta" {
				deltas = append(deltas, event.AssistantMessageEvent.Delta)
			}
			if event.Type == "agent_settled" {
				if len(deltas) == 0 {
					t.Fatal("expected streaming deltas")
				}
				if !strings.Contains(strings.Join(deltas, ""), "Fake reply") {
					t.Fatalf("unexpected deltas: %q", strings.Join(deltas, ""))
				}
				return
			}
		case <-deadline:
			t.Fatal("timeout waiting for agent_settled")
		}
	}
}

func TestAbort(t *testing.T) {
	client := startFake(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Abort(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestCallReturnsData(t *testing.T) {
	client := startFake(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	data, err := client.Call(ctx, Command{Type: "get_state"})
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		IsStreaming bool `json:"isStreaming"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.IsStreaming {
		t.Fatal("unexpected streaming state")
	}
}

func TestReadLineHandlesCRLF(t *testing.T) {
	line, err := readLine(bufio.NewReader(strings.NewReader("{\"a\":1}\r\n")))
	if err != nil {
		t.Fatal(err)
	}
	if string(line) != `{"a":1}` {
		t.Fatalf("unexpected line: %q", line)
	}
}

func TestReadLineHandlesLargeLines(t *testing.T) {
	long := strings.Repeat("x", 100*1024)
	line, err := readLine(bufio.NewReaderSize(strings.NewReader(long+"\n"), 64*1024))
	if err != nil {
		t.Fatal(err)
	}
	if len(line) != len(long) {
		t.Fatalf("line length = %d, want %d", len(line), len(long))
	}
}
