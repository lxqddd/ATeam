package providers

import (
	"errors"

	"github.com/lxqddd/ATeam/internal/secret"
	"github.com/lxqddd/ATeam/internal/store"
)

func EnvFor(providerRows []store.Provider, keys secret.ProviderKeys) (map[string]string, error) {
	env := map[string]string{}
	for _, provider := range providerRows {
		if !provider.Enabled {
			continue
		}
		envVar := provider.EnvVar
		if envVar == "" {
			envVar = EnvVarFor(provider.ProviderKey)
		}
		if envVar == "" {
			continue
		}
		value, err := keys.GetKey(provider.ID, provider.ProviderKey)
		if err != nil {
			if errors.Is(err, secret.ErrNotFound) {
				continue
			}
			return nil, err
		}
		if value != "" {
			env[envVar] = value
		}
	}
	return env, nil
}
