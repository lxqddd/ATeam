package api

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/lxqddd/ATeam/internal/store"
)

const (
	defaultBackgroundDim  = 0.35
	defaultBackgroundBlur = 8
)

var validThemes = map[string]bool{
	"system": true, "light": true, "dark": true, "sunset": true,
	"cream": true, "mist": true, "ink": true, "graphite": true,
}

var validLocales = map[string]bool{
	"zh-CN": true,
	"en-US": true,
}

type Settings struct {
	Theme          string  `json:"theme"`
	Locale         string  `json:"locale"`
	BackgroundPath string  `json:"backgroundPath"`
	BackgroundDim  float64 `json:"backgroundDim"`
	BackgroundBlur int     `json:"backgroundBlur"`
	LeadModelID    string  `json:"leadModelId"`
	DataDir        string  `json:"dataDir"`
	Version        string  `json:"version"`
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
	if !validLocales[locale] {
		locale = "zh-CN"
	}
	return Settings{
		Theme:          theme,
		Locale:         locale,
		BackgroundPath: values["backgroundPath"],
		BackgroundDim:  parseBackgroundDim(values["backgroundDim"]),
		BackgroundBlur: parseBackgroundBlur(values["backgroundBlur"]),
		LeadModelID:    values["leadModelId"],
		DataDir:        s.dataDir,
		Version:        "0.1.0",
	}, nil
}

func parseBackgroundDim(value string) float64 {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || parsed < 0 || parsed > 0.8 {
		return defaultBackgroundDim
	}
	return parsed
}

func parseBackgroundBlur(value string) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || parsed < 0 || parsed > 30 {
		return defaultBackgroundBlur
	}
	return parsed
}

func (s *SettingsService) SetTheme(pref string) error {
	if !validThemes[pref] {
		return fmt.Errorf("invalid theme preference: %s", pref)
	}
	return s.repo.Set("theme", pref)
}

func (s *SettingsService) SetLocale(locale string) error {
	if !validLocales[locale] {
		return fmt.Errorf("invalid locale: %s", locale)
	}
	return s.repo.Set("locale", locale)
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
