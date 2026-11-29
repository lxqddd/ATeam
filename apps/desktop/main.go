package main

import (
	"context"
	"embed"
	"log"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/api"
	"github.com/lxqddd/ATeam/internal/app"
	"github.com/lxqddd/ATeam/internal/media"
	"github.com/lxqddd/ATeam/internal/pihost"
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
	logger, closeLog, err := app.NewLogger(dirs.Root)
	if err != nil {
		log.Fatal(err)
	}
	defer closeLog()
	logger.Info("starting ATeam", "dataDir", dirs.Root)

	db, err := store.Open(dirs.DB)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := store.Migrate(db); err != nil {
		log.Fatal(err)
	}
	logger.Info("database ready", "path", dirs.DB)

	messages := store.NewMessageRepo(db)
	if count, err := messages.MarkInterruptedStreaming(); err != nil {
		log.Fatal(err)
	} else if count > 0 {
		logger.Info("marked interrupted messages", "count", count)
	}

	providerRepo := store.NewProviderRepo(db)
	settingsRepo := store.NewSettingsRepo(db)
	secrets := secret.NewStore(filepath.Join(dirs.Root, "secrets.json"))
	providerService := api.NewProviderService(providerRepo, settingsRepo, secrets, dirs.Pi)
	if err := providerService.RefreshModelsConfig(); err != nil {
		log.Fatal(err)
	}
	logger.Info("pi models config ready")
	agentRepo := store.NewAgentRepo(db)
	teamRepo := store.NewTeamRepo(db)
	conversationRepo := store.NewConversationRepo(db)
	agentService := api.NewAgentService(agentRepo, providerRepo, dirs.Avatars)
	teamService := api.NewTeamService(teamRepo, agentRepo)
	conversationService := api.NewConversationService(conversationRepo, teamRepo)

	settings := api.NewSettingsService(settingsRepo, providerRepo, dirs.Root)
	avatars := media.NewHandler("/media/avatars", dirs.Avatars)
	backgrounds := media.NewHandler("/media/backgrounds", dirs.Backgrounds)

	// M0 uses the go-run fake agent; M2 replaces this with the bundled pi runtime.
	chat := api.NewChatService(messages, conversationRepo, "__default__", func(ctx context.Context) (*agent.Runner, func(), error) {
		client, err := pihost.Start(ctx, pihost.Spec{
			Bin:  "go",
			Args: []string{"run", "./cmd/fakepi"},
			Dir:  fakePiDir(),
		})
		if err != nil {
			return nil, nil, err
		}
		return agent.NewRunner(client), func() { _ = client.Close() }, nil
	})

	wailsApp := application.New(application.Options{
		Name:        "ATeam",
		Description: "Local-first multi-agent collaboration workspace",
		Logger:      logger,
		LogLevel:    slog.LevelWarn,
		Services: []application.Service{
			application.NewService(settings),
			application.NewService(providerService),
			application.NewService(agentService),
			application.NewService(teamService),
			application.NewService(conversationService),
			application.NewService(chat),
			application.NewServiceWithOptions(avatars, application.ServiceOptions{
				Route: "/media/avatars",
			}),
			application.NewServiceWithOptions(backgrounds, application.ServiceOptions{
				Route: "/media/backgrounds",
			}),
		},
		Assets: application.AssetOptions{
			Handler:        application.AssetFileServerFS(assets),
			DisableLogging: true,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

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
		log.Fatal(err)
	}
}

func fakePiDir() string {
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	if filepath.Base(wd) == "desktop" && filepath.Base(filepath.Dir(wd)) == "apps" {
		return filepath.Dir(filepath.Dir(wd))
	}
	return wd
}
