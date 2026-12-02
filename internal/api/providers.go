package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"

	"github.com/lxqddd/ATeam/internal/app"
	providercfg "github.com/lxqddd/ATeam/internal/providers"
	"github.com/lxqddd/ATeam/internal/secret"
	"github.com/lxqddd/ATeam/internal/store"
)

type ProviderInput struct {
	Kind        string `json:"kind"`
	PresetKey   string `json:"presetKey"`
	ProviderKey string `json:"providerKey"`
	Name        string `json:"name"`
	BaseURL     string `json:"baseUrl"`
	APIType     string `json:"apiType"`
	EnvVar      string `json:"envVar"`
	CompatJSON  string `json:"compatJson"`
	Enabled     bool   `json:"enabled"`
}

type providerTestFunc func(
	ctx context.Context, provider store.Provider, model store.Model,
	env map[string]string, piDir string,
) (ProviderTestResult, error)

type fetchModelsFunc func(
	ctx context.Context, provider store.Provider,
	env map[string]string, piDir string,
) ([]ModelInfo, error)

type ProviderService struct {
	repo     *store.ProviderRepo
	settings *store.SettingsRepo
	secrets  secret.ProviderKeys
	piDir    string
	redactor *app.Redactor
	logger   *slog.Logger
	testFn   providerTestFunc
	fetchFn  fetchModelsFunc
}

func NewProviderService(
	repo *store.ProviderRepo,
	settings *store.SettingsRepo,
	secrets secret.ProviderKeys,
	piDir string,
	redactor *app.Redactor,
	logger *slog.Logger,
) *ProviderService {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &ProviderService{
		repo: repo, settings: settings, secrets: secrets, piDir: piDir,
		redactor: redactor, logger: logger,
		testFn: runProviderTest, fetchFn: runFetchModels,
	}
}

func (s *ProviderService) ListProviders() ([]store.Provider, error) {
	return s.repo.ListProviders()
}

func (s *ProviderService) AddPreset(presetKey string) (store.Provider, error) {
	preset, ok := providercfg.GetPreset(presetKey)
	if !ok {
		return store.Provider{}, fmt.Errorf("unknown provider preset: %s", presetKey)
	}
	if preset.Key == "custom" {
		return store.Provider{}, fmt.Errorf("custom provider requires explicit fields")
	}
	compatJSON := "{}"
	if len(preset.Compat) > 0 {
		encoded, err := json.Marshal(preset.Compat)
		if err != nil {
			return store.Provider{}, err
		}
		compatJSON = string(encoded)
	}
	providerKey := preset.ProviderKey
	if providerKey == "" {
		providerKey = providercfg.SanitizeKey(preset.Name)
	}
	envVar := preset.EnvVar
	if envVar == "" {
		envVar = providercfg.EnvVarFor(providerKey)
	}
	provider, err := s.repo.CreateProvider(store.Provider{
		Kind:        preset.Kind,
		PresetKey:   preset.Key,
		ProviderKey: providerKey,
		Name:        preset.Name,
		BaseURL:     preset.BaseURL,
		APIType:     preset.APIType,
		EnvVar:      envVar,
		CompatJSON:  compatJSON,
		Enabled:     true,
	})
	if err != nil {
		return store.Provider{}, err
	}
	if err := s.writeConfig(); err != nil {
		return store.Provider{}, err
	}
	return provider, nil
}

func (s *ProviderService) CreateProvider(input ProviderInput) (store.Provider, error) {
	if input.Name == "" {
		return store.Provider{}, fmt.Errorf("provider name is required")
	}
	if input.PresetKey != "" {
		if preset, ok := providercfg.GetPreset(input.PresetKey); ok {
			if input.Kind == "" {
				input.Kind = preset.Kind
			}
			if input.ProviderKey == "" {
				input.ProviderKey = preset.ProviderKey
			}
			if input.BaseURL == "" {
				input.BaseURL = preset.BaseURL
			}
			if input.APIType == "" {
				input.APIType = preset.APIType
			}
			if input.EnvVar == "" {
				input.EnvVar = preset.EnvVar
			}
			if input.CompatJSON == "" && len(preset.Compat) > 0 {
				encoded, _ := json.Marshal(preset.Compat)
				input.CompatJSON = string(encoded)
			}
		}
	}
	if input.Kind == "" {
		input.Kind = "custom"
	}
	if input.APIType == "" {
		input.APIType = "openai-completions"
	}
	if input.ProviderKey == "" {
		input.ProviderKey = providercfg.SanitizeKey(input.Name)
	}
	if input.ProviderKey == "" {
		return store.Provider{}, fmt.Errorf("provider key is required")
	}
	if input.EnvVar == "" {
		input.EnvVar = providercfg.EnvVarFor(input.ProviderKey)
	}
	if input.CompatJSON == "" {
		input.CompatJSON = "{}"
	}
	presetKey := input.PresetKey
	if presetKey == "custom" {
		presetKey = ""
	}
	provider, err := s.repo.CreateProvider(store.Provider{
		Kind:        input.Kind,
		PresetKey:   presetKey,
		ProviderKey: input.ProviderKey,
		Name:        input.Name,
		BaseURL:     input.BaseURL,
		APIType:     input.APIType,
		EnvVar:      input.EnvVar,
		CompatJSON:  input.CompatJSON,
		Enabled:     true,
	})
	if err != nil {
		return store.Provider{}, err
	}
	if err := s.writeConfig(); err != nil {
		return store.Provider{}, err
	}
	return provider, nil
}

