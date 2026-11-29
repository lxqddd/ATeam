package providers

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/lxqddd/ATeam/internal/store"
)

type ModelEntry struct {
	ID            string          `json:"id"`
	Name          string          `json:"name,omitempty"`
	Reasoning     bool            `json:"reasoning,omitempty"`
	Input         []string        `json:"input,omitempty"`
	ContextWindow int             `json:"contextWindow,omitempty"`
	MaxTokens     int             `json:"maxTokens,omitempty"`
	Cost          json.RawMessage `json:"cost,omitempty"`
}

type ProviderEntry struct {
	BaseURL string         `json:"baseUrl"`
	API     string         `json:"api"`
	APIKey  string         `json:"apiKey,omitempty"`
	Compat  map[string]any `json:"compat,omitempty"`
	Models  []ModelEntry   `json:"models"`
}

type ModelsFile struct {
	Providers map[string]ProviderEntry `json:"providers"`
}

func BuildModelsFile(
	providerRows []store.Provider,
	modelsByProvider map[string][]store.Model,
) (ModelsFile, error) {
	file := ModelsFile{Providers: map[string]ProviderEntry{}}
	for _, provider := range providerRows {
		if provider.Kind != "custom" || provider.ProviderKey == "" || !provider.Enabled {
			continue
		}
		rows := modelsByProvider[provider.ID]
		entries := make([]ModelEntry, 0, len(rows))
		for _, model := range rows {
			if !model.Enabled {
				continue
			}
			entry, err := toModelEntry(model)
			if err != nil {
				return ModelsFile{}, fmt.Errorf("model %s: %w", model.ModelKey, err)
			}
			entries = append(entries, entry)
		}
		if len(entries) == 0 {
			continue
		}

		apiKey := ""
		switch {
		case provider.EnvVar != "":
			apiKey = "$" + provider.EnvVar
		case EnvVarFor(provider.ProviderKey) != "":
			apiKey = "$" + EnvVarFor(provider.ProviderKey)
		}
		if provider.PresetKey == "ollama" {
			apiKey = "ollama"
		}

		compat := map[string]any{}
		if provider.CompatJSON != "" && provider.CompatJSON != "{}" {
			if err := json.Unmarshal([]byte(provider.CompatJSON), &compat); err != nil {
				return ModelsFile{}, fmt.Errorf("provider %s compat: %w", provider.Name, err)
			}
		}

		file.Providers[provider.ProviderKey] = ProviderEntry{
			BaseURL: provider.BaseURL,
			API:     provider.APIType,
			APIKey:  apiKey,
			Compat:  compat,
			Models:  entries,
		}
	}
	return file, nil
}

func WriteModelsJSON(path string, file ModelsFile) error {
	encoded, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, "models-*.json")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)

	if err := temp.Chmod(0o600); err != nil {
		temp.Close()
		return err
	}
	if _, err := temp.Write(encoded); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(tempPath, path)
}

func toModelEntry(model store.Model) (ModelEntry, error) {
	entry := ModelEntry{
		ID:            model.ModelKey,
		Name:          model.DisplayName,
		Reasoning:     model.Reasoning,
		ContextWindow: model.ContextWindow,
		MaxTokens:     model.MaxTokens,
	}
	if model.InputModalities != "" {
		if err := json.Unmarshal([]byte(model.InputModalities), &entry.Input); err != nil {
			return ModelEntry{}, err
		}
	}
	if model.CostJSON != "" && model.CostJSON != "{}" {
		if !json.Valid([]byte(model.CostJSON)) {
			return ModelEntry{}, fmt.Errorf("invalid cost JSON")
		}
		entry.Cost = json.RawMessage(model.CostJSON)
	}
	return entry, nil
}
