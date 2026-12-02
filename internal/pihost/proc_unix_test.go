//go:build !windows

package pihost

import (
	"context"
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestCloseKillsProcessTreeWhenPiIgnoresEOF(t *testing.T) {
	bin := buildFake(t)
	if err := os.WriteFile(bin+".hang", nil, 0o600); err != nil {
		t.Fatal(err)
	}

	saved := closeGrace
	closeGrace = 100 * time.Millisecond
	t.Cleanup(func() { closeGrace = saved })

	client, err := Start(context.Background(), Spec{Bin: bin})
	if err != nil {
		t.Fatal(err)
	}
	childPID := waitPIDFile(t, bin+".child.pid")
	t.Cleanup(func() { _ = syscall.Kill(childPID, syscall.SIGKILL) })

	done := make(chan struct{})
	go func() {
		// The test only cares that Close returns; it may report the kill it
		// issued itself, which is covered by TestCloseDoesNotReportItsOwnKill.
		_ = client.Close()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Close did not return after the kill timeout")
	}
	if processAlive(childPID) {
		t.Fatal("child process survived Close")
	}
}

// TestCloseDoesNotReportItsOwnKill pins the close contract: when pi ignores
// stdin EOF and Close terminates the process tree after the grace period, the
// SIGKILL Close issued is not a close failure. Under CPU load that escalation
// happens routinely, and reporting it made healthy closes look broken.
func TestCloseDoesNotReportItsOwnKill(t *testing.T) {
	bin := buildFake(t)
	if err := os.WriteFile(bin+".hang", nil, 0o600); err != nil {
		t.Fatal(err)
	}

	saved := closeGrace
	closeGrace = 100 * time.Millisecond
	t.Cleanup(func() { closeGrace = saved })

	client, err := Start(context.Background(), Spec{Bin: bin})
	if err != nil {
		t.Fatal(err)
	}
	childPID := waitPIDFile(t, bin+".child.pid")
	t.Cleanup(func() { _ = syscall.Kill(childPID, syscall.SIGKILL) })

	if err := client.Close(); err != nil {
		t.Fatalf("Close reported the kill it issued: %v", err)
	}
}

func waitPIDFile(t *testing.T, path string) int {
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

func processAlive(pid int) bool {
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(pid, 0); err != nil {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
	return true
}
