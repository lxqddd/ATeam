package providers

import "testing"

func TestPresetCatalog(t *testing.T) {
	deepseek, ok := GetPreset("deepseek")
	if !ok || deepseek.Kind != "preset" || deepseek.ProviderKey != "deepseek" {
		t.Fatalf("unexpected deepseek preset: %#v", deepseek)
	}
	if deepseek.EnvVar != "DEEPSEEK_API_KEY" {
		t.Fatalf("unexpected env var: %s", deepseek.EnvVar)
	}

	bailian, ok := GetPreset("bailian")
	if !ok || bailian.Kind != "custom" {
		t.Fatalf("unexpected bailian preset: %#v", bailian)
	}
	if bailian.Compat["thinkingFormat"] != "qwen" {
		t.Fatalf("unexpected bailian compat: %#v", bailian.Compat)
	}
	if bailian.BaseURL == "" || bailian.BaseURL[len(bailian.BaseURL)-1] == '/' {
		t.Fatalf("unexpected bailian base url: %s", bailian.BaseURL)
	}

	ollama, ok := GetPreset("ollama")
	if !ok || !ollama.KeyOptional {
		t.Fatalf("unexpected ollama preset: %#v", ollama)
	}
}

func TestEnvVarFor(t *testing.T) {
	if got := EnvVarFor("bailian"); got != "ATEAM_PROVIDER_BAILIAN_KEY" {
		t.Fatalf("unexpected env var: %s", got)
	}
	if got := EnvVarFor("my custom"); got != "ATEAM_PROVIDER_MY_CUSTOM_KEY" {
		t.Fatalf("unexpected env var: %s", got)
	}
	if got := EnvVarFor(""); got != "" {
		t.Fatalf("unexpected empty env var: %s", got)
	}
}

func TestSanitizeKey(t *testing.T) {
	if got := SanitizeKey("My Provider / v2"); got != "my-provider-v2" {
		t.Fatalf("unexpected key: %s", got)
	}
	if got := SanitizeKey("--"); got != "" {
		t.Fatalf("unexpected key: %s", got)
	}
}
