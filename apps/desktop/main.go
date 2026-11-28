package main

import (
	"embed"
	"log"
	"log/slog"

	"github.com/lxqddd/ATeam/internal/app"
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

	wailsApp := application.New(application.Options{
		Name:        "ATeam",
		Description: "Local-first multi-agent collaboration workspace",
		Logger:      logger,
		LogLevel:    slog.LevelWarn,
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
