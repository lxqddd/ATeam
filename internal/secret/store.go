package secret

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/zalando/go-keyring"
)

var ErrNotFound = errors.New("secret not found")

// ProviderKeys stores provider API keys in a 0600 auth.json file, mirroring
// opencode's auth file: {"<provider>":{"type":"api","key":"..."}}.
type ProviderKeys interface {
	GetKey(providerID, providerKey string) (string, error)
	SetKey(providerID, providerKey, value string) error
	DeleteKey(providerID, providerKey string) error
}

type authEntry struct {
	Type string `json:"type"`
	Key  string `json:"key"`
}

type AuthFile struct {
	path string
	mu   sync.Mutex
}

func NewAuthFile(path string) *AuthFile {
	return &AuthFile{path: path}
}

func (a *AuthFile) GetKey(providerID, providerKey string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	values, err := a.load()
	if err != nil {
		return "", err
	}
	raw, ok := values[authKey(providerID, providerKey)]
	if !ok {
		return "", ErrNotFound
	}
	var entry authEntry
	if err := json.Unmarshal(raw, &entry); err != nil {
		return "", err
	}
	if entry.Type != "api" || entry.Key == "" {
		return "", ErrNotFound
	}
	return entry.Key, nil
}

func (a *AuthFile) SetKey(providerID, providerKey, value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return errors.New("api key is empty")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	values, err := a.load()
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(authEntry{Type: "api", Key: value})
	if err != nil {
		return err
	}
	values[authKey(providerID, providerKey)] = encoded
	return a.save(values)
}

func (a *AuthFile) DeleteKey(providerID, providerKey string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, err := os.Stat(a.path); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	values, err := a.load()
	if err != nil {
		return err
	}
	delete(values, authKey(providerID, providerKey))
	return a.save(values)
}

// ListKeys returns every API key stored in the auth file so callers can
// register them with the log redactor.
func (a *AuthFile) ListKeys() ([]string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	values, err := a.load()
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(values))
	for _, raw := range values {
		var entry authEntry
		if err := json.Unmarshal(raw, &entry); err != nil {
			continue
		}
		if entry.Type == "api" && entry.Key != "" {
			keys = append(keys, entry.Key)
		}
	}
	return keys, nil
}

func (a *AuthFile) load() (map[string]json.RawMessage, error) {
	data, err := os.ReadFile(a.path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]json.RawMessage{}, nil
	}
	if err != nil {
		return nil, err
	}
	if info, err := os.Stat(a.path); err == nil && info.Mode().Perm()&0o077 != 0 {
		_ = os.Chmod(a.path, 0o600)
	}
	values := map[string]json.RawMessage{}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &values); err != nil {
			return nil, err
		}
	}
	return values, nil
}

func (a *AuthFile) save(values map[string]json.RawMessage) error {
	data, err := json.MarshalIndent(values, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(a.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, "auth-*.json")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if err := temp.Chmod(0o600); err != nil {
		temp.Close()
		return err
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(tempPath, a.path)
}

func authKey(providerID, providerKey string) string {
	key := strings.TrimRight(strings.TrimSpace(providerKey), "/")
	if key == "" {
		return providerID
	}
	return key
}

type MigratingStore struct {
	auth   *AuthFile
	legacy LegacyStore
}

// NewStore returns the auth-file store, lazily migrating keys from the old
// keychain/secrets.json storage the first time they are read.
func NewStore(authPath, legacyFallbackPath string) *MigratingStore {
	return &MigratingStore{
		auth: NewAuthFile(authPath),
		legacy: &HybridStore{
			keyring:  KeyringStore{},
			fallback: NewFileStore(legacyFallbackPath),
		},
	}
}

func (m *MigratingStore) GetKey(providerID, providerKey string) (string, error) {
	value, err := m.auth.GetKey(providerID, providerKey)
	if err == nil {
		return value, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return "", err
	}
	service := legacyService(providerID)
	value, err = m.legacy.Get(service, "api_key")
	if err != nil {
		return "", err
	}
	if err := m.auth.SetKey(providerID, providerKey, value); err == nil {
		_ = m.legacy.Delete(service, "api_key")
	}
	return value, nil
}

func (m *MigratingStore) SetKey(providerID, providerKey, value string) error {
	if err := m.auth.SetKey(providerID, providerKey, value); err != nil {
		return err
	}
	_ = m.legacy.Delete(legacyService(providerID), "api_key")
	return nil
}

func (m *MigratingStore) DeleteKey(providerID, providerKey string) error {
	err := m.auth.DeleteKey(providerID, providerKey)
	_ = m.legacy.Delete(legacyService(providerID), "api_key")
	return err
}

func (m *MigratingStore) ListKeys() ([]string, error) {
	return m.auth.ListKeys()
}

func legacyService(providerID string) string {
	return "com.ateam.provider." + providerID
}

// LegacyStore is the old keychain/service-based secret API. It is kept only
// for migrating existing installs into auth.json.
type LegacyStore interface {
	Set(service, account, value string) error
	Get(service, account string) (string, error)
	Delete(service, account string) error
}

type KeyringStore struct{}

func (KeyringStore) Set(service, account, value string) error {
	return keyring.Set(service, account, value)
}

func (KeyringStore) Get(service, account string) (string, error) {
	value, err := keyring.Get(service, account)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNotFound
	}
	return value, err
}

func (KeyringStore) Delete(service, account string) error {
	err := keyring.Delete(service, account)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

type FileStore struct {
	path string
	mu   sync.Mutex
}

func NewFileStore(path string) *FileStore {
	return &FileStore{path: path}
}

func (f *FileStore) Set(service, account, value string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	values, err := f.load()
	if err != nil {
		return err
	}
	values[key(service, account)] = value
	return f.save(values)
}

func (f *FileStore) Get(service, account string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	values, err := f.load()
	if err != nil {
		return "", err
	}
	value, ok := values[key(service, account)]
	if !ok {
		return "", ErrNotFound
	}
	return value, nil
}

func (f *FileStore) Delete(service, account string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, err := os.Stat(f.path); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	values, err := f.load()
	if err != nil {
		return err
	}
	delete(values, key(service, account))
	return f.save(values)
}

func (f *FileStore) load() (map[string]string, error) {
	data, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	values := map[string]string{}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &values); err != nil {
			return nil, err
		}
	}
	return values, nil
}

func (f *FileStore) save(values map[string]string) error {
	data, err := json.MarshalIndent(values, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(f.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, "secrets-*.json")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if err := temp.Chmod(0o600); err != nil {
		temp.Close()
		return err
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(tempPath, f.path)
}

func key(service, account string) string {
	return service + "\x00" + account
}

type HybridStore struct {
	keyring  LegacyStore
	fallback LegacyStore
}

func (h *HybridStore) Set(service, account, value string) error {
	if err := h.keyring.Set(service, account, value); err == nil {
		return nil
	}
	return h.fallback.Set(service, account, value)
}

func (h *HybridStore) Get(service, account string) (string, error) {
	value, err := h.keyring.Get(service, account)
	if err == nil {
		return value, nil
	}
	return h.fallback.Get(service, account)
}

func (h *HybridStore) Delete(service, account string) error {
	_ = h.keyring.Delete(service, account)
	return h.fallback.Delete(service, account)
}
