package api

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/lxqddd/ATeam/internal/media"
	"github.com/lxqddd/ATeam/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const backgroundURLPrefix = "/media/backgrounds/"

var presetBackgrounds = map[string]bool{
	"/backgrounds/preset-sunset.svg": true,
	"/backgrounds/preset-mist.svg":   true,
	"/backgrounds/preset-ink.svg":    true,
}

type BackgroundState struct {
	Path string  `json:"path"`
	Dim  float64 `json:"dim"`
	Blur int     `json:"blur"`
}

type BackgroundService struct {
	settings  *store.SettingsRepo
	dir       string
	openImage func() (string, error)
}

func NewBackgroundService(
	settings *store.SettingsRepo,
	backgroundsDir string,
) *BackgroundService {
	return &BackgroundService{
		settings:  settings,
		dir:       backgroundsDir,
		openImage: openBackgroundFile,
	}
}

func openBackgroundFile() (string, error) {
	app := application.Get()
	if app == nil {
		return "", fmt.Errorf("file dialog is unavailable")
	}
	return app.Dialog.OpenFile().
		AddFilter("Images", "*.png;*.jpg;*.jpeg;*.webp;*.gif").
		SetTitle("选择背景图片").
		PromptForSingleSelection()
}

func (s *BackgroundService) GetBackground() (BackgroundState, error) {
	return s.current()
}

func (s *BackgroundService) PickBackground() (BackgroundState, error) {
	source, err := s.openImage()
	if err != nil {
		return BackgroundState{}, err
	}
	if strings.TrimSpace(source) == "" {
		return s.current()
	}
	filename, err := media.SaveBackground(s.dir, source)
	if err != nil {
		return BackgroundState{}, err
	}
	old, _, _ := s.settings.Get("backgroundPath")
	if err := s.settings.Set("backgroundPath", backgroundURLPrefix+filename); err != nil {
		_ = media.DeleteBackground(s.dir, filename)
		return BackgroundState{}, err
	}
	s.removeCustom(old)
	return s.current()
}

func (s *BackgroundService) SetPreset(path string) (BackgroundState, error) {
	path = strings.TrimSpace(path)
	if !presetBackgrounds[path] {
		return BackgroundState{}, fmt.Errorf("unknown background preset: %s", path)
	}
	old, _, _ := s.settings.Get("backgroundPath")
	if err := s.settings.Set("backgroundPath", path); err != nil {
		return BackgroundState{}, err
	}
	s.removeCustom(old)
	return s.current()
}

func (s *BackgroundService) ClearBackground() (BackgroundState, error) {
	old, _, _ := s.settings.Get("backgroundPath")
	if err := s.settings.Set("backgroundPath", ""); err != nil {
		return BackgroundState{}, err
	}
	s.removeCustom(old)
	return s.current()
}

func (s *BackgroundService) SetBackgroundStyle(
	dim float64, blur int,
) (BackgroundState, error) {
	if dim < 0 || dim > 0.8 {
		return BackgroundState{}, fmt.Errorf("background dim must be between 0 and 0.8")
	}
	if blur < 0 || blur > 30 {
		return BackgroundState{}, fmt.Errorf("background blur must be between 0 and 30")
	}
	if err := s.settings.Set("backgroundDim", fmt.Sprintf("%.2f", dim)); err != nil {
		return BackgroundState{}, err
	}
	if err := s.settings.Set("backgroundBlur", fmt.Sprintf("%d", blur)); err != nil {
		return BackgroundState{}, err
	}
	return s.current()
}

func (s *BackgroundService) current() (BackgroundState, error) {
	values, err := s.settings.All()
	if err != nil {
		return BackgroundState{}, err
	}
	return BackgroundState{
		Path: values["backgroundPath"],
		Dim:  parseBackgroundDim(values["backgroundDim"]),
		Blur: parseBackgroundBlur(values["backgroundBlur"]),
	}, nil
}

func (s *BackgroundService) removeCustom(path string) {
	if !strings.HasPrefix(path, backgroundURLPrefix) {
		return
	}
	filename := strings.TrimPrefix(path, backgroundURLPrefix)
	if filename == "" || filename != filepath.Base(filename) {
		return
	}
	_ = media.DeleteBackground(s.dir, filename)
}
