package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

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

type ModelInput struct {
	ProviderID      string   `json:"providerId"`
	ModelKey        string   `json:"modelKey"`
	DisplayName     string   `json:"displayName"`
	ContextWindow   int      `json:"contextWindow"`
	MaxTokens       int      `json:"maxTokens"`
	Reasoning       bool     `json:"reasoning"`
	InputModalities []string `json:"inputModalities"`
	CostJSON        string   `json:"costJson"`
	Enabled         bool     `json:"enabled"`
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
	testFn   providerTestFunc
	fetchFn  fetchModelsFunc
}

func NewProviderService(
	repo *store.ProviderRepo,
	settings *store.SettingsRepo,
	secrets secret.ProviderKeys,
	piDir string,
	redactor *app.Redactor,
) *ProviderService {
	return &ProviderService{
		repo: repo, settings: settings, secrets: secrets, piDir: piDir,
		redactor: redactor, testFn: runProviderTest, fetchFn: runFetchModels,
	}
}

func (s *ProviderService) ListProviders() ([]store.Provider, error) {
	return s.repo.ListProviders()
}

func (s *ProviderService) ListModels(providerID string) ([]store.Model, error) {
	return s.repo.ListModels(providerID)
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
			_ = s.secrets.DeleteKey(id, oldProviderKey)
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
	_ = s.secrets.DeleteKey(provider.ID, provider.ProviderKey)
	if err := s.repo.DeleteProvider(id); err != nil {
		return err
	}
	return s.writeConfig()
}

