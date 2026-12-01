package providers

import (
	"bytes"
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
	existing, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	merged, err := mergeModelsFile(existing, file)
	if err != nil {
		return err
	}
	encoded, err := json.MarshalIndent(merged, "", "  ")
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
	if err := temp.Sync(); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(tempPath, path)
}

type rawModelsFile struct {
	Providers map[string]json.RawMessage `json:"providers"`
}

// mergeModelsFile keeps providers and models that ATeam does not manage so
// hand-edited models.json entries survive a rewrite. Only the providers and
// models produced by BuildModelsFile are replaced.
func mergeModelsFile(existing []byte, managed ModelsFile) (rawModelsFile, error) {
	merged := rawModelsFile{Providers: map[string]json.RawMessage{}}
	if len(bytes.TrimSpace(existing)) > 0 {
		var current rawModelsFile
		if err := json.Unmarshal(existing, &current); err != nil {
			return rawModelsFile{}, fmt.Errorf(
				"read existing models.json: %w", err,
			)
		}
		for key, entry := range current.Providers {
			merged.Providers[key] = entry
		}
	}
	for key, entry := range managed.Providers {
		raw, err := mergeProviderEntry(merged.Providers[key], entry)
		if err != nil {
			return rawModelsFile{}, fmt.Errorf("provider %s: %w", key, err)
		}
		merged.Providers[key] = raw
	}
	return merged, nil
}

func mergeProviderEntry(
	existing json.RawMessage, managed ProviderEntry,
) (json.RawMessage, error) {
	fields := map[string]json.RawMessage{}
	if len(existing) > 0 {
		if err := json.Unmarshal(existing, &fields); err != nil {
			return nil, err
		}
	}
	set := func(name string, value any, keep bool) error {
		if !keep {
			delete(fields, name)
			return nil
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return err
		}
		fields[name] = encoded
		return nil
	}
	if err := set("baseUrl", managed.BaseURL, true); err != nil {
		return nil, err
	}
	if err := set("api", managed.API, true); err != nil {
		return nil, err
	}
	if err := set("apiKey", managed.APIKey, managed.APIKey != ""); err != nil {
		return nil, err
	}
	if err := set("compat", managed.Compat, len(managed.Compat) > 0); err != nil {
		return nil, err
	}
	models, err := mergeModelEntries(fields["models"], managed.Models)
	if err != nil {
		return nil, err
	}
	fields["models"] = models
	return json.Marshal(fields)
}

func mergeModelEntries(
	existing json.RawMessage, managed []ModelEntry,
) (json.RawMessage, error) {
	managedIDs := make(map[string]bool, len(managed))
	managedRaw := make([]json.RawMessage, 0, len(managed))
	for _, entry := range managed {
		encoded, err := json.Marshal(entry)
		if err != nil {
			return nil, err
		}
		managedRaw = append(managedRaw, encoded)
		managedIDs[entry.ID] = true
	}
	merged := make([]json.RawMessage, 0, len(managedRaw))
	if len(existing) > 0 {
		var current []json.RawMessage
		if err := json.Unmarshal(existing, &current); err != nil {
			return nil, err
		}
		for _, raw := range current {
			var head struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(raw, &head); err != nil {
				return nil, err
			}
			if managedIDs[head.ID] {
				continue
			}
			merged = append(merged, raw)
		}
	}
	merged = append(merged, managedRaw...)
	return json.Marshal(merged)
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
