package secret

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestAuthFileRoundtrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auth.json")
	store := NewAuthFile(path)

	if err := store.SetKey("provider-id", "deepseek", "sk-test"); err != nil {
		t.Fatal(err)
	}
	value, err := store.GetKey("provider-id", "deepseek")
	if err != nil || value != "sk-test" {
		t.Fatalf("unexpected get: %q %v", value, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("file mode = %o, want 600", info.Mode().Perm())
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file map[string]struct {
		Type string `json:"type"`
		Key  string `json:"key"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	if file["deepseek"].Type != "api" || file["deepseek"].Key != "sk-test" {
		t.Fatalf("unexpected auth file: %s", raw)
	}

	if err := store.DeleteKey("provider-id", "deepseek"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetKey("provider-id", "deepseek"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestAuthFileFixesPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auth.json")
	store := NewAuthFile(path)
	if err := store.SetKey("provider-id", "deepseek", "sk-test"); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetKey("provider-id", "deepseek"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("file mode = %o, want 600", info.Mode().Perm())
	}
}

type fakeLegacy struct {
	values map[string]string
}

func (f *fakeLegacy) Set(service, account, value string) error {
	f.values[service+"|"+account] = value
	return nil
}

func (f *fakeLegacy) Get(service, account string) (string, error) {
	value, ok := f.values[service+"|"+account]
	if !ok {
		return "", ErrNotFound
	}
	return value, nil
}

func (f *fakeLegacy) Delete(service, account string) error {
	delete(f.values, service+"|"+account)
	return nil
}

func TestMigratingStoreImportsLegacyKey(t *testing.T) {
	authPath := filepath.Join(t.TempDir(), "auth.json")
	legacy := &fakeLegacy{values: map[string]string{
		legacyService("provider-id") + "|api_key": "old-key",
	}}
	store := &MigratingStore{auth: NewAuthFile(authPath), legacy: legacy}

	value, err := store.GetKey("provider-id", "deepseek")
	if err != nil || value != "old-key" {
		t.Fatalf("unexpected get: %q %v", value, err)
	}
	if _, ok := legacy.values[legacyService("provider-id")+"|api_key"]; ok {
		t.Fatal("legacy key was not removed after migration")
	}
	value, err = NewAuthFile(authPath).GetKey("provider-id", "deepseek")
	if err != nil || value != "old-key" {
		t.Fatalf("auth file missing migrated key: %q %v", value, err)
	}
}
