//go:build android

package audio

/*
#include <stdlib.h>

extern int android_audio_play_url(const char *url, const char *headers_json, long long start_at_ms, int start_paused);
extern void android_audio_pause(void);
extern void android_audio_resume(void);
extern void android_audio_stop(void);
extern void android_audio_seek_ms(long long ms);
extern void android_audio_set_volume(float vol);
extern void android_audio_set_muted(int muted);
extern long long android_audio_get_position_ms(void);
extern int android_audio_is_buffering(void);
*/
import "C"

import (
	"encoding/json"
	"errors"
	"sync/atomic"
	"time"
	"unsafe"
)

var (
	globalOnEOF atomic.Pointer[func()]
	globalOnErr atomic.Pointer[func(error)]
)

//export goAndroidAudioOnCompletion
func goAndroidAudioOnCompletion() {
	if ptr := globalOnEOF.Load(); ptr != nil && *ptr != nil {
		fn := *ptr
		go fn()
	}
}

//export goAndroidAudioOnError
func goAndroidAudioOnError(msg *C.char) {
	text := "android playback error"
	if msg != nil {
		text = C.GoString(msg)
		C.free(unsafe.Pointer(msg))
	}
	if ptr := globalOnErr.Load(); ptr != nil && *ptr != nil {
		fn := *ptr
		go fn(errors.New(text))
	}
}

// Player wraps the Android MediaPlayer JNI bridge.
type Player struct{}

// NewPlayer creates a new Android MediaPlayer bridge instance.
func NewPlayer() *Player {
	return &Player{}
}

func (p *Player) SetCallbacks(onEOF func(), onErr func(error)) {
	if onEOF != nil {
		globalOnEOF.Store(&onEOF)
	} else {
		globalOnEOF.Store(nil)
	}
	if onErr != nil {
		globalOnErr.Store(&onErr)
	} else {
		globalOnErr.Store(nil)
	}
}

func (p *Player) Play(source string, headers map[string]string, startAt time.Duration, startPaused bool) error {
	hdrJSON := ""
	if len(headers) > 0 {
		if b, err := json.Marshal(headers); err == nil {
			hdrJSON = string(b)
		}
	}
	cURL := C.CString(source)
	cHdr := C.CString(hdrJSON)
	defer C.free(unsafe.Pointer(cURL))
	defer C.free(unsafe.Pointer(cHdr))

	paused := 0
	if startPaused {
		paused = 1
	}
	if rc := C.android_audio_play_url(cURL, cHdr, C.longlong(startAt.Milliseconds()), C.int(paused)); rc != 0 {
		return errors.New("android audio player not initialized")
	}
	return nil
}

func (p *Player) Pause() error {
	C.android_audio_pause()
	return nil
}

func (p *Player) Resume() error {
	C.android_audio_resume()
	return nil
}

func (p *Player) Stop() error {
	C.android_audio_stop()
	return nil
}

func (p *Player) Seek(pos time.Duration) error {
	C.android_audio_seek_ms(C.longlong(pos.Milliseconds()))
	return nil
}

func (p *Player) SetVolume(v float64) {
	C.android_audio_set_volume(C.float(v))
}

func (p *Player) SetMuted(muted bool) {
	m := 0
	if muted {
		m = 1
	}
	C.android_audio_set_muted(C.int(m))
}

func (p *Player) Position() time.Duration {
	return time.Duration(C.android_audio_get_position_ms()) * time.Millisecond
}

func (p *Player) IsBuffering() bool {
	return C.android_audio_is_buffering() != 0
}

func (p *Player) Close() error {
	C.android_audio_stop()
	return nil
}
