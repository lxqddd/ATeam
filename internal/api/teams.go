package api

import (
	"fmt"
	"strings"

	"github.com/lxqddd/ATeam/internal/store"
)

type TeamInput struct {
	Name      string   `json:"name"`
	MemberIDs []string `json:"memberIds"`
}

type TeamService struct {
	teams  *store.TeamRepo
	agents *store.AgentRepo
}

func NewTeamService(teams *store.TeamRepo, agents *store.AgentRepo) *TeamService {
	return &TeamService{teams: teams, agents: agents}
}

func (s *TeamService) ListTeams() ([]store.Team, error) {
	return s.teams.List()
}

func (s *TeamService) GetTeam(id string) (store.Team, error) {
	return s.teams.Get(id)
}

func (s *TeamService) CreateTeam(input TeamInput) (store.Team, error) {
	name, members, err := s.normalizeInput(input)
	if err != nil {
		return store.Team{}, err
	}
	return s.teams.Create(store.Team{Name: name, MemberIDs: members})
}

func (s *TeamService) UpdateTeam(id string, input TeamInput) (store.Team, error) {
	existing, err := s.teams.Get(id)
	if err != nil {
		return store.Team{}, err
	}
	if existing.IsSystem {
		return store.Team{}, fmt.Errorf("system team cannot be modified")
	}
	name, members, err := s.normalizeInput(input)
	if err != nil {
		return store.Team{}, err
	}
	team := store.Team{ID: id, Name: name, MemberIDs: members}
	if err := s.teams.Update(team); err != nil {
		return store.Team{}, err
	}
	return s.teams.Get(id)
}

func (s *TeamService) DeleteTeam(id string) error {
	existing, err := s.teams.Get(id)
	if err != nil {
		return err
	}
	if existing.IsSystem {
		return fmt.Errorf("system team cannot be deleted")
	}
	return s.teams.Delete(id)
}

func (s *TeamService) normalizeInput(input TeamInput) (string, []string, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return "", nil, fmt.Errorf("team name is required")
	}
	seen := map[string]bool{}
	members := make([]string, 0, len(input.MemberIDs))
	for _, id := range input.MemberIDs {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		agent, err := s.agents.Get(id)
		if err != nil {
			return "", nil, fmt.Errorf("agent not found: %s", id)
		}
		if agent.IsSystem {
			return "", nil, fmt.Errorf("system agent cannot join a team")
		}
		if !agent.Enabled {
			return "", nil, fmt.Errorf("agent is disabled: %s", agent.Name)
		}
		members = append(members, id)
	}
	if len(members) == 0 {
		return "", nil, fmt.Errorf("team needs at least one member")
	}
	if len(members) > 8 {
		return "", nil, fmt.Errorf("team supports at most 8 members")
	}
	return name, members, nil
}
