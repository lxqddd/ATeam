package providers

import (
	"testing"

	"github.com/lxqddd/ATeam/internal/secret"
	"github.com/lxqddd/ATeam/internal/store"
)

type fakeSecrets struct {
	values map[string]string
}

func (f fakeSecrets) Set(service, account, value string) error {
	f.values[service+"|"+account] = value
	return nil
}

func (f fakeSecrets) Get(service, account string) (string, error) {
	value, ok := f.values[service+"|"+account]
	if !ok {
		return "", secret.ErrNotFound
	}
	return value, nil
}

func (f fakeSecrets) Delete(service, account string) error {
	delete(f.values, service+"|"+account)
	return nil
}

func TestEnvFor(t *testing.T) {
	secrets := fakeSecrets{values: map[string]string{
		"com.ateam.provider.p1|api_key": "deepseek-key",
		"com.ateam.provider.p2|api_key": "bailian-key",
		"com.ateam.provider.p3|api_key": "disabled-key",
	}}
	providers := []store.Provider{
		{ID: "p1", Kind: "preset", ProviderKey: "deepseek", EnvVar: "DEEPSEEK_API_KEY", Enabled: true},
		{ID: "p2", Kind: "custom", ProviderKey: "bailian", Enabled: true},
		{ID: "p3", Kind: "custom", ProviderKey: "volcano", Enabled: false},
	}

	env, err := EnvFor(providers, secrets)
	if err != nil {
		t.Fatal(err)
	}
	if env["DEEPSEEK_API_KEY"] != "deepseek-key" {
		t.Fatalf("unexpected deepseek env: %#v", env)
	}
	if env["ATEAM_PROVIDER_BAILIAN_KEY"] != "bailian-key" {
		t.Fatalf("unexpected bailian env: %#v", env)
	}
	if _, ok := env["ATEAM_PROVIDER_VOLCANO_KEY"]; ok {
		t.Fatal("disabled provider should not inject env")
	}
}
