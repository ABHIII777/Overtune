# Audio Playback Subsystem

## Pipeline Architecture

```text
Media Source (local file or HTTP(S) URL)
     |
     v
FFmpegDecoder (out-of-process, normalized 48kHz stereo float32 PCM)
     |
     v
RingBuffer (bounded circular PCM buffer, zero-alloc ReadInto)
     |
     v
Mixer (dual-deck DeckA/DeckB gain, master volume, mute, clipping clamp)
     |
     v
OutputDevice (macOS Core Audio AudioQueue / NullOutput for tests)
```

## Real-Time Audio Safety

- **Zero allocations in audio callback:** `CoreAudioOutput` (`internal/platform/darwin/audio`) writes directly into `AudioQueueBufferRef->mAudioData` via `Mixer.RenderInto`, which uses preallocated scratch memory.
- **No network or DB calls on the audio thread:** Decoding and HTTP reconnection run in a background goroutine feeding `RingBuffer`.
- **FFmpeg isolation:** `FFmpegDecoder` spawns `ffmpeg` as a separate process, preserving format support (MP3, FLAC, WAV, AAC, M4A, OGG, Opus, ALAC, WebM) without linking GPL FFmpeg libraries into the Go binary.
- **Underrun & clipping protection:** `RingBuffer.ReadInto` zero-fills partial reads and counts underruns; `Mixer.RenderInto` clamps summed samples to `[-1.0, 1.0]`.
