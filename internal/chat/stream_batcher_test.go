package chat

import (
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestDeltaBatcherMergesConsecutiveDeltas(t *testing.T) {
	var mu sync.Mutex
	var got []Delta
	batcher := newDeltaBatcher(time.Hour, func(delta Delta) {
		mu.Lock()
		got = append(got, delta)
		mu.Unlock()
	})

	batcher.Add(Delta{MessageID: "m1", Kind: "text", Delta: "a"})
	batcher.Add(Delta{MessageID: "m1", Kind: "text", Delta: "b"})
	batcher.Add(Delta{MessageID: "m1", Kind: "thinking", Delta: "t"})
	batcher.Add(Delta{MessageID: "m1", Kind: "text", Delta: "c"})
	batcher.Close()

	want := []Delta{
		{MessageID: "m1", Kind: "text", Delta: "ab"},
		{MessageID: "m1", Kind: "thinking", Delta: "t"},
		{MessageID: "m1", Kind: "text", Delta: "c"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("flushed deltas = %#v, want %#v", got, want)
	}
}

func TestDeltaBatcherFlushesAfterInterval(t *testing.T) {
	emitted := make(chan Delta, 4)
	batcher := newDeltaBatcher(20*time.Millisecond, func(delta Delta) {
		emitted <- delta
	})
	t.Cleanup(batcher.Close)

	batcher.Add(Delta{MessageID: "m1", Kind: "text", Delta: "hi"})

	select {
	case delta := <-emitted:
		if delta.Delta != "hi" {
			t.Fatalf("delta = %q, want hi", delta.Delta)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("buffered delta was not flushed")
	}

	select {
	case delta := <-emitted:
		t.Fatalf("delta emitted twice: %#v", delta)
	case <-time.After(80 * time.Millisecond):
	}
}

func TestDeltaBatcherCloseFlushesPendingTail(t *testing.T) {
	emitted := make(chan Delta, 4)
	batcher := newDeltaBatcher(time.Hour, func(delta Delta) {
		emitted <- delta
	})

	batcher.Add(Delta{MessageID: "m1", Kind: "text", Delta: "tail"})
	batcher.Close()

	select {
	case delta := <-emitted:
		if delta.Delta != "tail" {
			t.Fatalf("delta = %q, want tail", delta.Delta)
		}
	case <-time.After(time.Second):
		t.Fatal("close did not flush the pending tail")
	}
}

func TestDeltaBatcherIgnoresEmptyFlush(t *testing.T) {
	emitted := make(chan Delta, 1)
	batcher := newDeltaBatcher(time.Hour, func(delta Delta) {
		emitted <- delta
	})
	batcher.Flush()
	batcher.Close()

	select {
	case delta := <-emitted:
		t.Fatalf("unexpected delta: %#v", delta)
	default:
	}
}
