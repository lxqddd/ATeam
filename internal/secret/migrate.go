package secret

import (
	"errors"
)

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
