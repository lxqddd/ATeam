package pihost

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func buildFake(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "fakepi")
	cmd := exec.Command("go", "build", "-o", bin, "github.com/lxqddd/ATeam/cmd/fakepi")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fakepi: %v\n%s", err, out)
	}
	return bin
}

func startFake(t *testing.T, args ...string) *Client {
	t.Helper()
	client, err := Start(context.Background(), Spec{Bin: buildFake(t), Args: args})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	return client
}

// waitFile waits for path to exist with content. Under CPU load the child may
// take longer than the close grace period to be scheduled and write its log,
// so tests that only start and close a client must wait for it to run first.
func waitFile(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if info, err := os.Stat(path); err == nil && info.Size() > 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("file %s was not written", path)
}

func TestStartDoesNotInheritParentEnv(t *testing.T) {
	t.Setenv("ATEAM_PARENT_ONLY", "parent-only-value")
	bin := buildFake(t)
	client, err := Start(context.Background(), Spec{
		Bin: bin,
		Env: map[string]string{"PI_OFFLINE": "1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	waitFile(t, bin+".env.log")
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(bin + ".env.log")
	if err != nil {
		t.Fatal(err)
	}
	childEnv := string(data)
	if strings.Contains(childEnv, "ATEAM_PARENT_ONLY=") {
		t.Fatal("parent-only variable leaked into pi environment")
	}
	if !strings.Contains(childEnv, "PI_OFFLINE=1") {
		t.Fatal("explicit environment variable missing")
	}
	for _, key := range []string{"PATH", "HOME"} {
		if os.Getenv(key) != "" && !strings.Contains(childEnv, key+"=") {
			t.Fatalf("%s missing from pi environment", key)
		}
	}
}

func TestExitErrorRedactsSecrets(t *testing.T) {
	const secret = "sk-test-secret-123456"
	client, err := Start(context.Background(), Spec{
		Bin:  buildFake(t),
		Args: []string{"crash-key"},
		Env:  map[string]string{"ANTHROPIC_API_KEY": secret},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })

	for range client.Events() {
	}

	exitErr := client.ExitError()
	if exitErr == nil {
		t.Fatal("expected exit error")
	}
	if strings.Contains(exitErr.Error(), secret) {
		t.Fatalf("secret leaked: %v", exitErr)
	}
	if !strings.Contains(exitErr.Error(), "auth failed") {
		t.Fatalf("missing stderr context: %v", exitErr)
	}
}

// TestExitErrorRedactsInheritedProxyCredentials covers values the child env
// forwards from the host rather than from Spec.Env: proxy URLs commonly carry
// credentials in their userinfo, and pi stderr reaches the frontend, so those
// credentials must be redacted too.
func TestExitErrorRedactsInheritedProxyCredentials(t *testing.T) {
	const password = "s3cret-proxy-pass"
	t.Setenv("HTTPS_PROXY", "http://proxyuser:"+password+"@proxy.example:8080")
	client, err := Start(context.Background(), Spec{
		Bin:  buildFake(t),
		Args: []string{"crash-env", "HTTPS_PROXY"},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })

	for range client.Events() {
	}

	exitErr := client.ExitError()
	if exitErr == nil {
		t.Fatal("expected exit error")
	}
	if strings.Contains(exitErr.Error(), password) {
		t.Fatalf("proxy password leaked: %v", exitErr)
	}
	if !strings.Contains(exitErr.Error(), "proxy.example:8080") {
		t.Fatalf("proxy context lost: %v", exitErr)
	}
}

func TestWaitSettledDrainsUntilAgentSettled(t *testing.T) {
	client := startFake(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Prompt(ctx, "hello"); err != nil {
		t.Fatal(err)
	}
	if err := client.Abort(ctx); err != nil {
		t.Fatal(err)
	}
	settleCtx, settleCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer settleCancel()
	if err := client.WaitSettled(settleCtx); err != nil {
		t.Fatal(err)
	}
}

func TestDoneClosesWhenProcessExits(t *testing.T) {
	client := startFake(t, "die")
	select {
	case <-client.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for Done")
	}
}

// TestCloseReturnsWhenEventConsumerStops stops reading a flood of events, then
// closes the client: the dispatcher must not keep Close waiting forever on a
// full event channel, and no goroutine may be left behind.
func TestCloseReturnsWhenEventConsumerStops(t *testing.T) {
	bin := buildFake(t)
	if err := os.WriteFile(bin+".flood", []byte("1"), 0o600); err != nil {
		t.Fatal(err)
	}
	previousGrace := closeGrace
	closeGrace = 100 * time.Millisecond
	t.Cleanup(func() { closeGrace = previousGrace })

	baseline := runtime.NumGoroutine()
	client, err := Start(context.Background(), Spec{Bin: bin})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Prompt(ctx, "flood"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		select {
		case _, ok := <-client.Events():
			if !ok {
				t.Fatal("event stream closed before the consumer stopped")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("timeout waiting for events")
		}
	}

	closed := make(chan struct{})
	go func() {
		_ = client.Close()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("Close blocked after the event consumer stopped")
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && runtime.NumGoroutine() > baseline {
		time.Sleep(10 * time.Millisecond)
	}
	if left := runtime.NumGoroutine(); left > baseline {
		t.Fatalf("goroutines = %d, want <= %d", left, baseline)
	}
}

func TestExitErrorIncludesStderrAndStatus(t *testing.T) {
	client := startFake(t, "crash")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_ = client.Prompt(ctx, "hello")
	for range client.Events() {
	}

	exitErr := client.ExitError()
	if exitErr == nil {
		t.Fatal("expected exit error")
	}
	if !strings.Contains(exitErr.Error(), "exit status 7") {
		t.Fatalf("missing exit status: %v", exitErr)
	}
	if !strings.Contains(exitErr.Error(), "fakepi crashed: boom") {
		t.Fatalf("missing stderr tail: %v", exitErr)
	}
}

func TestCallReportsEarlyExitWithStderr(t *testing.T) {
	client := startFake(t, "die")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := client.Call(ctx, Command{Type: "get_state"})
	if err == nil {
		t.Fatal("expected error from early exit")
	}
	if !strings.Contains(err.Error(), "exit status 3") {
		t.Fatalf("missing exit status: %v", err)
	}
	if !strings.Contains(err.Error(), "fakepi died on startup") {
		t.Fatalf("missing stderr tail: %v", err)
	}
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

func TestStderrTailRedactsSecretsBeforeTruncation(t *testing.T) {
	const secret = "sk-test-secret-1234567890"
	tail := &stderrTail{secrets: []string{secret}}
	padding := strings.Repeat("x", maxStderrBytes-len(secret))
	if _, err := tail.Write([]byte(secret + padding)); err != nil {
		t.Fatal(err)
	}
	if _, err := tail.Write([]byte("tail")); err != nil {
		t.Fatal(err)
	}
	got := tail.String()
	if strings.Contains(got, secret) || strings.Contains(got, secret[len(secret)/2:]) {
		t.Fatalf("secret fragment leaked after truncation: %q", got)
	}
	if !strings.Contains(got, "tail") {
		t.Fatalf("latest stderr content lost: %q", got)
	}
}
