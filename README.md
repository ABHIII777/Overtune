# Overtune

A macOS-first desktop music player built with **Wails 3**, **Go**, **React + TypeScript**, **SQLite**, and a **Kotlin/JVM** streaming adapter — featuring **Flow**, an intelligent beat-matched and harmonic transition engine, and a high-performance progressive streaming pipeline.

---

## Features

- **Native macOS Desktop Experience:** Wails 3 `HiddenInset` translucent window, native application menu bar, `MediaPlayer.framework` Control Center / Now Playing integration, explicit Play/Pause/Toggle/Next/Prev hardware media key handlers, and macOS Keychain credential storage (via `security -i` stdin).
- **High-Performance Streaming Pipeline:**
  - **Persistent HTTP/2 Transport & Separated Prefetch:** Shared `http.Transport` connection pool with a dedicated prefetch goroutine and pooled `2 MB` circular encoded buffer (`sync.Pool`), separating network I/O from demuxing/decoding.
  - **Adaptive Chunking & Seamless Handover:** Adaptive HTTP Range chunk sizing (`64 KB`–`1 MB`), progressive `200 OK` fallback, idle socket watchdog, and transparent `StreamOpener` (`yt-dlp`) handover when un-deciphered YouTube CDN streams hit the 1 MiB `403` cutoff.
  - **Bounded Encoded Audio Cache & Telemetry:** `64 MB` LRU `EncodedAudioCache` keyed by logical track/format IDs (never temporary URLs) for instant warm-start playback and seeking, plus `StreamingTelemetry` (DNS, TCP, TLS, TTFB, resolution time, time-to-first-PCM/audible, throughput, buffer occupancy, underruns).
- **Real-Time Audio Engine:** Out-of-process `ffmpeg` PCM decoding (48 kHz stereo `float32`), lock-free SPSC `RingBuffer`, lock-free atomic dual-deck `Mixer` with clipping protection, 12-band real-time `LevelMeter`, and native Core Audio (`AudioToolbox.framework`) output with zero allocations or locks on the audio callback thread.
- **Flow — Intelligent Transitions:** Streaming PCM analyzer (BPM onset autocorrelation, Goertzel Camelot key estimation, LUFS loudness, energy, intro/outro silence detection, beat grid), Camelot + BPM transition planner, pitch-preserving `atempo` matching, and equal-power dual-deck crossfade automation with Gapless, Crossfade, and Off modes.
- **YouTube Music Integration (Isolated Adapter):** Independent Kotlin/JVM JSON-RPC 2.0 stdio adapter (`streaming-adapter/`, Apache-2.0 dependencies only) supporting catalog search + continuation, live search suggestions, track radio, album/artist/playlist browsing, lyrics, `loudnessDb` extraction, and multi-client stream resolution (`ANDROID_VR`, `TVHTML5`, `ANDROID_MUSIC`, `IOS`, `WEB_REMIX`).
- **Persistent Music Library, Playlists & Reordering:**
  - Pure-Go SQLite (`modernc.org/sqlite`) with WAL mode, DSN pragmas, and embedded versioned migrations (`001_initial.sql`, `002_liked_position.sql`).
  - Full user playlist management (create, rename, delete, Add-to-Playlist picker on every track row, remove tracks with position compaction).
  - Persistent drag-and-drop and arrow-button reordering in **Liked Songs**, **individual playlists**, and the **Queue**.
  - Recursive local folder scanning (`ffprobe`) for MP3, FLAC, WAV, AAC, M4A, OGG, Opus, and ALAC with unchanged-file skipping and disk-backed artwork caching.
- **Synchronized Lyrics:** LRC timestamp parser, SQLite `lyrics_cache`, provider lyrics retrieval, and local `.lrc` sidecar detection.
- **Refined Dark-First UI:** React 18, TypeScript, Tailwind CSS v4, Zustand, TanStack Query, Framer Motion, and Lucide icons with Dark, Light, and System themes.

---

## Architecture

```text
Overtune/
├── main.go                              # Wails 3 entry point, macOS menus & MediaPlayer hooks
├── internal/
│   ├── app/                             # Wails-bound Service facade, lifecycle & stream orchestration
│   ├── audio/                           # Lock-free RingBuffer, Mixer, LevelMeter, FFmpegDecoder,
│   │                                    # HTTPSourceReader, EncodedAudioCache & StreamingTelemetry
│   ├── catalog/                         # Provider-independent models & MusicProvider interface
│   ├── library/                         # Local folder scanner (ffprobe) & disk ArtworkCache
│   ├── lyrics/                          # LRC parser & SQLite lyrics cache
│   ├── platform/darwin/                 # macOS Core Audio, MediaPlayer & Keychain integration
│   ├── playback/                        # Authoritative Controller, dual-deck Engine & Queue state
│   ├── providers/youtube/               # Go JSON-RPC client & retryable YouTube Music provider
│   ├── storage/                         # SQLite driver, embedded migrations & LibraryRepository
│   └── transition/                      # Flow PCM analyzer, Camelot/BPM planner & crossfade executor
├── streaming-adapter/                   # Independent Kotlin/JVM JSON-RPC stdio adapter
├── frontend/                            # React + TypeScript + Tailwind v4 UI + Wails 3 bindings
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

- **macOS** (Apple Silicon or Intel, macOS 12.0+)
- **Go** 1.26+
- **Node.js** 22+ & **npm**
- **Wails 3 CLI** (`v3.0.0`)
- **FFmpeg & FFprobe** (`brew install ffmpeg`)
- **yt-dlp** (`brew install yt-dlp`, recommended for full-length YouTube stream handover)
- **JDK 21 & Gradle** (for building/testing `streaming-adapter`)

---

## Getting Started

### Run the Packaged macOS App
```bash
open bin/overtune.app
```

### Run in Development Mode
```bash
wails3 dev -config ./build/config.yml -port 9245
```

### Build Everything from Scratch
```bash
# 1. Build the Kotlin streaming adapter JAR
JAVA_HOME=/Library/Java/JavaVirtualMachines/temurin-21.jdk/Contents/Home gradle -p streaming-adapter jar --offline

# 2. Build frontend production assets
npm --prefix frontend install
npm --prefix frontend run build

# 3. Build and package the macOS .app bundle
GOOS=darwin CGO_ENABLED=1 CGO_CFLAGS="-mmacosx-version-min=12.0" CGO_LDFLAGS="-mmacosx-version-min=12.0" MACOSX_DEPLOYMENT_TARGET="12.0" \
  go build -tags production -trimpath -buildvcs=false -ldflags="-w -s" -o bin/overtune .
```

---

## Running Tests & Benchmarks

```bash
# Go vet & race-enabled test suite across all packages
go vet ./...
go test -race -count=1 ./...

# Streaming & PCM benchmarks
go test -run=^$ -bench=. -benchmem ./internal/audio

# Frontend typecheck, unit tests & production build
npm --prefix frontend test -- --run
npm --prefix frontend run build

# Kotlin streaming adapter tests
gradle -p streaming-adapter test --offline
```
