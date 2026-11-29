package secret

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFileStoreRoundtrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secrets.json")
	store := NewFileStore(path)

	if err := store.Set("svc", "key", "secret-value"); err != nil {
		t.Fatal(err)
	}
	value, err := store.Get("svc", "key")
	if err != nil || value != "secret-value" {
		t.Fatalf("unexpected get: %q %v", value, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("file mode = %o, want 600", info.Mode().Perm())
	}

	if err := store.Delete("svc", "key"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get("svc", "key"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
