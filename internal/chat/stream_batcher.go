package chat

import (
	"sync"
	"time"
)

const deltaFlushInterval = 40 * time.Millisecond

// deltaBatcher aggregates consecutive stream deltas and flushes them at most
// once per interval, so the frontend sees 30-50ms worth of text per update.
type deltaBatcher struct {
	mu       sync.Mutex
	flushMu  sync.Mutex
	interval time.Duration
	emit     func(Delta)
	pending  []Delta
	timer    *time.Timer
	closed   bool
}

func newDeltaBatcher(interval time.Duration, emit func(Delta)) *deltaBatcher {
	return &deltaBatcher{interval: interval, emit: emit}
}

func (b *deltaBatcher) Add(delta Delta) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	if n := len(b.pending); n > 0 &&
		b.pending[n-1].MessageID == delta.MessageID &&
		b.pending[n-1].Kind == delta.Kind {
		b.pending[n-1].Delta += delta.Delta
	} else {
		b.pending = append(b.pending, delta)
	}
	if b.timer == nil {
		b.timer = time.AfterFunc(b.interval, b.Flush)
	}
}

func (b *deltaBatcher) Flush() {
	b.flushMu.Lock()
	defer b.flushMu.Unlock()

	b.mu.Lock()
	pending := b.pending
	b.pending = nil
	timer := b.timer
	b.timer = nil
	b.mu.Unlock()

	if timer != nil {
		timer.Stop()
	}
	for _, delta := range pending {
		b.emit(delta)
	}
}

func (b *deltaBatcher) Close() {
	b.mu.Lock()
	b.closed = true
	b.mu.Unlock()
	b.Flush()
}
