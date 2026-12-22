package main

import (
	"context"
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"overtune/internal/app"
	"overtune/internal/playback"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	application.RegisterEvent[playback.State]("playback:state")
}

func main() {
	logger := log.New(os.Stdout, "[overtune] ", log.LstdFlags)
	lifecycle := app.NewLifecycle(logger)

	var wailsApp *application.App

	appService := app.NewService(func(state playback.State) {
		if wailsApp != nil {
			wailsApp.Event.Emit("playback:state", state)
		}
	})

	wailsApp = application.New(application.Options{
		Name:        "Overtune",
		Description: "Premium Desktop Music Player with Flow Intelligent Transitions",
		Services: []application.Service{
			application.NewService(appService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "Overtune",
		Width:     1280,
		Height:    800,
		MinWidth:  960,
		MinHeight: 620,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 44,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(10, 11, 15),
		URL:              "/",
	})

	lifecycle.OnStartup(context.Background())
	defer lifecycle.OnShutdown()

	if err := wailsApp.Run(); err != nil {
		logger.Fatal(err)
	}
}
