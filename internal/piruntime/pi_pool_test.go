package piruntime

import (
	"context"
	"io"
	"log/slog"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lxqddd/ATeam/internal/pihost"
)

func buildFakePi(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "fakepi")
	cmd := exec.Command("go", "build", "-o", bin, "github.com/lxqddd/ATeam/cmd/fakepi")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fakepi: %v\n%s", err, out)
	}
	return bin
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func fakeStarter(bin string, starts *atomic.Int32) func(context.Context) (*pihost.Client, error) {
	return func(context.Context) (*pihost.Client, error) {
		starts.Add(1)
		return pihost.Start(context.Background(), pihost.Spec{Bin: bin})
	}
}

func TestPiPoolCloseStopsProcesses(t *testing.T) {
	bin := buildFakePi(t)
	var starts atomic.Int32
	pool := newPiPool(6, time.Minute, testLogger())
	t.Cleanup(pool.Close)

	client, release, err := pool.Acquire(
		context.Background(),
		piPoolKey{ConversationID: "c1", AgentID: "a1"},
		"sig",
		fakeStarter(bin, &starts),
	)
	if err != nil {
		t.Fatal(err)
	}
	release()
	pool.Close()

	select {
	case <-client.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("pool close left a process running")
	}
}

func TestPiPoolEvictsProcess(t *testing.T) {
	bin := buildFakePi(t)
	var starts atomic.Int32
	pool := newPiPool(6, time.Minute, testLogger())
	t.Cleanup(pool.Close)
	key := piPoolKey{ConversationID: "c1", AgentID: "a1"}

	client, release, err := pool.Acquire(
		context.Background(), key, "sig", fakeStarter(bin, &starts),
	)
	if err != nil {
		t.Fatal(err)
	}
	pool.Evict(key)
	select {
	case <-client.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("evicted process still running")
	}
	release()

	_, releaseAgain, err := pool.Acquire(
		context.Background(), key, "sig", fakeStarter(bin, &starts),
	)
	if err != nil {
		t.Fatal(err)
	}
	releaseAgain()
	if starts.Load() != 2 {
		t.Fatalf("starts = %d, want 2 after evict", starts.Load())
	}
}

func TestPiPoolRestartsExitedProcess(t *testing.T) {
	bin := buildFakePi(t)
	var starts atomic.Int32
	pool := newPiPool(6, time.Minute, testLogger())
	t.Cleanup(pool.Close)
	key := piPoolKey{ConversationID: "c1", AgentID: "a1"}

	client, release, err := pool.Acquire(
		context.Background(), key, "sig", fakeStarter(bin, &starts),
	)
	if err != nil {
		t.Fatal(err)
	}
	_ = client.Close()
	<-client.Done()
	release()

	restarted, releaseAgain, err := pool.Acquire(
		context.Background(), key, "sig", fakeStarter(bin, &starts),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer releaseAgain()
	if restarted == client {
		t.Fatal("dead process was reused")
	}
	select {
	case <-restarted.Done():
		t.Fatal("restarted process is already dead")
	default:
	}
	if starts.Load() != 2 {
		t.Fatalf("starts = %d, want 2", starts.Load())
	}
}

func TestPiPoolBlocksBeyondConcurrencyLimit(t *testing.T) {
	bin := buildFakePi(t)
	var starts atomic.Int32
	pool := newPiPool(1, time.Minute, testLogger())
	t.Cleanup(pool.Close)

	_, releaseFirst, err := pool.Acquire(
		context.Background(),
		piPoolKey{ConversationID: "c1", AgentID: "a1"},
		"sig",
		fakeStarter(bin, &starts),
	)
	if err != nil {
		t.Fatal(err)
	}

	acquired := make(chan struct{})
	go func() {
		_, release, err := pool.Acquire(
			context.Background(),
			piPoolKey{ConversationID: "c2", AgentID: "a2"},
			"sig",
			fakeStarter(bin, &starts),
		)
		if err != nil {
			t.Errorf("second acquire: %v", err)
			return
		}
		close(acquired)
		release()
	}()

	select {
	case <-acquired:
		t.Fatal("second acquire did not wait for a free slot")
	case <-time.After(200 * time.Millisecond):
	}

	releaseFirst()
	select {
	case <-acquired:
	case <-time.After(3 * time.Second):
		t.Fatal("second acquire did not proceed after slot freed")
	}
}

func TestPiPoolReclaimsIdleProcessAfterTTL(t *testing.T) {
	bin := buildFakePi(t)
	var starts atomic.Int32
	pool := newPiPool(6, 100*time.Millisecond, testLogger())
	t.Cleanup(pool.Close)
	key := piPoolKey{ConversationID: "c1", AgentID: "a1"}

	client, release, err := pool.Acquire(
		context.Background(), key, "sig", fakeStarter(bin, &starts),
	)
	if err != nil {
		t.Fatal(err)
	}
	release()

	select {
	case <-client.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("idle process was not reclaimed")
	}

	_, releaseAgain, err := pool.Acquire(
		context.Background(), key, "sig", fakeStarter(bin, &starts),
	)
	if err != nil {
		t.Fatal(err)
	}
	releaseAgain()
	if starts.Load() != 2 {
		t.Fatalf("starts = %d, want 2 after reclaim", starts.Load())
	}
}

func TestPiPoolReusesProcessForKey(t *testing.T) {
	bin := buildFakePi(t)
	var starts atomic.Int32
	pool := newPiPool(6, time.Minute, testLogger())
	t.Cleanup(pool.Close)
	key := piPoolKey{ConversationID: "c1", AgentID: "a1"}

	for i := 0; i < 2; i++ {
		client, release, err := pool.Acquire(
			context.Background(), key, "sig", fakeStarter(bin, &starts),
		)
		if err != nil {
			t.Fatal(err)
		}
		if client == nil {
			t.Fatal("nil client")
		}
		release()
	}
	if starts.Load() != 1 {
		t.Fatalf("starts = %d, want 1", starts.Load())
	}
}

func TestPiPoolRestartsWhenSignatureChanges(t *testing.T) {
	bin := buildFakePi(t)
	var starts atomic.Int32
	pool := newPiPool(6, time.Minute, testLogger())
	t.Cleanup(pool.Close)
	key := piPoolKey{ConversationID: "c1", AgentID: "a1"}

	client, release, err := pool.Acquire(
		context.Background(), key, "one", fakeStarter(bin, &starts),
	)
	if err != nil {
		t.Fatal(err)
	}
	release()

	restarted, releaseAgain, err := pool.Acquire(
		context.Background(), key, "two", fakeStarter(bin, &starts),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer releaseAgain()
	if restarted == client {
		t.Fatal("process with a stale configuration was reused")
	}
	select {
	case <-client.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("stale process was not closed")
	}
	if starts.Load() != 2 {
		t.Fatalf("starts = %d, want 2 after signature change", starts.Load())
	}
}
