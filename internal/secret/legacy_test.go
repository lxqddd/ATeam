package secret

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestFileStoreRoundtrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "secrets.json")
	store := NewFileStore(path)
	if _, err := store.Get("svc", "acct"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	if err := store.Set("svc", "acct", "v1"); err != nil {
		t.Fatal(err)
	}
	value, err := store.Get("svc", "acct")
	if err != nil || value != "v1" {
		t.Fatalf("unexpected get: %q %v", value, err)
	}

	value, err = NewFileStore(path).Get("svc", "acct")
	if err != nil || value != "v1" {
		t.Fatalf("value did not persist: %q %v", value, err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("file mode = %o, want 600", info.Mode().Perm())
	}
	dirInfo, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if dirInfo.Mode().Perm() != 0o700 {
		t.Fatalf("dir mode = %o, want 700", dirInfo.Mode().Perm())
	}

	if err := store.Delete("svc", "acct"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get("svc", "acct"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestFileStoreDeleteMissingFile(t *testing.T) {
	store := NewFileStore(filepath.Join(t.TempDir(), "missing.json"))
	if err := store.Delete("svc", "acct"); err != nil {
		t.Fatalf("delete on missing file: %v", err)
	}
}

func TestFileStoreCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secrets.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewFileStore(path)
	if _, err := store.Get("svc", "acct"); err == nil {
		t.Fatal("expected error reading corrupt file")
	}
	if err := store.Set("svc", "acct", "v"); err == nil {
		t.Fatal("expected error writing over corrupt file")
	}
	if err := store.Delete("svc", "acct"); err == nil {
		t.Fatal("expected error deleting in corrupt file")
	}
}

type failingLegacy struct{ err error }

func (f failingLegacy) Set(string, string, string) error { return f.err }
func (f failingLegacy) Get(string, string) (string, error) {
	return "", f.err
}
func (f failingLegacy) Delete(string, string) error { return f.err }

func TestHybridStorePrefersKeyring(t *testing.T) {
	keyring := &fakeLegacy{values: map[string]string{}}
	fallback := &fakeLegacy{values: map[string]string{}}
	store := &HybridStore{keyring: keyring, fallback: fallback}

	if err := store.Set("svc", "acct", "v"); err != nil {
		t.Fatal(err)
	}
	if keyring.values["svc|acct"] != "v" {
		t.Fatalf("keyring not used: %#v", keyring.values)
	}
	if _, ok := fallback.values["svc|acct"]; ok {
		t.Fatalf("fallback written despite healthy keyring: %#v", fallback.values)
	}
	value, err := store.Get("svc", "acct")
	if err != nil || value != "v" {
		t.Fatalf("unexpected get: %q %v", value, err)
	}
	if err := store.Delete("svc", "acct"); err != nil {
		t.Fatal(err)
	}
	if _, ok := keyring.values["svc|acct"]; ok {
		t.Fatal("keyring entry not deleted")
	}
}

func TestHybridStoreFallsBackWhenKeyringFails(t *testing.T) {
	boom := errors.New("keyring unavailable")
	fallback := &fakeLegacy{values: map[string]string{}}
	store := &HybridStore{
		keyring:  failingLegacy{err: boom},
		fallback: fallback,
	}

	if err := store.Set("svc", "acct", "v"); err != nil {
		t.Fatal(err)
	}
	if fallback.values["svc|acct"] != "v" {
		t.Fatalf("fallback not written: %#v", fallback.values)
	}
	value, err := store.Get("svc", "acct")
	if err != nil || value != "v" {
		t.Fatalf("unexpected get: %q %v", value, err)
	}
	if err := store.Delete("svc", "acct"); err != nil {
		t.Fatal(err)
	}
	if _, ok := fallback.values["svc|acct"]; ok {
		t.Fatal("fallback entry not deleted")
	}
}

func TestKeyringStoreDelegatesToInjectedFunctions(t *testing.T) {
	store := KeyringStore{
		setFn: func(service, account, value string) error {
			if service != "svc" || account != "acct" || value != "v" {
				return errors.New("unexpected set arguments")
			}
			return nil
		},
		getFn: func(service, account string) (string, error) {
			if service != "svc" || account != "acct" {
				return "", errors.New("unexpected get arguments")
			}
			return "v", nil
		},
		deleteFn: func(service, account string) error {
			if service != "svc" || account != "acct" {
				return errors.New("unexpected delete arguments")
			}
			return nil
		},
	}
	if err := store.Set("svc", "acct", "v"); err != nil {
		t.Fatal(err)
	}
	if value, err := store.Get("svc", "acct"); err != nil || value != "v" {
		t.Fatalf("unexpected get: %q %v", value, err)
	}
	if err := store.Delete("svc", "acct"); err != nil {
		t.Fatal(err)
	}
}

func TestKeyringStoreTranslatesNotFound(t *testing.T) {
	store := KeyringStore{
		getFn: func(string, string) (string, error) {
			return "", keyring.ErrNotFound
		},
		deleteFn: func(string, string) error {
			return keyring.ErrNotFound
		},
	}
	if _, err := store.Get("svc", "acct"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if err := store.Delete("svc", "acct"); err != nil {
		t.Fatalf("delete should swallow not-found, got %v", err)
	}
}

func TestKeyringStorePropagatesOtherErrors(t *testing.T) {
	boom := errors.New("boom")
	store := KeyringStore{
		getFn: func(string, string) (string, error) {
			return "", boom
		},
		deleteFn: func(string, string) error {
			return boom
		},
	}
	if _, err := store.Get("svc", "acct"); !errors.Is(err, boom) {
		t.Fatalf("expected keyring error, got %v", err)
	}
	if err := store.Delete("svc", "acct"); !errors.Is(err, boom) {
		t.Fatalf("expected keyring error, got %v", err)
	}
}
