package main

import (
	"embed"
	"log"
	"log/slog"

	"github.com/lxqddd/ATeam/internal/api"
	"github.com/lxqddd/ATeam/internal/app"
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

	settings := api.NewSettingsService(store.NewSettingsRepo(db), dirs.Root)

	wailsApp := application.New(application.Options{
		Name:        "ATeam",
		Description: "Local-first multi-agent collaboration workspace",
		Logger:      logger,
		LogLevel:    slog.LevelWarn,
		Services: []application.Service{
			application.NewService(settings),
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
