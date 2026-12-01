package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	providercfg "github.com/lxqddd/ATeam/internal/providers"
	"github.com/lxqddd/ATeam/internal/store"
)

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

func (s *ProviderService) ListModels(providerID string) ([]store.Model, error) {
	return s.repo.ListModels(providerID)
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
