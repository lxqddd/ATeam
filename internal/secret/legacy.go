package secret

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/zalando/go-keyring"
)

// LegacyStore is the old keychain/service-based secret API. It is kept only
// for migrating existing installs into auth.json.
type LegacyStore interface {
	Set(service, account, value string) error
	Get(service, account string) (string, error)
	Delete(service, account string) error
}

// KeyringStore talks to the OS keychain. The function fields are nil in
// production; tests inject fakes so they never touch the real keychain.
type KeyringStore struct {
	setFn    func(service, account, value string) error
	getFn    func(service, account string) (string, error)
	deleteFn func(service, account string) error
}

func (k KeyringStore) Set(service, account, value string) error {
	if k.setFn != nil {
		return k.setFn(service, account, value)
	}
	return keyring.Set(service, account, value)
}

func (k KeyringStore) Get(service, account string) (string, error) {
	get := k.getFn
	if get == nil {
		get = keyring.Get
	}
	value, err := get(service, account)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNotFound
	}
	return value, err
}

func (k KeyringStore) Delete(service, account string) error {
	del := k.deleteFn
	if del == nil {
		del = keyring.Delete
	}
	err := del(service, account)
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
