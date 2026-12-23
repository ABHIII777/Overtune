# Overtune

**A cinematic, macOS-first desktop music player crafted for uninterrupted listening.**

Overtune brings together YouTube Music catalog streaming, local lossless playback, intelligent **Smart Queue** recommendations, **Flow** beat- and key-matched transitions, and synchronized lyrics inside a warm, editorial dark interface built with **Wails 3**, **Go**, **Rust**, **Kotlin/JVM**, **SQLite**, and **React + TypeScript**.

---

## Why Overtune

Most desktop music players feel like wrapped web dashboards. Overtune is built from the ground up as a native desktop listening environment:

- **Cinematic Launch Experience** — Opens with a 4-phase, GPU-accelerated atmospheric sequence (*Awakening → Identity Reveal → Musical Immersion → Seamless Dissolve*) that initializes your library in the background, supports `Esc` / **Skip**, and honors macOS `prefers-reduced-motion`.
- **Midnight-Inspired Listening Interface** — Warm obsidian surfaces (`#0B0908`), peach-amber accents (`#F0B994`), `Cormorant Garamond` serif display titles, `Figtree` UI typography, and pure uncropped cover art (`object-contain`, 1440p resolution) with zero artificial tints over album artwork.
- **Unified Now Playing Experience** — Switch effortlessly between **Player**, **Queue**, and **Lyrics** (`Cmd/Ctrl + 1 / 2 / 3`) without interrupting playback or remounting the audio engine.
- **Smart Queue & Intelligent Autoplay** — A native Go recommendation engine that listens to your taste (plays, completions, early vs. late skips, likes, dislikes, and library history) and automatically fills your queue when upcoming tracks run out—without duplicating songs or overriding manual queue edits.
- **Flow Transitions** — Real-time dual-deck mixing with BPM onset detection, Camelot key estimation, LUFS loudness normalization, and pitch-preserving tempo matching.
- **Native macOS Integration** — `MediaPlayer.framework` Control Center & hardware media key support, macOS Keychain credential storage, and lock-free Core Audio (`AudioToolbox.framework`) output.

---

## Product Experiences

### Home & Discovery
- **Featured Hero**: Large pure-aspect album artwork, editorial serif track title, clickable artist profile links, live audio spectrum, and instant Play / Like / Queue actions.
- **Made for You**: Curated playlist cards with clean artwork framing and one-click playback.
- **Popular Tracks**: Real-time **most streamed songs of the year** powered by YouTube Music Charts (`FEmusic_charts`), alongside **Featured Albums** and dedicated **Artist Pages** displaying full discographies and biographies.

### Player, Queue & Synchronized Lyrics
- **Player**: Prominent 1440p cover art, interactive artist & album navigation, 12-band real-time audio spectrum, smooth seek bar, Flow mode badge, BPM/Key pill, and Add-to-Playlist popover.
- **Queue**: Clean separation between **Playing Now** and **Playing Next**, drag-and-drop & keyboard reordering, **Smart Queue On/Off** toggle, **Recommended** badges with reason tooltips, and one-click recommendation dismissal (`ThumbsDown`).
- **Lyrics**: Synchronized LRC playback driven directly by backend audio position, click-to-seek lines, automatic pause of auto-scroll when manually browsing, and clean plain-lyrics fallback.

### Smart Queue Recommendation Engine (`internal/recommendations`)
When your upcoming queue runs empty, Overtune runs a multi-stage Go recommendation pipeline:
1. **Context Collection** — Reads authoritative playback state, queue generation token, listening history, likes, dislikes, and time-decayed track/artist/genre affinities from SQLite.
2. **Candidate Discovery** — Runs bounded concurrent discovery across **Track Radio** (`GetRadio`), **Same-Artist Top Tracks**, and your **Library & Liked Songs**, falling back to Search / Explore charts only when primary musical sources are sparse.
3. **Scoring & Diversity (MMR)** — Combines normalized similarity, artist/genre affinity, explicit preferences, discovery bonus, and repetition/skip/dislike penalties, then applies **Maximum Marginal Relevance** to prevent back-to-back artist repetition.
4. **Authoritative Precedence** — Generation-checked queue appends guarantee manual queue edits always take precedence over background recommendations.

