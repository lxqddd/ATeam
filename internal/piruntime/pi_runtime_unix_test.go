//go:build !windows

package piruntime

import (
	"context"
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/lxqddd/ATeam/internal/agent"
)

func TestPiRuntimeReleaseKillsStuckProcessTree(t *testing.T) {
	bin := buildFakePi(t)
	t.Setenv("ATEAM_PI_BIN", bin)
	if err := os.WriteFile(bin+".hang", nil, 0o600); err != nil {
		t.Fatal(err)
	}

	savedAbort, savedSettle := abortTimeout, settleTimeout
	abortTimeout = 100 * time.Millisecond
	settleTimeout = 100 * time.Millisecond
	t.Cleanup(func() {
		abortTimeout = savedAbort
		settleTimeout = savedSettle
	})

	env := newPiRuntimeTestEnv(t)
	ctx, cancel := context.WithCancel(context.Background())
	_, release, err := env.runtime.Runner(ctx, env.conversationID, env.agentID)
	if err != nil {
		t.Fatal(err)
	}
	childPID := waitChildPID(t, bin+".child.pid")
	t.Cleanup(func() { _ = syscall.Kill(childPID, syscall.SIGKILL) })

	cancel()
	released := make(chan struct{})
	go func() {
		release()
		close(released)
	}()
	select {
	case <-released:
	case <-time.After(6 * time.Second):
		t.Fatal("release did not return")
	}
	if processStillAlive(childPID) {
		t.Fatal("child process survived the stop")
	}
	if starts := fakeStartCount(t, bin); starts != 1 {
		t.Fatalf("process starts = %d, want 1 before the restart", starts)
	}
	if err := os.Remove(bin + ".hang"); err != nil {
		t.Fatal(err)
	}

	// The stuck process was killed; the next message starts a fresh one.
	runner, releaseAgain, err := env.runtime.Runner(
		context.Background(), env.conversationID, env.agentID,
	)
	if err != nil {
		t.Fatal(err)
	}
	var reply strings.Builder
	runErr := runner.Run(context.Background(), "hello", func(event agent.StreamEvent) {
		if event.Kind == agent.KindTextDelta {
			reply.WriteString(event.Delta)
		}
	})
	releaseAgain()
	if runErr != nil {
		t.Fatal(runErr)
	}
	if !strings.Contains(reply.String(), "Fake reply to: hello") {
		t.Fatalf("unexpected reply after restart: %q", reply.String())
	}
	if starts := fakeStartCount(t, bin); starts != 2 {
		t.Fatalf("process starts = %d, want 2 after the restart", starts)
	}
}

func waitChildPID(t *testing.T, path string) int {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(path)
		if err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil {
				return pid
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("child pid file %s was not written", path)
	return 0
}

func processStillAlive(pid int) bool {
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(pid, 0); err != nil {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
	return true
}