func (s *ProviderService) UpdateProvider(id string, input ProviderInput) (store.Provider, error) {
	provider, err := s.repo.GetProvider(id)
	if err != nil {
		return store.Provider{}, err
	}
	oldProviderKey := provider.ProviderKey
	if input.Name != "" {
		provider.Name = input.Name
	}
	if input.Kind != "" {
		provider.Kind = input.Kind
	}
	if input.ProviderKey != "" {
		provider.ProviderKey = input.ProviderKey
	}
	if input.BaseURL != "" {
		provider.BaseURL = input.BaseURL
	}
	if input.APIType != "" {
		provider.APIType = input.APIType
	}
	if input.EnvVar != "" {
		provider.EnvVar = input.EnvVar
	}
	if input.CompatJSON != "" {
		provider.CompatJSON = input.CompatJSON
	}
	provider.Enabled = input.Enabled
	if err := s.repo.UpdateProvider(provider); err != nil {
		return store.Provider{}, err
	}
	if oldProviderKey != "" && oldProviderKey != provider.ProviderKey {
		if key, err := s.secrets.GetKey(id, oldProviderKey); err == nil {
			if err := s.secrets.SetKey(id, provider.ProviderKey, key); err != nil {
				return store.Provider{}, err
			}
			s.redactor.Register(key)
			if err := s.secrets.DeleteKey(id, oldProviderKey); err != nil {
				s.logger.Warn(
					"failed to delete old provider key",
					"providerId", id, "error", err,
				)
			}
		}
	}
	if err := s.writeConfig(); err != nil {
		return store.Provider{}, err
	}
	return provider, nil
}

func (s *ProviderService) DeleteProvider(id string) error {
	refs, err := s.repo.ReferencingAgents(id)
	if err != nil {
		return err
	}
	if len(refs) > 0 {
		return fmt.Errorf("provider is used by agents: %s", strings.Join(refs, ", "))
	}
	lead, err := s.repo.LeadModelUsesProvider(id)
	if err != nil {
		return err
	}
	if lead {
		return fmt.Errorf("provider is used by the lead agent model")
	}
	provider, err := s.repo.GetProvider(id)
	if err != nil {
		return err
	}
	if err := s.secrets.DeleteKey(provider.ID, provider.ProviderKey); err != nil {
		s.logger.Warn(
			"failed to delete provider key",
			"providerId", provider.ID, "error", err,
		)
	}
	if err := s.repo.DeleteProvider(id); err != nil {
		return err
	}
	return s.writeConfig()
}

func (s *ProviderService) SetProviderEnabled(id string, enabled bool) error {
	provider, err := s.repo.GetProvider(id)
	if err != nil {
		return err
	}
	provider.Enabled = enabled
	if err := s.repo.UpdateProvider(provider); err != nil {
		return err
	}
	return s.writeConfig()
}

func (s *ProviderService) RefreshModelsConfig() error {
	return s.writeConfig()
}

func (s *ProviderService) writeConfig() error {
	providerRows, err := s.repo.ListProviders()
	if err != nil {
		return err
	}
	modelsByProvider := map[string][]store.Model{}
	for _, provider := range providerRows {
		models, err := s.repo.ListModels(provider.ID)
		if err != nil {
			return err
		}
		modelsByProvider[provider.ID] = models
	}
	file, err := providercfg.BuildModelsFile(providerRows, modelsByProvider)
	if err != nil {
		return err
	}
	return providercfg.WriteModelsJSON(filepath.Join(s.piDir, "models.json"), file)
}
