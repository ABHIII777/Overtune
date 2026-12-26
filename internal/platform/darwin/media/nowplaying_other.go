//go:build !darwin

package media

type RemoteCallbacks struct {
	OnPlay            func()
	OnPause           func()
	OnTogglePlayPause func()
	OnNext            func()
	OnPrevious        func()
	OnWake            func()
}

func RegisterRemoteCommands(_ RemoteCallbacks) {}

func UpdateNowPlaying(_, _, _ string, _, _ int64, _ bool) {}

func ClearNowPlaying() {}
