package api

import (
	"context"
	"fmt"
	"strings"
	"time"

	providercfg "github.com/lxqddd/ATeam/internal/providers"
	"github.com/lxqddd/ATeam/internal/store"
)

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

// registerEnvSecrets makes keys handed to a pi process redactable before any
// error from that process can reach a log or the frontend.
func (s *ProviderService) registerEnvSecrets(env map[string]string) {
	for _, value := range env {
		s.redactor.Register(value)
	}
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
