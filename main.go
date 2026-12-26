package main

import (
	"context"
	"embed"
	"log"
	"os"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"overtune/internal/app"
	"overtune/internal/audio"
	darwinmedia "overtune/internal/platform/darwin/media"
	"overtune/internal/playback"
	"overtune/internal/updater"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	application.RegisterEvent[playback.State]("playback:state")
	application.RegisterEvent[audio.AudioLevels]("audio:levels")
	application.RegisterEvent[updater.UpdateStatus]("updater:status")
	application.RegisterEvent[updater.NotificationState]("updater:notification")
	application.RegisterEvent[string]("updater:open")
}

type wailsNativeNotifier struct {
	svc *notifications.NotificationService
}

func (n *wailsNativeNotifier) CheckAuthorization() (bool, error) {
	return n.svc.CheckNotificationAuthorization()
}

func (n *wailsNativeNotifier) RequestAuthorization() (bool, error) {
	return n.svc.RequestNotificationAuthorization()
}

func (n *wailsNativeNotifier) Send(title, subtitle, body, version string) error {
	return n.svc.SendNotification(notifications.NotificationOptions{
		ID:       "overtune-update-" + version,
		Title:    title,
		Subtitle: subtitle,
		Body:     body,
		ThreadID: "overtune-updates",
		Data: map[string]interface{}{
			"kind":    "update",
			"version": version,
		},
	})
}

func main() {
	logger := log.New(os.Stdout, "[overtune] ", log.LstdFlags)
	lifecycle := app.NewLifecycle(logger)

	var wailsApp atomic.Pointer[application.App]

	appService := app.NewService(func(state playback.State) {
		if state.CurrentTrack != nil {
			darwinmedia.UpdateNowPlaying(
				state.CurrentTrack.Title,
				state.CurrentTrack.ArtistName,
				state.CurrentTrack.AlbumTitle,
				state.DurationMs,
				state.PositionMs,
				state.Status == playback.StatusPlaying,
			)
		} else {
			darwinmedia.ClearNowPlaying()
		}
		if a := wailsApp.Load(); a != nil {
			a.Event.Emit("playback:state", state)
		}
	})
	defer appService.Shutdown()

	darwinmedia.RegisterRemoteCommands(darwinmedia.RemoteCallbacks{
		OnPlay:            func() { _ = appService.EnsurePlaying() },
		OnPause:           func() { _ = appService.EnsurePaused() },
		OnTogglePlayPause: func() { _ = appService.TogglePlayPause() },
		OnNext:            func() { _ = appService.NextTrack() },
		OnPrevious:        func() { _ = appService.PreviousTrack() },
		OnWake:            func() { appService.HandleSystemWake() },
	})

	services := []application.Service{
		application.NewService(appService),
	}
	var notifSvc *notifications.NotificationService
	if runtime.GOOS != "android" {
		notifSvc = notifications.New()
		services = append(services, application.NewService(notifSvc))
	}

	createdApp := application.New(application.Options{
		Name:        "Overtune",
		Description: "Premium Desktop Music Player with Flow Intelligent Transitions",
		Services:    services,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})
	wailsApp.Store(createdApp)

	var nativeNotifier updater.NativeNotifier
	if notifSvc != nil {
		notifSvc.OnNotificationResponse(func(res notifications.NotificationResult) {
			if a := wailsApp.Load(); a != nil {
				if win := a.Window.Current(); win != nil {
					win.Show()
					win.Focus()
				}
				ver, _ := res.Response.UserInfo["version"].(string)
				a.Event.Emit("updater:open", ver)
			}
		})
		nativeNotifier = &wailsNativeNotifier{svc: notifSvc}
	}

	appService.SetUpdateNotificationCallbacks(
		func(st updater.UpdateStatus) {
			if a := wailsApp.Load(); a != nil {
				a.Event.Emit("updater:status", st)
			}
		},
		func(ns updater.NotificationState) {
			if a := wailsApp.Load(); a != nil {
				a.Event.Emit("updater:notification", ns)
			}
		},
		nativeNotifier,
		func() {
			createdApp.Quit()
		},
	)

	appService.SetFolderPicker(func() (string, error) {
		return createdApp.Dialog.OpenFile().
			SetTitle("Select Music Folder").
			CanChooseDirectories(true).
			CanChooseFiles(false).
			PromptForSingleSelection()
	})

	menu := createdApp.Menu.New()
	menu.AddRole(application.AppMenu)
	menu.AddRole(application.EditMenu)
	playbackMenu := menu.AddSubmenu("Playback")
	playbackMenu.Add("Play / Pause").SetAccelerator("Space").OnClick(func(_ *application.Context) {
		_ = appService.TogglePlayPause()
	})
	playbackMenu.Add("Next Track").SetAccelerator("CmdOrCtrl+Right").OnClick(func(_ *application.Context) {
		_ = appService.NextTrack()
	})
	playbackMenu.Add("Previous Track").SetAccelerator("CmdOrCtrl+Left").OnClick(func(_ *application.Context) {
		_ = appService.PreviousTrack()
	})
	menu.AddRole(application.WindowMenu)
	createdApp.Menu.Set(menu)

	createdApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "Overtune",
		Width:     1280,
		Height:    800,
		MinWidth:  760,
		MinHeight: 560,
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

	stopMeters := make(chan struct{})
	defer close(stopMeters)
	go func() {
		ticker := time.NewTicker(50 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stopMeters:
				return
			case <-ticker.C:
				if appService.GetPlaybackState().Status == playback.StatusPlaying {
					if a := wailsApp.Load(); a != nil {
						a.Event.Emit("audio:levels", appService.GetAudioLevels())
					}
				}
			}
		}
	}()

	if err := createdApp.Run(); err != nil {
		createdApp.Logger.Error("app run failed", "error", err)
		logger.Fatal(err)
	}
}
