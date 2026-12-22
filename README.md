# Overtune

A macOS-first desktop music player built with **Wails 3**, **Go**, **React + TypeScript**, **SQLite**, and a **Kotlin/JVM** streaming adapter — featuring **Flow**, an intelligent beat-matched and harmonic transition engine.

---

## Features

- **Native macOS Desktop Experience:** Wails 3 `HiddenInset` translucent window, native application menu bar, `MediaPlayer.framework` Control Center / Now Playing integration, hardware media key support, and macOS Keychain credential storage.
- **Dedicated Audio Engine:** Out-of-process `ffmpeg` PCM decoding (48 kHz stereo `float32`), bounded circular PCM ring buffers, dual-deck mixer with clipping protection, and native Core Audio (`AudioToolbox.framework`) output with zero heap allocations on the audio callback thread.
- **Flow — Intelligent Transitions:** PCM analyzer (BPM onset autocorrelation, LUFS loudness, energy, intro/outro silence detection, beat grid), Camelot wheel harmonic + BPM compatibility planner, and equal-power dual-deck crossfade automation with safe gapless/crossfade fallbacks.
- **Persistent Music Library:** Pure-Go SQLite (`modernc.org/sqlite`) with embedded versioned migrations, local folder scanning (`ffprobe`) for MP3, FLAC, WAV, AAC, M4A, OGG, Opus, and ALAC, playlists, liked songs, listening history, and disk-backed artwork caching.
- **Synchronized Lyrics:** LRC timestamp parser, SQLite `lyrics_cache`, and sidecar `.lrc` file support.
- **Isolated Streaming Adapter:** Independent Kotlin/JVM JSON-RPC 2.0 stdio adapter (`streaming-adapter/`) for YouTube Music InnerTube catalog and stream resolution without linking GPL-3.0 code into the Go binary.
- **Refined Dark-First UI:** React 18, TypeScript, Tailwind CSS v4, Zustand, TanStack Query, Framer Motion, and Lucide icons with Dark, Light, and System themes.

---

## Architecture

```text
Overtune/
├── main.go                              # Wails 3 entry point, macOS menus & MediaPlayer hooks
├── internal/
│   ├── app/                             # Wails-bound Service facade & lifecycle
│   ├── audio/                           # Bounded RingBuffer, dual-deck Mixer, FFmpegDecoder
│   ├── catalog/                         # Provider-independent models, MusicProvider & MockProvider
│   ├── library/                         # Local folder scanner (ffprobe) & disk ArtworkCache
│   ├── lyrics/                          # LRC parser & SQLite lyrics cache
│   ├── platform/darwin/                 # macOS Core Audio, MediaPlayer, and Keychain
│   ├── playback/                        # Authoritative Controller, Engine & Queue state
│   ├── providers/youtube/               # Go JSON-RPC client & retryable provider
│   ├── storage/                         # SQLite driver, embedded migrations & repositories
│   └── transition/                      # Flow PCM analyzer, Camelot/BPM planner & executor
├── streaming-adapter/                   # Independent Kotlin/JVM JSON-RPC stdio adapter
├── frontend/                            # React + TypeScript + Tailwind v4 UI + Wails bindings
└── docs/                                # Architecture, streaming, playback, DB & Flow docs
```

For deeper subsystem details, see:
- [Architecture](docs/architecture.md)
- [Development Guide](docs/development.md)
- [Streaming Adapter](docs/streaming.md)
- [Audio Playback](docs/playback.md)
- [Database Schema](docs/database.md)
- [Flow Transition Engine](docs/transitions.md)

---

## Prerequisites

- **macOS** (Apple Silicon or Intel)
- **Go** 1.26+
- **Node.js** 22+ & **npm**
- **Wails 3 CLI** (`v3.0.0`)
- **FFmpeg & FFprobe** (e.g. `brew install ffmpeg`)
- **JDK 21 & Gradle** (for building/testing `streaming-adapter`)

---

## Getting Started

### Run in Development Mode
```bash
wails3 dev -config ./build/config.yml
```

### Build the Desktop Binary
```bash
# Build frontend production assets
cd frontend && npm install && npm run build && cd ..

# Build Go desktop binary
go build -buildvcs=false -o bin/overtune .
./bin/overtune
```

### Build the Kotlin Streaming Adapter JAR
```bash
cd streaming-adapter
gradle test jar
```

---

## Running Tests

```bash
# Go test suite across all packages
go test ./...

# Frontend typecheck and unit tests
cd frontend && npm run typecheck && npm test

# Kotlin streaming adapter tests
cd streaming-adapter && gradle test
```
