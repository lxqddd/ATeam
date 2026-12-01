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

func TestWriteModelsJSONPreservesUnknownEntries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pi", "models.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	existing := `{
  "providers": {
    "manual": {
      "baseUrl": "https://manual.example/v1",
      "api": "openai-completions",
      "customField": "keep-me",
      "models": [
        {"id": "manual-model", "name": "Manual", "vendorField": 42}
      ]
    },
    "bailian": {
      "baseUrl": "https://old.example/v1",
      "api": "openai-completions",
      "apiKey": "$OLD_KEY",
      "models": [
        {"id": "hand-added", "name": "Hand added"},
        {"id": "qwen-max", "name": "Old Qwen"}
      ]
    }
  }
}`
	if err := os.WriteFile(path, []byte(existing), 0o600); err != nil {
		t.Fatal(err)
	}
	managed := ModelsFile{
		Providers: map[string]ProviderEntry{
			"bailian": {
				BaseURL: "https://new.example/v1",
				API:     "openai-completions",
				APIKey:  "$ATEAM_PROVIDER_BAILIAN_KEY",
				Models:  []ModelEntry{{ID: "qwen-max", Name: "New Qwen"}},
			},
		},
	}
	if err := WriteModelsJSON(path, managed); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Providers map[string]map[string]json.RawMessage `json:"providers"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}

	manual, ok := decoded.Providers["manual"]
	if !ok {
		t.Fatal("manual provider was dropped")
	}
	var customField string
	if err := json.Unmarshal(manual["customField"], &customField); err != nil || customField != "keep-me" {
		t.Fatalf("manual provider unknown field lost: %s (%v)", manual["customField"], err)
	}
	var manualModels []map[string]json.RawMessage
	if err := json.Unmarshal(manual["models"], &manualModels); err != nil {
		t.Fatal(err)
	}
	if len(manualModels) != 1 {
		t.Fatalf("manual models = %d, want 1", len(manualModels))
	}
	var manualID string
	_ = json.Unmarshal(manualModels[0]["id"], &manualID)
	if manualID != "manual-model" {
		t.Fatalf("manual model id = %q", manualID)
	}
	var vendorField int
	if err := json.Unmarshal(manualModels[0]["vendorField"], &vendorField); err != nil || vendorField != 42 {
		t.Fatalf("manual model unknown field lost: %s (%v)", manualModels[0]["vendorField"], err)
	}

	bailian := decoded.Providers["bailian"]
	var baseURL string
	_ = json.Unmarshal(bailian["baseUrl"], &baseURL)
	if baseURL != "https://new.example/v1" {
		t.Fatalf("baseUrl = %q, want managed value", baseURL)
	}
	var apiKey string
	_ = json.Unmarshal(bailian["apiKey"], &apiKey)
	if apiKey != "$ATEAM_PROVIDER_BAILIAN_KEY" {
		t.Fatalf("apiKey = %q, want managed value", apiKey)
	}
	var models []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(bailian["models"], &models); err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, model := range models {
		names[model.ID] = model.Name
	}
	if names["hand-added"] != "Hand added" {
		t.Fatalf("hand-added model was dropped: %#v", names)
	}
	if names["qwen-max"] != "New Qwen" {
		t.Fatalf("managed model was not updated: %#v", names)
	}
}

func TestWriteModelsJSONLeavesTargetOnReadFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models.json")
	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	file := ModelsFile{
		Providers: map[string]ProviderEntry{
			"bailian": {BaseURL: "https://example.com/v1", API: "openai-completions", Models: []ModelEntry{{ID: "qwen-max"}}},
		},
	}
	if err := WriteModelsJSON(path, file); err == nil {
		t.Fatal("expected corrupt models.json to fail the write")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "{broken" {
		t.Fatalf("target file was overwritten: %q", data)
	}
}

func TestWriteModelsJSONReplacesAtomically(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "models.json")
	if err := os.WriteFile(path, []byte(`{"providers":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	file := ModelsFile{
		Providers: map[string]ProviderEntry{
			"bailian": {BaseURL: "https://example.com/v1", API: "openai-completions", Models: []ModelEntry{{ID: "qwen-max"}}},
		},
	}
	if err := WriteModelsJSON(path, file); err != nil {
		t.Fatal(err)
	}
	leftovers, err := filepath.Glob(filepath.Join(dir, "models-*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(leftovers) != 0 {
		t.Fatalf("temporary files left behind: %v", leftovers)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("file mode = %o, want 600", info.Mode().Perm())
	}
}
