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

func TestAuthFileListKeys(t *testing.T) {
	store := NewAuthFile(filepath.Join(t.TempDir(), "auth.json"))
	if keys, err := store.ListKeys(); err != nil || len(keys) != 0 {
		t.Fatalf("unexpected empty list: %#v %v", keys, err)
	}
	if err := store.SetKey("p1", "deepseek", "sk-one"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetKey("p2", "openai", "sk-two"); err != nil {
		t.Fatal(err)
	}
	keys, err := store.ListKeys()
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 {
		t.Fatalf("unexpected keys: %#v", keys)
	}
	found := map[string]bool{}
	for _, key := range keys {
		found[key] = true
	}
	if !found["sk-one"] || !found["sk-two"] {
		t.Fatalf("missing keys: %#v", keys)
	}
}

func TestMigratingStoreListKeys(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(
		filepath.Join(dir, "auth.json"), filepath.Join(dir, "secrets.json"),
	)
	if err := store.SetKey("p1", "deepseek", "sk-file"); err != nil {
		t.Fatal(err)
	}
	keys, err := store.ListKeys()
	if err != nil || len(keys) != 1 || keys[0] != "sk-file" {
		t.Fatalf("unexpected keys: %#v %v", keys, err)
	}
}

func TestAuthFileDeleteKeyMissingFile(t *testing.T) {
	store := NewAuthFile(filepath.Join(t.TempDir(), "auth.json"))
	if err := store.DeleteKey("p", "k"); err != nil {
		t.Fatalf("delete on missing file: %v", err)
	}
}

func TestAuthFileKeyNormalization(t *testing.T) {
	store := NewAuthFile(filepath.Join(t.TempDir(), "auth.json"))

	// An empty or slash-only providerKey falls back to the provider ID.
	if err := store.SetKey("p1", "", "sk-one"); err != nil {
		t.Fatal(err)
	}
	if value, err := store.GetKey("p1", "/"); err != nil || value != "sk-one" {
		t.Fatalf("unexpected get by provider id: %q %v", value, err)
	}
	// Trailing slashes are trimmed.
	if err := store.SetKey("p2", "deepseek/", "sk-two"); err != nil {
		t.Fatal(err)
	}
	if value, err := store.GetKey("p2", "deepseek"); err != nil || value != "sk-two" {
		t.Fatalf("unexpected get by trimmed key: %q %v", value, err)
	}
	// Blank values are rejected up front.
	if err := store.SetKey("p3", "k", "   "); err == nil {
		t.Fatal("expected error for blank api key")
	}
}

func TestAuthFileIgnoresNonAPIEntries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auth.json")
	raw := `{"p1":{"type":"oauth","key":"x"},"p2":{"type":"api","key":""}}`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewAuthFile(path)
	if _, err := store.GetKey("p1", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("non-api entry should be not found, got %v", err)
	}
	if _, err := store.GetKey("p2", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("empty key should be not found, got %v", err)
	}
	keys, err := store.ListKeys()
	if err != nil || len(keys) != 0 {
		t.Fatalf("unexpected keys: %#v %v", keys, err)
	}
}

func TestAuthFileCorruptJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auth.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewAuthFile(path)
	if _, err := store.GetKey("p", ""); err == nil {
		t.Fatal("expected error reading corrupt auth file")
	}
	if _, err := store.ListKeys(); err == nil {
		t.Fatal("expected error listing corrupt auth file")
	}
}

func TestMigratingStoreDeleteKey(t *testing.T) {
	authPath := filepath.Join(t.TempDir(), "auth.json")
	legacy := &fakeLegacy{values: map[string]string{
		legacyService("p1") + "|api_key": "old-key",
	}}
	store := &MigratingStore{auth: NewAuthFile(authPath), legacy: legacy}

	if err := store.SetKey("p1", "deepseek", "new-key"); err != nil {
		t.Fatal(err)
	}
	if _, ok := legacy.values[legacyService("p1")+"|api_key"]; ok {
		t.Fatal("legacy key not cleaned up by SetKey")
	}
	if err := store.DeleteKey("p1", "deepseek"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetKey("p1", "deepseek"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestMigratingStorePropagatesAuthErrors(t *testing.T) {
	authPath := filepath.Join(t.TempDir(), "auth.json")
	if err := os.WriteFile(authPath, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	legacy := &fakeLegacy{values: map[string]string{
		legacyService("p1") + "|api_key": "old-key",
	}}
	store := &MigratingStore{auth: NewAuthFile(authPath), legacy: legacy}
	if _, err := store.GetKey("p1", "deepseek"); err == nil {
		t.Fatal("expected auth file error to propagate")
	}
	if err := store.SetKey("p1", "deepseek", "new-key"); err == nil {
		t.Fatal("expected auth file error from SetKey")
	}
}

func TestMigratingStorePropagatesLegacyErrors(t *testing.T) {
	store := &MigratingStore{
		auth:   NewAuthFile(filepath.Join(t.TempDir(), "auth.json")),
		legacy: failingLegacy{err: errors.New("legacy unavailable")},
	}
	if _, err := store.GetKey("p1", "deepseek"); err == nil {
		t.Fatal("expected legacy error to propagate")
	}
}

func TestMigratingStoreKeepsLegacyKeyWhenMigrationWriteFails(t *testing.T) {
	dir := t.TempDir()
	readOnlyDir := filepath.Join(dir, "readonly")
	if err := os.Mkdir(readOnlyDir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(readOnlyDir, 0o700) })

	legacy := &fakeLegacy{values: map[string]string{
		legacyService("p1") + "|api_key": "old-key",
	}}
	store := &MigratingStore{
		auth:   NewAuthFile(filepath.Join(readOnlyDir, "auth.json")),
		legacy: legacy,
	}
	value, err := store.GetKey("p1", "deepseek")
	if err != nil || value != "old-key" {
		t.Fatalf("unexpected get: %q %v", value, err)
	}
	if _, ok := legacy.values[legacyService("p1")+"|api_key"]; !ok {
		t.Fatal("legacy key removed even though migration could not be saved")
	}
}
