package api

import (
	"fmt"
	"os"
	"strings"

	"github.com/lxqddd/ATeam/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type ConversationView struct {
	ID            string `json:"id"`
	TeamID        string `json:"teamId"`
	Title         string `json:"title"`
	WorkspacePath string `json:"workspacePath"`
	Archived      bool   `json:"archived"`
	LastReadSeq   int64  `json:"lastReadSeq"`
	Unread        int    `json:"unread"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
}

type ConversationService struct {
	conversations *store.ConversationRepo
	teams         *store.TeamRepo
	openDirectory func() (string, error)
	emitFn        func(name string, data any)
}

func NewConversationService(
	conversations *store.ConversationRepo,
	teams *store.TeamRepo,
) *ConversationService {
	return &ConversationService{
		conversations: conversations,
		teams:         teams,
		openDirectory: openWorkspaceDirectory,
		emitFn:        emitEvent,
	}
}

// conversationUnreadEvent mirrors chat.UnreadEvent for the payload emitted
// after a read report clears the badge.
type conversationUnreadEvent struct {
	ConversationID string `json:"conversationId"`
	Count          int    `json:"count"`
}

func openWorkspaceDirectory() (string, error) {
	app := application.Get()
	if app == nil {
		return "", fmt.Errorf("directory dialog is unavailable")
	}
	return app.Dialog.OpenFile().
		CanChooseFiles(false).
		CanChooseDirectories(true).
		SetTitle("选择工作目录").
		PromptForSingleSelection()
}

func (s *ConversationService) PickWorkspace() (string, error) {
	return s.openDirectory()
}

func (s *ConversationService) ListConversations(
	includeArchived bool,
) ([]ConversationView, error) {
	rows, err := s.conversations.List(includeArchived)
	if err != nil {
		return nil, err
	}
	views := make([]ConversationView, 0, len(rows))
	for _, conversation := range rows {
		unread, err := s.conversations.UnreadCount(conversation.ID)
		if err != nil {
			return nil, err
		}
		views = append(views, toConversationView(conversation, unread))
	}
	return views, nil
}

func (s *ConversationService) GetConversation(id string) (ConversationView, error) {
	conversation, err := s.conversations.Get(id)
	if err != nil {
		return ConversationView{}, err
	}
	unread, err := s.conversations.UnreadCount(id)
	if err != nil {
		return ConversationView{}, err
	}
	return toConversationView(conversation, unread), nil
}

func (s *ConversationService) CreateConversation(
	teamID, workspacePath string,
) (ConversationView, error) {
	team, err := s.teams.Get(teamID)
	if err != nil {
		return ConversationView{}, fmt.Errorf("team not found: %s", teamID)
	}
	if team.IsSystem {
		return ConversationView{}, fmt.Errorf("system team cannot host conversations")
	}
	if err := validateWorkspace(workspacePath); err != nil {
		return ConversationView{}, err
	}
	conversation, err := s.conversations.Create(teamID, "", workspacePath)
	if err != nil {
		return ConversationView{}, err
	}
	return toConversationView(conversation, 0), nil
}

func (s *ConversationService) RenameConversation(id, title string) error {
	if _, err := s.getUserConversation(id); err != nil {
		return err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return fmt.Errorf("conversation title is required")
	}
	if len([]rune(title)) > 100 {
		return fmt.Errorf("conversation title is too long")
	}
	return s.conversations.Rename(id, title)
}

func (s *ConversationService) DeleteConversation(id string) error {
	if _, err := s.getUserConversation(id); err != nil {
		return err
	}
	return s.conversations.Delete(id)
}

func (s *ConversationService) SetConversationArchived(id string, archived bool) error {
	if _, err := s.getUserConversation(id); err != nil {
		return err
	}
	return s.conversations.SetArchived(id, archived)
}

func (s *ConversationService) UpdateConversationWorkspace(id, path string) error {
	if _, err := s.getUserConversation(id); err != nil {
		return err
	}
	hasMessages, err := s.conversations.HasMessages(id)
	if err != nil {
		return err
	}
	if hasMessages {
		return fmt.Errorf("workspace is locked after the first message")
	}
	if err := validateWorkspace(path); err != nil {
		return err
	}
	return s.conversations.SetWorkspace(id, path)
}

func (s *ConversationService) MarkConversationRead(id string, seq int64) error {
	if _, err := s.getUserConversation(id); err != nil {
		return err
	}
	if err := s.conversations.MarkRead(id, seq); err != nil {
		return err
	}
	if count, err := s.conversations.UnreadCount(id); err == nil && s.emitFn != nil {
		s.emitFn("conversation:unread", conversationUnreadEvent{
			ConversationID: id, Count: count,
		})
	}
	return nil
}

func (s *ConversationService) getUserConversation(id string) (store.Conversation, error) {
	conversation, err := s.conversations.Get(id)
	if err != nil {
		return store.Conversation{}, err
	}
	team, err := s.teams.Get(conversation.TeamID)
	if err != nil {
		return store.Conversation{}, err
	}
	if team.IsSystem {
		return store.Conversation{}, fmt.Errorf("system conversation cannot be modified")
	}
	return conversation, nil
}

func validateWorkspace(path string) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("workspace does not exist: %s", path)
	}
	if !info.IsDir() {
		return fmt.Errorf("workspace is not a directory: %s", path)
	}
	return nil
}

func toConversationView(
	conversation store.Conversation,
	unread int,
) ConversationView {
	return ConversationView{
		ID:            conversation.ID,
		TeamID:        conversation.TeamID,
		Title:         conversation.Title,
		WorkspacePath: conversation.WorkspacePath,
		Archived:      conversation.Archived,
		LastReadSeq:   conversation.LastReadSeq,
		Unread:        unread,
		CreatedAt:     conversation.CreatedAt,
		UpdatedAt:     conversation.UpdatedAt,
	}
}
