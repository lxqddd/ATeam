package api

import (
	"fmt"

	"github.com/lxqddd/ATeam/internal/store"
)

var validThemes = map[string]bool{
	"system": true, "light": true, "dark": true, "sunset": true,
	"cream": true, "mist": true, "ink": true, "graphite": true,
}

type Settings struct {
	Theme          string `json:"theme"`
	Locale         string `json:"locale"`
	BackgroundPath string `json:"backgroundPath"`
	LeadModelID    string `json:"leadModelId"`
	DataDir        string `json:"dataDir"`
	Version        string `json:"version"`
}

type SettingsService struct {
	repo    *store.SettingsRepo
	models  *store.ProviderRepo
	dataDir string
}

func NewSettingsService(
	repo *store.SettingsRepo,
	models *store.ProviderRepo,
	dataDir string,
) *SettingsService {
	return &SettingsService{repo: repo, models: models, dataDir: dataDir}
}

func (s *SettingsService) GetSettings() (Settings, error) {
	values, err := s.repo.All()
	if err != nil {
		return Settings{}, err
	}
	theme := values["theme"]
	if !validThemes[theme] {
		theme = "light"
	}
	locale := values["locale"]
	if locale == "" {
		locale = "zh-CN"
	}
	return Settings{
		Theme:          theme,
		Locale:         locale,
		BackgroundPath: values["backgroundPath"],
		LeadModelID:    values["leadModelId"],
		DataDir:        s.dataDir,
		Version:        "0.1.0",
	}, nil
}

func (s *SettingsService) SetTheme(pref string) error {
	if !validThemes[pref] {
		return fmt.Errorf("invalid theme preference: %s", pref)
	}
	return s.repo.Set("theme", pref)
}

func (s *SettingsService) SetLeadModel(modelID string) error {
	if modelID == "" {
		return s.repo.Set("leadModelId", "")
	}
	model, err := s.models.GetModel(modelID)
	if err != nil {
		return fmt.Errorf("lead model not found: %s", modelID)
	}
	if !model.Enabled {
		return fmt.Errorf("lead model is disabled: %s", model.ModelKey)
	}
	provider, err := s.models.GetProvider(model.ProviderID)
	if err != nil {
		return fmt.Errorf("lead model provider not found")
	}
	if !provider.Enabled {
		return fmt.Errorf("lead model provider is disabled: %s", provider.Name)
	}
	return s.repo.Set("leadModelId", modelID)
}
