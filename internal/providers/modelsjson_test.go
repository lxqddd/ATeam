package providers

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lxqddd/ATeam/internal/store"
)

func TestBuildModelsFile(t *testing.T) {
	providers := []store.Provider{
		{
			ID: "p1", Kind: "preset", PresetKey: "deepseek", ProviderKey: "deepseek",
			Name: "DeepSeek", BaseURL: "https://api.deepseek.com",
			APIType: "openai-completions", EnvVar: "DEEPSEEK_API_KEY", Enabled: true,
		},
		{
			ID: "p2", Kind: "custom", PresetKey: "bailian", ProviderKey: "bailian",
			Name: "百炼", BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
			APIType: "openai-completions", CompatJSON: `{"thinkingFormat":"qwen"}`, Enabled: true,
		},
		{
			ID: "p3", Kind: "custom", PresetKey: "ollama", ProviderKey: "ollama",
			Name: "Ollama", BaseURL: "http://localhost:11434/v1",
			APIType: "openai-completions", Enabled: true,
		},
		{
			ID: "p4", Kind: "custom", ProviderKey: "empty",
			Name: "Empty", APIType: "openai-completions", Enabled: true,
		},
	}
	models := map[string][]store.Model{
		"p2": {{
			ID: "m1", ProviderID: "p2", ModelKey: "qwen-max", DisplayName: "Qwen Max",
			ContextWindow: 131072, MaxTokens: 8192, InputModalities: `["text"]`,
			CostJSON: `{"input":1,"tiers":[{"inputTokensAbove":1000,"input":2}]}`,
			Enabled:  true,
		}},
		"p3": {{
			ID: "m2", ProviderID: "p3", ModelKey: "llama3.1:8b", DisplayName: "Llama",
			ContextWindow: 128000, MaxTokens: 4096, InputModalities: `["text"]`, Enabled: true,
		}},
	}

	file, err := BuildModelsFile(providers, models)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := file.Providers["deepseek"]; ok {
		t.Fatal("built-in provider should not be written to models.json")
	}
	if _, ok := file.Providers["empty"]; ok {
		t.Fatal("provider without models should be skipped")
	}

	bailian, ok := file.Providers["bailian"]
	if !ok {
		t.Fatal("missing bailian provider")
	}
	if bailian.APIKey != "$ATEAM_PROVIDER_BAILIAN_KEY" {
		t.Fatalf("unexpected bailian api key: %s", bailian.APIKey)
	}
	if bailian.Compat["thinkingFormat"] != "qwen" {
		t.Fatalf("unexpected compat: %#v", bailian.Compat)
	}
	if len(bailian.Models) != 1 || bailian.Models[0].ID != "qwen-max" {
		t.Fatalf("unexpected models: %#v", bailian.Models)
	}
	if !strings.Contains(string(bailian.Models[0].Cost), "tiers") {
		t.Fatalf("tiered cost not preserved: %s", bailian.Models[0].Cost)
	}

	ollama, ok := file.Providers["ollama"]
	if !ok || ollama.APIKey != "ollama" {
		t.Fatalf("unexpected ollama entry: %#v", ollama)
	}
}

func TestWriteModelsJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pi", "models.json")
	file := ModelsFile{
		Providers: map[string]ProviderEntry{
			"bailian": {BaseURL: "https://example.com/v1", API: "openai-completions", Models: []ModelEntry{{ID: "qwen-max"}}},
		},
	}
	if err := WriteModelsJSON(path, file); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("file mode = %o, want 600", info.Mode().Perm())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var decoded ModelsFile
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if _, ok := decoded.Providers["bailian"]; !ok {
		t.Fatal("missing provider in generated file")
	}
}