### Audio, Streaming & Intelligent Caching
- **Rust Media Core (`rust-media-core`)** — Frequency-aware, storage-bounded intelligent audio cache (caches tracks played >5 times in a rolling 24h window with sliding 24h expiration, hysteresis eviction, and atomic file writes) plus Core Audio / decoding infrastructure.
- **Progressive Streaming & Local Playback** — Persistent HTTP/2 pooling, adaptive range chunking, `ffmpeg` 48 kHz stereo `float32` decoding, lock-free SPSC ring buffers, and zero-allocation Core Audio callbacks supporting MP3, FLAC, WAV, AAC, M4A, OGG, Opus, and ALAC.
- **Isolated YouTube Music Adapter (`streaming-adapter/`)** — Independent Kotlin/JVM JSON-RPC 2.0 stdio process for catalog search, charts, artist discographies, lyrics, and multi-client stream resolution.

---

## Architecture

```text
Overtune/
├── main.go                       # Wails 3 entry point, macOS menus & MediaPlayer hooks
├── internal/
│   ├── app/                      # Wails-bound Service facade, lifecycle & stream orchestration
│   ├── recommendations/          # Smart Queue state machine, MMR ranking & affinity engine
│   ├── playback/                 # Authoritative Controller, dual-deck Engine & Queue state
│   ├── transition/               # Flow PCM analyzer, Camelot/BPM planner & crossfade executor
│   ├── audio/                    # Lock-free RingBuffer, Mixer, LevelMeter, FFmpegDecoder & cache
│   ├── catalog/                  # Provider-independent models & MusicProvider interface
│   ├── providers/youtube/        # Go JSON-RPC client & retryable YouTube Music provider
│   ├── mediacore/                # Go-to-Rust Media Core FFI bridge
│   ├── library/                  # Local folder scanner (ffprobe) & disk ArtworkCache
│   ├── lyrics/                   # LRC parser & SQLite lyrics cache
│   ├── platform/darwin/          # macOS Core Audio, MediaPlayer & Keychain integration
│   └── storage/                  # SQLite driver, embedded migrations (001–004) & repositories
├── rust-media-core/              # Rust intelligent audio cache, streaming & audio core
├── streaming-adapter/            # Isolated Kotlin/JVM YouTube Music JSON-RPC stdio adapter
├── frontend/                     # React + TypeScript + Tailwind v4 UI + Wails 3 bindings
└── docs/                         # Technical subsystem documentation
```

Further reading:
- [Architecture](docs/architecture.md) · [Development Guide](docs/development.md) · [Streaming Adapter](docs/streaming.md) · [Audio Playback](docs/playback.md) · [Database Schema](docs/database.md) · [Flow Transitions](docs/transitions.md)

---

## Prerequisites

- **macOS** (Apple Silicon or Intel, macOS 12.0+)
- **Go** 1.26+ & **Rust** toolchain (`cargo`)
- **Node.js** 22+ & **npm**
- **Wails 3 CLI** (`v3.0.0`)
- **FFmpeg & FFprobe** (`brew install ffmpeg`)
- **yt-dlp** (`brew install yt-dlp`, recommended for full-length YouTube stream handover)
- **JDK 21 & Gradle** (for building/testing `streaming-adapter`)

---

## Getting Started

### Launch the macOS App Bundle
```bash
open bin/overtune.app
```

### Run in Development Mode
```bash
wails3 dev -config ./build/config.yml -port 9245
```

### Build from Scratch
```bash
# 1. Build the Kotlin streaming adapter JAR
gradle -p streaming-adapter test jar

# 2. Build frontend production assets
npm --prefix frontend install
npm --prefix frontend run build

# 3. Build and sign the macOS .app bundle
go build -tags production -o bin/overtune.app/Contents/MacOS/overtune .
cp streaming-adapter/build/libs/overtune-streaming-adapter-0.1.0.jar bin/overtune.app/Contents/Resources/
codesign --force --deep --sign - bin/overtune.app
```

---

## Verification & Tests

```bash
# Go race-enabled test suite (all 11 tested packages)
go test -race -count=1 ./...

# Frontend typecheck, unit tests & production build
npm --prefix frontend test -- --run
npm --prefix frontend run build

# Kotlin streaming adapter tests
gradle -p streaming-adapter test
```

---

## Notes & Disclaimers

- Unofficial YouTube Music integrations depend on upstream InnerTube behavior and may change when upstream services change.
- Sensitive account cookies (optional) are stored exclusively in macOS Keychain and never logged or persisted in plaintext.
