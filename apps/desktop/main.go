package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/api"
	"github.com/lxqddd/ATeam/internal/app"
	"github.com/lxqddd/ATeam/internal/chat"
	"github.com/lxqddd/ATeam/internal/media"
	"github.com/lxqddd/ATeam/internal/piruntime"
	"github.com/lxqddd/ATeam/internal/secret"
	"github.com/lxqddd/ATeam/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	dirs, err := app.EnsureDirs()
	if err != nil {
		log.Fatal(err)
	}
	logger, redactor, closeLog, err := app.NewLogger(dirs.Root)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = closeLog() }()
	fatal := func(err error) {
		log.Fatal(redactor.Redact(err.Error()))
	}
	logger.Info("starting ATeam", "dataDir", dirs.Root)

	if os.Getenv("ATEAM_CHECK_PI") == "1" {
		version, err := piruntime.PiVersion()
		if err != nil {
			fatal(err)
		}
		fmt.Println(version)
		return
	}

	var wailsApp *application.App
	wailsApp = application.New(application.Options{
		Name:        "ATeam",
		Description: "Local-first multi-agent collaboration workspace",
		Logger:      logger,
		LogLevel:    slog.LevelWarn,
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.lxqddd.ateam",
			ExitCode: 0,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if wailsApp == nil {
					return
				}
				application.InvokeAsync(func() {
					if window := wailsApp.Window.Current(); window != nil {
						window.Show()
						window.Focus()
						return
					}
					wailsApp.Show()
				})
			},
		},
		Assets: application.AssetOptions{
			Handler:        application.AssetFileServerFS(assets),
			Middleware:     app.RendererMiddleware(),
			DisableLogging: true,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	db, err := store.Open(dirs.DB)
	if err != nil {
		fatal(err)
	}
	defer db.Close()
	if err := store.Migrate(db); err != nil {
		fatal(err)
	}
	logger.Info("database ready", "path", dirs.DB)

	messages := store.NewMessageRepo(db)
	if count, err := messages.MarkInterruptedStreaming(); err != nil {
		fatal(err)
	} else if count > 0 {
		logger.Info("marked interrupted messages", "count", count)
	}

	providerRepo := store.NewProviderRepo(db)
	settingsRepo := store.NewSettingsRepo(db)
	secrets := secret.NewStore(
		filepath.Join(dirs.Root, "auth.json"),
		filepath.Join(dirs.Root, "secrets.json"),
	)
	if keys, err := secrets.ListKeys(); err != nil {
		logger.Warn("failed to load provider keys for redaction", "error", err)
	} else {
		redactor.RegisterAll(keys)
	}
	providerService := api.NewProviderService(
		providerRepo, settingsRepo, secrets, dirs.Pi, redactor, logger,
	)
	if err := providerService.RefreshModelsConfig(); err != nil {
		fatal(err)
	}
	logger.Info("pi models config ready")
	agentRepo := store.NewAgentRepo(db)
	teamRepo := store.NewTeamRepo(db)
	conversationRepo := store.NewConversationRepo(db)
	agentService := api.NewAgentService(agentRepo, providerRepo, dirs.Avatars)
	teamService := api.NewTeamService(teamRepo, agentRepo, conversationRepo)
	conversationService := api.NewConversationService(conversationRepo, teamRepo)

	settings := api.NewSettingsService(settingsRepo, providerRepo, dirs.Root)
	backgroundsService := api.NewBackgroundService(settingsRepo, dirs.Backgrounds)
	dataService := api.NewDataService(dirs, db, redactor)
	avatars := media.NewHandler("/media/avatars", dirs.Avatars)
	backgrounds := media.NewHandler("/media/backgrounds", dirs.Backgrounds)

	sessionState := store.NewSessionStateRepo(db)
	toolLogs := store.NewToolLogRepo(db)
	toolService := api.NewToolService(toolLogs)
	usageRepo := store.NewUsageRepo(db)
	usageService := api.NewUsageService(usageRepo)
	piRuntime := piruntime.NewPiRuntime(
		dirs, agentRepo, providerRepo, conversationRepo, sessionState,
		settingsRepo, secrets, logger,
	)
	defer piRuntime.Close()
	responder := func(conversationID string) (string, error) {
		conversation, err := conversationRepo.Get(conversationID)
		if err != nil {
			return "", err
		}
		team, err := teamRepo.Get(conversation.TeamID)
		if err != nil {
			return "", err
		}
		for _, memberID := range team.MemberIDs {
			member, err := agentRepo.Get(memberID)
			if err == nil && member.Enabled && member.ModelID != "" {
				return memberID, nil
			}
		}
		if lead, ok, err := settingsRepo.Get("leadModelId"); err == nil && ok && lead != "" {
			return "__lead__", nil
		}
		return "", fmt.Errorf("no agent or lead model configured")
	}
	membersFor := func(conversationID string) ([]store.Agent, error) {
		conversation, err := conversationRepo.Get(conversationID)
		if err != nil {
			return nil, err
		}
		team, err := teamRepo.Get(conversation.TeamID)
		if err != nil {
			return nil, err
		}
		members := make([]store.Agent, 0, len(team.MemberIDs)+1)
		if lead, err := agentRepo.Get("__lead__"); err == nil {
			members = append(members, lead)
		}
		for _, memberID := range team.MemberIDs {
			if member, err := agentRepo.Get(memberID); err == nil {
				members = append(members, member)
			}
		}
		return members, nil
	}
	chatService := chat.NewChatService(chat.ChatOptions{
		Messages:          messages,
		Conversations:     conversationRepo,
		ConversationID:    "__default__",
		Responder:         responder,
		NewRunner:         piRuntime.Runner,
		Members:           membersFor,
		Router:            piRuntime.Route,
		Cursor:            sessionState.Cursor,
		Advance:           sessionState.SetCursor,
		ResetSession:      piRuntime.ResetSession,
		ToolsConfirmed:    sessionState.ToolsConfirmed,
		SetToolsConfirmed: sessionState.SetToolsConfirmed,
		RecordToolLogs:    toolLogs.CreateMany,
		Logger:            logger,
		SessionStats: func(
			ctx context.Context, runner *agent.Runner,
		) (*agent.SessionStats, error) {
			return runner.Stats(ctx)
		},
		RecordAgentUsage: func(
			conversationID, agentID string, stats agent.SessionStats,
		) error {
			usage := store.AgentUsage{
				ConversationID:   conversationID,
				AgentID:          agentID,
				InputTokens:      stats.Tokens.Input,
				OutputTokens:     stats.Tokens.Output,
				CacheReadTokens:  stats.Tokens.CacheRead,
				CacheWriteTokens: stats.Tokens.CacheWrite,
				TotalTokens:      stats.Tokens.Total,
				Cost:             stats.Cost,
			}
			if stats.ContextUsage != nil {
				usage.ContextTokens = stats.ContextUsage.Tokens
				usage.ContextWindow = stats.ContextUsage.ContextWindow
				usage.ContextPercent = stats.ContextUsage.Percent
			}
			return usageRepo.Upsert(usage)
		},
	})

	// Queued messages live only in memory, so a pending user message at startup
	// lost its queue when the previous process exited; reopen it for resend.
	if count, err := chatService.RecoverPendingMessages(); err != nil {
		logger.Warn("failed to recover queued messages", "error", err)
	} else if count > 0 {
		logger.Info("marked queued messages as failed", "count", count)
	}

	for _, service := range []application.Service{
		application.NewService(settings),
		application.NewService(backgroundsService),
		application.NewService(dataService),
		application.NewService(providerService),
		application.NewService(agentService),
		application.NewService(teamService),
		application.NewService(conversationService),
		application.NewService(chatService),
		application.NewService(toolService),
		application.NewService(usageService),
		application.NewServiceWithOptions(avatars, application.ServiceOptions{
			Route: "/media/avatars",
		}),
		application.NewServiceWithOptions(backgrounds, application.ServiceOptions{
			Route: "/media/backgrounds",
		}),
	} {
		wailsApp.RegisterService(service)
	}

	wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "ATeam",
		Width:  1440,
		Height: 900,
		URL:    "/",
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 44,
			TitleBar:                application.MacTitleBarHiddenInset,
			Backdrop:                application.MacBackdropTranslucent,
		},
	})

	if err := wailsApp.Run(); err != nil {
		fatal(err)
	}
}
