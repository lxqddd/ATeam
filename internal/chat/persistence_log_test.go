package chat

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/lxqddd/ATeam/internal/store"
)

type logCapture struct {
	mu      sync.Mutex
	records []slog.Record
}

func (c *logCapture) Enabled(context.Context, slog.Level) bool { return true }

func (c *logCapture) Handle(_ context.Context, record slog.Record) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.records = append(c.records, record.Clone())
	return nil
}

func (c *logCapture) WithAttrs([]slog.Attr) slog.Handler { return c }
func (c *logCapture) WithGroup(string) slog.Handler      { return c }

func (c *logCapture) find(message string) []slog.Record {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []slog.Record
	for _, record := range c.records {
		if record.Message == message {
			out = append(out, record)
		}
	}
	return out
}

func recordAttrs(record slog.Record) map[string]string {
	attrs := map[string]string{}
	record.Attrs(func(attr slog.Attr) bool {
		attrs[attr.Key] = attr.Value.String()
		return true
	})
	return attrs
}

func TestLogStoreErrorIncludesIdentifiers(t *testing.T) {
	capture := &logCapture{}
	svc := &ChatService{logger: slog.New(capture)}
	svc.logStoreError(
		"messages.UpdateParts", "conv-1", "msg-1", errors.New("disk full"),
	)

	records := capture.find("chat persistence failed")
	if len(records) != 1 {
		t.Fatalf("logged %d records, want 1", len(records))
	}
	attrs := recordAttrs(records[0])
	if attrs["op"] != "messages.UpdateParts" ||
		attrs["conversationId"] != "conv-1" ||
		attrs["messageId"] != "msg-1" ||
		attrs["error"] != "disk full" {
		t.Fatalf("unexpected attrs: %#v", attrs)
	}
}

func TestLogStoreErrorIgnoresNil(t *testing.T) {
	capture := &logCapture{}
	svc := &ChatService{logger: slog.New(capture)}
	svc.logStoreError("messages.UpdateParts", "conv-1", "msg-1", nil)
	if records := capture.find("chat persistence failed"); len(records) != 0 {
		t.Fatalf("logged %d records for a nil error", len(records))
	}
}

func TestAdvanceFailureIsLogged(t *testing.T) {
	svc := newTestChatService(t, immediateRunner("Hi"))
	capture := &logCapture{}
	svc.logger = slog.New(capture)
	svc.members = func(string) ([]store.Agent, error) { return nil, nil }
	svc.cursor = func(string, string) (int64, error) { return 0, nil }
	svc.advance = func(string, string, int64) error {
		return errors.New("advance failed")
	}
	_, _, done := captureDeltas(svc)

	if _, err := svc.SendMessage("__default__", "hello", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for completion")
	}

	for _, record := range capture.find("chat persistence failed") {
		if recordAttrs(record)["op"] == "sessionState.Advance" {
			return
		}
	}
	t.Fatalf("advance failure was not logged")
}

func TestCleanRunLogsNoPersistenceErrors(t *testing.T) {
	svc := newTestChatService(t, immediateRunner("Hi"))
	capture := &logCapture{}
	svc.logger = slog.New(capture)
	svc.members = func(string) ([]store.Agent, error) { return nil, nil }
	svc.cursor = func(string, string) (int64, error) { return 0, nil }
	_, _, done := captureDeltas(svc)

	if _, err := svc.SendMessage("__default__", "hello", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for completion")
	}
	if records := capture.find("chat persistence failed"); len(records) != 0 {
		t.Fatalf("clean run logged %d persistence failures", len(records))
	}
}
