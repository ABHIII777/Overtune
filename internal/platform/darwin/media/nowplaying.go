//go:build darwin

package media

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework MediaPlayer -framework Foundation -framework AppKit
#import <AppKit/AppKit.h>
#import <Foundation/Foundation.h>
#import <MediaPlayer/MediaPlayer.h>

extern void overtuneRemotePlay(void);
extern void overtuneRemotePause(void);
extern void overtuneRemotePlayPause(void);
extern void overtuneRemoteNext(void);
extern void overtuneRemotePrevious(void);
extern void overtuneSystemWillSleep(void);
extern void overtuneSystemDidWake(void);

static void registerOvertuneRemoteCommands(void) {
    MPRemoteCommandCenter *center = [MPRemoteCommandCenter sharedCommandCenter];

    [center.playCommand setEnabled:YES];
    [center.playCommand addTargetWithHandler:^MPRemoteCommandHandlerStatus(MPRemoteCommandEvent *event) {
        overtuneRemotePlay();
        return MPRemoteCommandHandlerStatusSuccess;
    }];

    [center.pauseCommand setEnabled:YES];
    [center.pauseCommand addTargetWithHandler:^MPRemoteCommandHandlerStatus(MPRemoteCommandEvent *event) {
        overtuneRemotePause();
        return MPRemoteCommandHandlerStatusSuccess;
    }];

    [center.togglePlayPauseCommand setEnabled:YES];
    [center.togglePlayPauseCommand addTargetWithHandler:^MPRemoteCommandHandlerStatus(MPRemoteCommandEvent *event) {
        overtuneRemotePlayPause();
        return MPRemoteCommandHandlerStatusSuccess;
    }];

    [center.nextTrackCommand setEnabled:YES];
    [center.nextTrackCommand addTargetWithHandler:^MPRemoteCommandHandlerStatus(MPRemoteCommandEvent *event) {
        overtuneRemoteNext();
        return MPRemoteCommandHandlerStatusSuccess;
    }];

    [center.previousTrackCommand setEnabled:YES];
    [center.previousTrackCommand addTargetWithHandler:^MPRemoteCommandHandlerStatus(MPRemoteCommandEvent *event) {
        overtuneRemotePrevious();
        return MPRemoteCommandHandlerStatusSuccess;
    }];

    NSNotificationCenter *wsCenter = [[NSWorkspace sharedWorkspace] notificationCenter];
    [wsCenter addObserverForName:NSWorkspaceWillSleepNotification
                          object:nil
                           queue:nil
                      usingBlock:^(NSNotification *note) {
                          overtuneSystemWillSleep();
                      }];
    [wsCenter addObserverForName:NSWorkspaceDidWakeNotification
                          object:nil
                           queue:nil
                      usingBlock:^(NSNotification *note) {
                          overtuneSystemDidWake();
                      }];
}

static void updateOvertuneNowPlaying(
    const char *title,
    const char *artist,
    const char *album,
    double durationSec,
    double elapsedSec,
    double rate
) {
    @autoreleasepool {
        NSMutableDictionary *info = [NSMutableDictionary dictionary];
        if (title) info[MPMediaItemPropertyTitle] = [NSString stringWithUTF8String:title];
        if (artist) info[MPMediaItemPropertyArtist] = [NSString stringWithUTF8String:artist];
        if (album) info[MPMediaItemPropertyAlbumTitle] = [NSString stringWithUTF8String:album];
        info[MPMediaItemPropertyPlaybackDuration] = @(durationSec);
        info[MPNowPlayingInfoPropertyElapsedPlaybackTime] = @(elapsedSec);
        info[MPNowPlayingInfoPropertyPlaybackRate] = @(rate);

        [MPNowPlayingInfoCenter defaultCenter].nowPlayingInfo = info;
    }
}

static void clearOvertuneNowPlaying(void) {
    [MPNowPlayingInfoCenter defaultCenter].nowPlayingInfo = nil;
}
*/
import "C"

import (
	"sync"
	"unsafe"
)

type RemoteCallbacks struct {
	OnPlay            func()
	OnPause           func()
	OnTogglePlayPause func()
	OnNext            func()
	OnPrevious        func()
	OnWake            func()
}

var (
	cbMu      sync.RWMutex
	callbacks RemoteCallbacks
	regOnce   sync.Once
)

//export overtuneRemotePlay
func overtuneRemotePlay() {
	cbMu.RLock()
	fn := callbacks.OnPlay
	if fn == nil {
		fn = callbacks.OnTogglePlayPause
	}
	cbMu.RUnlock()
	if fn != nil {
		go fn()
	}
}

//export overtuneRemotePause
func overtuneRemotePause() {
	cbMu.RLock()
	fn := callbacks.OnPause
	if fn == nil {
		fn = callbacks.OnTogglePlayPause
	}
	cbMu.RUnlock()
	if fn != nil {
		go fn()
	}
}

//export overtuneRemotePlayPause
func overtuneRemotePlayPause() {
	cbMu.RLock()
	fn := callbacks.OnTogglePlayPause
	cbMu.RUnlock()
	if fn != nil {
		go fn()
	}
}

//export overtuneRemoteNext
func overtuneRemoteNext() {
	cbMu.RLock()
	fn := callbacks.OnNext
	cbMu.RUnlock()
	if fn != nil {
		go fn()
	}
}

//export overtuneRemotePrevious
func overtuneRemotePrevious() {
	cbMu.RLock()
	fn := callbacks.OnPrevious
	cbMu.RUnlock()
	if fn != nil {
		go fn()
	}
}

//export overtuneSystemWillSleep
func overtuneSystemWillSleep() {
	cbMu.RLock()
	fn := callbacks.OnPause
	cbMu.RUnlock()
	if fn != nil {
		go fn()
	}
}

//export overtuneSystemDidWake
func overtuneSystemDidWake() {
	cbMu.RLock()
	fn := callbacks.OnWake
	cbMu.RUnlock()
	if fn != nil {
		go fn()
	}
}

// RegisterRemoteCommands binds macOS hardware media keys and Control Center controls.
func RegisterRemoteCommands(cb RemoteCallbacks) {
	cbMu.Lock()
	callbacks = cb
	cbMu.Unlock()

	regOnce.Do(func() {
		C.registerOvertuneRemoteCommands()
	})
}

// UpdateNowPlaying publishes track metadata and playback progress to macOS Now Playing.
func UpdateNowPlaying(title, artist, album string, durationMs, positionMs int64, isPlaying bool) {
	cTitle := C.CString(title)
	cArtist := C.CString(artist)
	cAlbum := C.CString(album)
	defer C.free(unsafe.Pointer(cTitle))
	defer C.free(unsafe.Pointer(cArtist))
	defer C.free(unsafe.Pointer(cAlbum))

	rate := 0.0
	if isPlaying {
		rate = 1.0
	}
	C.updateOvertuneNowPlaying(
		cTitle,
		cArtist,
		cAlbum,
		C.double(float64(durationMs)/1000.0),
		C.double(float64(positionMs)/1000.0),
		C.double(rate),
	)
}

// ClearNowPlaying clears the macOS Now Playing widget.
func ClearNowPlaying() {
	C.clearOvertuneNowPlaying()
}
