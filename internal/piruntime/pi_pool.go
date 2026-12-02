package piruntime

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/lxqddd/ATeam/internal/pihost"
)

var errPiPoolClosed = errors.New("pi pool closed")

type piPoolKey struct {
	ConversationID string
	AgentID        string
}

type piPoolEntry struct {
	client    *pihost.Client
	signature string
	lastUsed  time.Time
	busy      bool
}

type piPool struct {
	mu       sync.Mutex
	entries  map[piPoolKey]*piPoolEntry
	slots    chan struct{}
	ttl      time.Duration
	interval time.Duration
	logger   *slog.Logger
	stop     chan struct{}
	done     chan struct{}
	closed   bool
}

func newPiPool(limit int, ttl time.Duration, logger *slog.Logger) *piPool {
	if logger == nil {
		logger = slog.Default()
	}
	interval := ttl / 5
	if interval < 10*time.Millisecond {
		interval = 10 * time.Millisecond
	}
	pool := &piPool{
		entries:  map[piPoolKey]*piPoolEntry{},
		slots:    make(chan struct{}, limit),
		ttl:      ttl,
		interval: interval,
		logger:   logger,
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
	}
	go pool.run()
	return pool
}

func (p *piPool) run() {
	defer close(p.done)
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()
	for {
		select {
		case <-p.stop:
			return
		case now := <-ticker.C:
			p.sweep(now)
		}
	}
}

func (p *piPool) sweep(now time.Time) {
	p.mu.Lock()
	var idle []*pihost.Client
	for key, entry := range p.entries {
		if entry.client == nil {
			continue
		}
		if !entry.busy && now.Sub(entry.lastUsed) >= p.ttl {
			delete(p.entries, key)
			idle = append(idle, entry.client)
		}
	}
	remaining := len(p.entries)
	p.mu.Unlock()
	for _, client := range idle {
		if err := client.Close(); err != nil {
			p.logger.Warn("failed to close idle pi process", "error", err)
		}
	}
	if len(idle) > 0 {
		p.logger.Info(
			"pi processes reclaimed",
			"count", len(idle), "remaining", remaining,
		)
	}
}

func (p *piPool) Acquire(
	ctx context.Context,
	key piPoolKey,
	signature string,
	start func(context.Context) (*pihost.Client, error),
) (*pihost.Client, func(), error) {
	select {
	case p.slots <- struct{}{}:
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	case <-p.stop:
		return nil, nil, errPiPoolClosed
	}

	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		<-p.slots
		return nil, nil, errPiPoolClosed
	}
	entry := p.entries[key]
	if entry != nil && entry.client == nil {
		// Another goroutine is starting this process; run on a temporary one.
		p.mu.Unlock()
		return p.acquireEphemeral(ctx, start)
	}
	if entry != nil && !clientClosed(entry.client) && entry.busy {
		// The process is serving another message; leave it alone.
		p.mu.Unlock()
		return p.acquireEphemeral(ctx, start)
	}
	if entry != nil && !clientClosed(entry.client) && entry.signature == signature {
		entry.busy = true
		entry.lastUsed = time.Now()
		p.mu.Unlock()
		p.logger.Debug("pi process reused", "conversation", key.ConversationID, "agent", key.AgentID)
		return entry.client, p.releaseKey(key, entry.client), nil
	}
	var stale *pihost.Client
	staleAlive := false
	if entry != nil {
		delete(p.entries, key)
		stale = entry.client
		staleAlive = !clientClosed(stale)
	}
	placeholder := &piPoolEntry{signature: signature, busy: true}
	p.entries[key] = placeholder
	p.mu.Unlock()

	if stale != nil {
		if err := stale.Close(); err != nil {
			p.logger.Warn("failed to close stale pi process", "error", err)
		}
		reason := "pi process exited; restarting"
		if staleAlive {
			reason = "pi process configuration changed; restarting"
		}
		p.logger.Info(
			reason,
			"conversation", key.ConversationID, "agent", key.AgentID,
		)
	}

	client, err := start(ctx)
	p.mu.Lock()
	if err != nil {
		if p.entries[key] == placeholder {
			delete(p.entries, key)
		}
		p.mu.Unlock()
		<-p.slots
		return nil, nil, err
	}
	if p.closed {
		if p.entries[key] == placeholder {
			delete(p.entries, key)
		}
		p.mu.Unlock()
		_ = client.Close()
		<-p.slots
		return nil, nil, errPiPoolClosed
	}
	entry = &piPoolEntry{
		client: client, signature: signature, busy: true, lastUsed: time.Now(),
	}
	p.entries[key] = entry
	size := len(p.entries)
	p.mu.Unlock()
	p.logger.Info(
		"pi process started",
		"conversation", key.ConversationID, "agent", key.AgentID,
		"processes", size,
	)
	return client, p.releaseKey(key, client), nil
}

func (p *piPool) acquireEphemeral(
	ctx context.Context,
	start func(context.Context) (*pihost.Client, error),
) (*pihost.Client, func(), error) {
	client, err := start(ctx)
	if err != nil {
		<-p.slots
		return nil, nil, err
	}
	return client, p.releaseEphemeral(client), nil
}

func (p *piPool) releaseEphemeral(client *pihost.Client) func() {
	var once sync.Once
	return func() {
		once.Do(func() {
			_ = client.Close()
			<-p.slots
		})
	}
}

func clientClosed(client *pihost.Client) bool {
	select {
	case <-client.Done():
		return true
	default:
		return false
	}
}

func (p *piPool) releaseKey(key piPoolKey, client *pihost.Client) func() {
	var once sync.Once
	return func() {
		once.Do(func() {
			p.mu.Lock()
			if entry := p.entries[key]; entry != nil && entry.client == client {
				entry.busy = false
				entry.lastUsed = time.Now()
			}
			p.mu.Unlock()
			<-p.slots
		})
	}
}

func (p *piPool) Evict(key piPoolKey) {
	p.mu.Lock()
	entry := p.entries[key]
	if entry != nil {
		delete(p.entries, key)
	}
	p.mu.Unlock()
	if entry != nil && entry.client != nil {
		_ = entry.client.Close()
		p.logger.Info(
			"pi process evicted",
			"conversation", key.ConversationID, "agent", key.AgentID,
		)
	}
}

func (p *piPool) Close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	close(p.stop)
	var clients []*pihost.Client
	for key, entry := range p.entries {
		if entry.client != nil {
			clients = append(clients, entry.client)
		}
		delete(p.entries, key)
	}
	p.mu.Unlock()
	<-p.done
	for _, client := range clients {
		_ = client.Close()
	}
	p.logger.Info("pi pool closed", "processes", len(clients))
}