func (s *ProviderService) DeleteModel(id string) error {
	refs, err := s.repo.ReferencingAgentsForModel(id)
	if err != nil {
		return err
	}
	if len(refs) > 0 {
		return fmt.Errorf("model is used by agents: %s", strings.Join(refs, ", "))
	}
	if lead, ok, err := s.settings.Get("leadModelId"); err == nil && ok && lead == id {
		return fmt.Errorf("model is used by the lead agent")
	}
	if err := s.repo.DeleteModel(id); err != nil {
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

func (s *ProviderService) SetModelEnabled(id string, enabled bool) error {
	if err := s.repo.SetModelEnabled(id, enabled); err != nil {
		return err
	}
	return s.writeConfig()
}

func (s *ProviderService) SaveModel(input ModelInput) (store.Model, error) {
	if input.ProviderID == "" || strings.TrimSpace(input.ModelKey) == "" {
		return store.Model{}, fmt.Errorf("provider and model key are required")
	}
	modalities := input.InputModalities
	if len(modalities) == 0 {
		modalities = []string{"text"}
	}
	encodedInput, err := json.Marshal(modalities)
	if err != nil {
		return store.Model{}, err
	}
	model, err := s.repo.UpsertModel(store.Model{
		ProviderID:      input.ProviderID,
		ModelKey:        strings.TrimSpace(input.ModelKey),
		DisplayName:     input.DisplayName,
		ContextWindow:   input.ContextWindow,
		MaxTokens:       input.MaxTokens,
		Reasoning:       input.Reasoning,
		InputModalities: string(encodedInput),
		CostJSON:        input.CostJSON,
		Enabled:         input.Enabled,
		Source:          store.ModelSourceManual,
	})
	if err != nil {
		return store.Model{}, err
	}
	if err := s.writeConfig(); err != nil {
		return store.Model{}, err
	}
	return model, nil
}

func (s *ProviderService) SaveProviderKey(id, apiKey string) error {
	if strings.TrimSpace(apiKey) == "" {
		return fmt.Errorf("api key is empty")
	}
	provider, err := s.repo.GetProvider(id)
	if err != nil {
		return err
	}
	if err := s.secrets.SetKey(provider.ID, provider.ProviderKey, apiKey); err != nil {
		return err
	}
	s.redactor.Register(apiKey)
	if provider.EnvVar == "" {
		provider.EnvVar = providercfg.EnvVarFor(provider.ProviderKey)
		if err := s.repo.UpdateProvider(provider); err != nil {
			return err
		}
	}
	return s.writeConfig()
}

func (s *ProviderService) DeleteProviderKey(id string) error {
	provider, err := s.repo.GetProvider(id)
	if err != nil {
		return err
	}
	if err := s.secrets.DeleteKey(provider.ID, provider.ProviderKey); err != nil {
		return err
	}
	return s.writeConfig()
}

func (s *ProviderService) TestProvider(id string) (ProviderTestResult, error) {
	provider, err := s.repo.GetProvider(id)
	if err != nil {
		return ProviderTestResult{}, err
	}
	models, err := s.repo.ListModels(id)
	if err != nil {
		return ProviderTestResult{}, err
	}
	model, ok := pickTestModel(models)
	if !ok {
		return ProviderTestResult{Model: ""}, ErrNoModel
	}
	if err := s.writeConfig(); err != nil {
		return ProviderTestResult{}, err
	}
	env, err := providercfg.EnvFor([]store.Provider{provider}, s.secrets)
	if err != nil {
		return ProviderTestResult{}, err
	}
	s.registerEnvSecrets(env)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	result, testErr := s.testFn(ctx, provider, model, env, s.piDir)
	if testErr != nil {
		result.Success = false
		result.Model = model.ModelKey
		result.Error = s.redactor.Redact(testErr.Error())
	}
	status := "ok"
	if !result.Success {
		status = "error"
	}
	if err := s.repo.SetProviderTestResult(id, status, model.ModelKey); err != nil {
		return result, err
	}
	return result, nil
}

func (s *ProviderService) FetchModels(id string) ([]store.Model, error) {
	provider, err := s.repo.GetProvider(id)
	if err != nil {
		return nil, err
	}
	if err := s.writeConfig(); err != nil {
		return nil, err
	}
	env, err := providercfg.EnvFor([]store.Provider{provider}, s.secrets)
	if err != nil {
		return nil, err
	}
	s.registerEnvSecrets(env)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	infos, err := s.fetchFn(ctx, provider, env, s.piDir)
	if err != nil {
		return nil, errors.New(s.redactor.Redact(err.Error()))
	}

	existing, err := s.repo.ListModels(id)
	if err != nil {
		return nil, err
	}
	byKey := make(map[string]store.Model, len(existing))
	for _, model := range existing {
		byKey[model.ModelKey] = model
	}

	keys := make([]string, 0, len(infos))
	for _, info := range infos {
		var current *store.Model
		if model, ok := byKey[info.ID]; ok {
			current = &model
		}
		if _, err := s.repo.UpsertModel(mergeFetchedModel(id, current, info)); err != nil {
			return nil, err
		}
		keys = append(keys, info.ID)
	}
	if err := s.repo.DisableMissingFetchedModels(id, keys); err != nil {
		return nil, err
	}
	if err := s.writeConfig(); err != nil {
		return nil, err
	}
	return s.repo.ListModels(id)
}

// mergeFetchedModel applies the pull policy: models only the provider knows
// about join enabled, previously fetched rows refresh their catalog facts but
// keep the user's enabled flag, and manually configured rows are returned
// unchanged. Catalog fields the provider omits never erase stored values.
func mergeFetchedModel(providerID string, existing *store.Model, info ModelInfo) store.Model {
	if existing != nil && existing.Source == store.ModelSourceManual {
		return *existing
	}
	model := store.Model{
		ProviderID:  providerID,
		ModelKey:    info.ID,
		DisplayName: info.ID,
		Reasoning:   info.Reasoning,
		Enabled:     true,
		Source:      store.ModelSourceFetch,
	}
	if existing != nil {
		model.ID = existing.ID
		model.Enabled = existing.Enabled
		model.DisplayName = existing.DisplayName
		model.ContextWindow = existing.ContextWindow
		model.MaxTokens = existing.MaxTokens
		model.InputModalities = existing.InputModalities
		model.CostJSON = existing.CostJSON
	}
	if info.Name != "" {
		model.DisplayName = info.Name
	}
	if info.ContextWindow > 0 {
		model.ContextWindow = info.ContextWindow
	}
	if info.MaxTokens > 0 {
		model.MaxTokens = info.MaxTokens
	}
	if len(info.Input) > 0 {
		encoded, _ := json.Marshal(info.Input)
		model.InputModalities = string(encoded)
	}
	if len(info.Cost) > 0 && string(info.Cost) != "null" {
		model.CostJSON = string(info.Cost)
	}
	return model
}

func (s *ProviderService) RefreshModelsConfig() error {
	return s.writeConfig()
}

// registerEnvSecrets makes keys handed to a pi process redactable before any
// error from that process can reach a log or the frontend.
func (s *ProviderService) registerEnvSecrets(env map[string]string) {
	for _, value := range env {
		s.redactor.Register(value)
	}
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

func pickTestModel(models []store.Model) (store.Model, bool) {
	var first *store.Model
	for i := range models {
		model := models[i]
		if !model.Enabled {
			continue
		}
		label := strings.ToLower(model.ModelKey + " " + model.DisplayName)
		if strings.Contains(label, "deepseek") {
			return model, true
		}
		if first == nil {
			first = &model
		}
	}
	if first == nil {
		return store.Model{}, false
	}
	return *first, true
}
