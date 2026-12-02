package api

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"sync"
	"testing"

	"github.com/lxqddd/ATeam/internal/app"
	"github.com/lxqddd/ATeam/internal/store"
)

type logSink struct {
	mu      sync.Mutex
	records []slog.Record
}

func (s *logSink) Enabled(context.Context, slog.Level) bool { return true }

func (s *logSink) Handle(_ context.Context, record slog.Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = append(s.records, record.Clone())
	return nil
}

func (s *logSink) WithAttrs([]slog.Attr) slog.Handler { return s }
func (s *logSink) WithGroup(string) slog.Handler      { return s }

func (s *logSink) find(message string) []slog.Record {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []slog.Record
	for _, record := range s.records {
		if record.Message == message {
			out = append(out, record)
		}
	}
	return out
}

type failingSecrets struct {
	getValue  string
	deleteErr error
}

func (f failingSecrets) GetKey(string, string) (string, error) { return f.getValue, nil }
func (f failingSecrets) SetKey(string, string, string) error   { return nil }
func (f failingSecrets) DeleteKey(string, string) error        { return f.deleteErr }

func TestProviderServiceLogsKeyCleanupFailures(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	repo := store.NewProviderRepo(db)
	settings := store.NewSettingsRepo(db)
	sink := &logSink{}
	secrets := failingSecrets{
		getValue:  "sk-old",
		deleteErr: errors.New("keychain unavailable"),
	}
	svc := NewProviderService(
		repo, settings, secrets, t.TempDir(), app.NewRedactor(), slog.New(sink),
	)

	provider, err := repo.CreateProvider(store.Provider{
		Kind: "custom", ProviderKey: "old", Name: "Old Provider",
		APIType: "openai-completions", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Changing the provider key moves the secret and cleans up the old entry.
	if _, err := svc.UpdateProvider(provider.ID, ProviderInput{
		ProviderKey: "new", Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	if records := sink.find("failed to delete old provider key"); len(records) != 1 {
		t.Fatalf("old key cleanup failure not logged: %#v", records)
	}

	if err := svc.DeleteProvider(provider.ID); err != nil {
		t.Fatal(err)
	}
	if records := sink.find("failed to delete provider key"); len(records) != 1 {
		t.Fatalf("provider key cleanup failure not logged: %#v", records)
	}
}
