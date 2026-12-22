# Overtune Architecture

## Overview

Overtune is a macOS-first desktop music player built with **Wails 3**, **Go**, and **React + TypeScript**.
The architecture enforces strict separation between UI presentation, application state, catalog providers, audio playback, and transition intelligence.

## Directory Structure

```text
Overtune/
├── main.go                     # Wails 3 entry point, window setup, event registration
├── internal/
│   ├── app/                    # Wails-bound facade (Service) & lifecycle hooks
│   ├── catalog/                # Provider-independent models, MusicProvider interface, MockProvider
│   └── playback/               # Authoritative playback & queue state controller
├── frontend/
│   ├── bindings/               # Auto-generated Wails 3 TypeScript bindings
│   └── src/
│       ├── components/         # Sidebar, PlayerBar, TrackRow, AlbumCard
│       ├── hooks/              # usePlayback (syncs Go state via Wails events)
│       ├── pages/              # Home, Search, Library, Collection, NowPlaying, Queue, Settings
│       ├── services/           # overtuneClient wrapping Wails bindings
│       ├── stores/             # Zustand UI-only navigation/search store
│       └── styles/             # Tailwind CSS v4 tokens & macOS drag styles
├── build/                      # Wails 3 packaging & platform taskfiles
└── docs/                       # Architecture and development documentation
```

## Backend / Frontend Communication

- **Commands:** React invokes Go methods on `internal/app.Service` through generated Wails 3 TypeScript bindings (`frontend/bindings/overtune/internal/app/service.ts`).
- **State Push:** `internal/playback.Controller` is the single source of truth for playback and queue state. Mutations emit the typed Wails event `"playback:state"`, which `usePlayback` subscribes to via `@wailsio/runtime`.
- **UI State:** Zustand (`useUIStore`) holds only transient interface state (active route, selected collection ID, search query).

## Planned Subsystem Boundaries

1. **Streaming Adapter (Phase 3):** Separate Kotlin/JVM process communicating with Go over JSON-RPC (stdio) for YouTube Music catalog & stream resolution, without exposing credentials to the frontend.
2. **Audio Engine (Phase 4):** Dedicated decoding (FFmpeg) and native macOS audio output (`AVAudioEngine` / Core Audio) with bounded PCM buffers and zero network/UI blocking on audio threads.
3. **Persistence (Phase 5):** SQLite database with versioned migrations for library metadata, playlists, liked songs, history, and local file indexing.
4. **Flow Transition Engine (Phase 6):** Audio analysis (BPM, key, loudness, beat grid) feeding a transition planner executed by a dual-deck audio mixer.
