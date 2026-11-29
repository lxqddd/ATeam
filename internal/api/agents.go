package api

import (
	"fmt"
	"strings"

	"github.com/lxqddd/ATeam/internal/media"
	"github.com/lxqddd/ATeam/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type AgentInput struct {
	Name          string `json:"name"`
	AvatarPath    string `json:"avatarPath"`
	Role          string `json:"role"`
	Description   string `json:"description"`
	SystemPrompt  string `json:"systemPrompt"`
	ModelID       string `json:"modelId"`
	ThinkingLevel string `json:"thinkingLevel"`
	ToolsLevel    string `json:"toolsLevel"`
	Enabled       bool   `json:"enabled"`
}

var validThinkingLevels = map[string]bool{
	"off": true, "minimal": true, "low": true, "medium": true,
	"high": true, "xhigh": true, "max": true,
}

var validToolsLevels = map[string]bool{
	"none": true, "readonly": true, "full": true,
}

type AgentService struct {
	agents     *store.AgentRepo
	models     *store.ProviderRepo
	avatarsDir string
	openImage  func() (string, error)
}

func NewAgentService(
	agents *store.AgentRepo,
	models *store.ProviderRepo,
	avatarsDir string,
) *AgentService {
	return &AgentService{
		agents: agents, models: models, avatarsDir: avatarsDir,
		openImage: openAvatarFile,
	}
}

func openAvatarFile() (string, error) {
	app := application.Get()
	if app == nil {
		return "", fmt.Errorf("file dialog is unavailable")
	}
	return app.Dialog.OpenFile().
		AddFilter("Images", "*.png;*.jpg;*.jpeg;*.webp").
		SetTitle("选择头像").
		PromptForSingleSelection()
}

func (s *AgentService) ListAgents() ([]store.Agent, error) {
	return s.agents.ListUserAgents()
}

func (s *AgentService) GetAgent(id string) (store.Agent, error) {
	return s.agents.Get(id)
}

func (s *AgentService) CreateAgent(input AgentInput) (store.Agent, error) {
	agent, err := s.fromInput("", input)
	if err != nil {
		return store.Agent{}, err
	}
	return s.agents.Create(agent)
}

func (s *AgentService) UpdateAgent(id string, input AgentInput) (store.Agent, error) {
	existing, err := s.agents.Get(id)
	if err != nil {
		return store.Agent{}, err
	}
	if existing.IsSystem {
		return store.Agent{}, fmt.Errorf("system agent cannot be modified")
	}
	agent, err := s.fromInput(id, input)
	if err != nil {
		return store.Agent{}, err
	}
	agent.CreatedAt = existing.CreatedAt
	if err := s.agents.Update(agent); err != nil {
		return store.Agent{}, err
	}
	return s.agents.Get(id)
}

func (s *AgentService) DeleteAgent(id string) error {
	agent, err := s.agents.Get(id)
	if err != nil {
		return err
	}
	if agent.IsSystem {
		return fmt.Errorf("system agent cannot be deleted")
	}
	count, err := s.agents.TeamCount(id)
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("agent is a member of %d team(s); remove it first", count)
	}
	return s.agents.Delete(id)
}

func (s *AgentService) DuplicateAgent(id string) (store.Agent, error) {
	agent, err := s.agents.Get(id)
	if err != nil {
		return store.Agent{}, err
	}
	if agent.IsSystem {
		return store.Agent{}, fmt.Errorf("system agent cannot be duplicated")
	}
	copy := agent
	copy.ID = ""
	copy.Name = strings.TrimSpace(agent.Name) + " 副本"
	copy.IsSystem = false
	copy.CreatedAt = ""
	copy.UpdatedAt = ""
	return s.agents.Create(copy)
}

func (s *AgentService) SetAgentEnabled(id string, enabled bool) error {
	agent, err := s.agents.Get(id)
	if err != nil {
		return err
	}
	if agent.IsSystem {
		return fmt.Errorf("system agent cannot be modified")
	}
	return s.agents.SetEnabled(id, enabled)
}

func (s *AgentService) PickAvatar(id string) (store.Agent, error) {
	agent, err := s.agents.Get(id)
	if err != nil {
		return store.Agent{}, err
	}
	if agent.IsSystem {
		return store.Agent{}, fmt.Errorf("system agent cannot be modified")
	}
	path, err := s.openImage()
	if err != nil {
		return store.Agent{}, err
	}
	if strings.TrimSpace(path) == "" {
		return agent, nil
	}
	publicPath, err := media.SaveAvatar(s.avatarsDir, id, path)
	if err != nil {
		return store.Agent{}, err
	}
	agent.AvatarPath = publicPath
	if err := s.agents.Update(agent); err != nil {
		return store.Agent{}, err
	}
	return s.agents.Get(id)
}

func (s *AgentService) ClearAvatar(id string) (store.Agent, error) {
	agent, err := s.agents.Get(id)
	if err != nil {
		return store.Agent{}, err
	}
	if agent.IsSystem {
		return store.Agent{}, fmt.Errorf("system agent cannot be modified")
	}
	if err := media.DeleteAvatar(s.avatarsDir, id); err != nil {
		return store.Agent{}, err
	}
	agent.AvatarPath = ""
	if err := s.agents.Update(agent); err != nil {
		return store.Agent{}, err
	}
	return s.agents.Get(id)
}

func (s *AgentService) fromInput(id string, input AgentInput) (store.Agent, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return store.Agent{}, fmt.Errorf("agent name is required")
	}
	thinking := input.ThinkingLevel
	if thinking == "" {
		thinking = "off"
	}
	if !validThinkingLevels[thinking] {
		return store.Agent{}, fmt.Errorf("invalid thinking level: %s", thinking)
	}
	tools := input.ToolsLevel
	if tools == "" {
		tools = "none"
	}
	if !validToolsLevels[tools] {
		return store.Agent{}, fmt.Errorf("invalid tools level: %s", tools)
	}
	if input.ModelID != "" {
		if err := s.validateModel(input.ModelID); err != nil {
			return store.Agent{}, err
		}
	}
	return store.Agent{
		ID:            id,
		Name:          name,
		AvatarPath:    input.AvatarPath,
		Role:          input.Role,
		Description:   input.Description,
		SystemPrompt:  input.SystemPrompt,
		ModelID:       input.ModelID,
		ThinkingLevel: thinking,
		ToolsLevel:    tools,
		Enabled:       input.Enabled,
	}, nil
}

func (s *AgentService) validateModel(modelID string) error {
	model, err := s.models.GetModel(modelID)
	if err != nil {
		return fmt.Errorf("model not found: %s", modelID)
	}
	if !model.Enabled {
		return fmt.Errorf("model is disabled: %s", model.ModelKey)
	}
	provider, err := s.models.GetProvider(model.ProviderID)
	if err != nil {
		return fmt.Errorf("provider not found for model: %s", model.ModelKey)
	}
	if !provider.Enabled {
		return fmt.Errorf("provider is disabled: %s", provider.Name)
	}
	return nil
}
