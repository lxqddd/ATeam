package secret

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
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
