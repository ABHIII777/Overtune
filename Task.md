
# PROJECT SPECIFICATION

# Premium Desktop Music Player

> **Project Codename:** TBD
> **Platform:** macOS first
> **Application Framework:** Wails 3
> **Primary Language:** Go
> **Frontend:** React + TypeScript
> **Streaming Integration:** YouTube Music through a dedicated integration layer
> **Signature Feature:** Flow — Intelligent Music Transitions
> **Development Philosophy:** Build-first, modular, testable, premium-quality software.

---

# 1. YOUR ROLE AND OBJECTIVE

You are the principal software architect, senior Go engineer, frontend engineer, audio systems engineer, and implementation agent responsible for building a premium desktop music player.

Your task is to design and implement a complete desktop music application inspired by MetroList's functionality but with an independently developed architecture, significantly more refined UI/UX, and an intelligent audio transition system inspired by Apple Music's AutoMix.

This is not a Spotify clone.

This is not a web application wrapped inside a desktop window.

This is a dedicated desktop music application with:

- A premium macOS-native experience.
- A robust music streaming integration.
- A dedicated playback subsystem.
- A persistent personal music library.
- An intelligent audio transition engine.
- A beautiful and carefully engineered interface.

The application should eventually support macOS, Windows, and Linux, but macOS is the primary development and optimization target.

## Your primary objective

Build the application incrementally, ensuring that every implemented feature works correctly before moving to the next major feature.

Do not merely generate files, interfaces, or placeholder implementations.

Build functioning software.

You are expected to inspect the existing repository, understand its state, make architectural decisions, implement features, run tests, fix errors, and maintain documentation throughout development.

Do not ask the user to approve every minor implementation decision.

Use sound engineering judgment, document important decisions, and proceed independently unless a decision genuinely requires user input.

---

# 2. PRODUCT VISION

The application should combine the functionality of a modern music streaming client with the polish of a premium native desktop application.

The overall experience should feel:

- Elegant.
- Minimal.
- Premium.
- Immersive.
- Responsive.
- Fluid.
- Modern.
- Intuitive.

The application should have a dark-first visual identity, with an optional light theme.

The interface must emphasize album artwork, typography, spacing, music discovery, and playback controls.

Avoid excessive gradients, unnecessary glass effects, overcrowded layouts, oversized cards, and generic dashboard aesthetics.

Use visual effects deliberately.

The application should feel like a product designed by a dedicated design and engineering team.

---

# 3. TECHNOLOGY STACK

Use the following stack unless a documented technical limitation makes a change necessary.

## 3.1 Desktop framework

**Wails 3**

Responsibilities:

- Desktop application lifecycle.
- Native window management.
- Go-to-frontend communication.
- Native menus.
- System tray.
- Desktop packaging.
- Native platform integration.

Use the current stable Wails 3 APIs.

Do not assume that Wails 2 examples, APIs, or configuration are compatible with Wails 3.

Verify APIs against official documentation.

Documentation:

https://v3.wails.io/

Repository:

https://github.com/wailsapp/wails

## 3.2 Backend

**Go**

Go will be the primary application language.

Responsibilities:

- Application services.
- Playback orchestration.
- Queue management.
- Provider management.
- Database access.
- Local music indexing.
- Caching.
- Application settings.
- Event management.
- Background tasks.
- Native integration coordination.

Use idiomatic Go.

Prefer small, focused packages over excessively abstract architectures.

Use interfaces at genuine subsystem boundaries.

Avoid unnecessary dependency injection frameworks.

## 3.3 Frontend

**React + TypeScript**

Responsibilities:

- Application interface.
- Navigation.
- Search.
- Library.
- Player controls.
- Queue.
- Lyrics.
- Settings.
- Visualizations.
- Animations.

Use:

- React.
- TypeScript.
- Vite, following the Wails-supported setup.
- Tailwind CSS.
- Zustand for UI state.
- TanStack Query for asynchronous data.
- Framer Motion for animations.
- Lucide React for icons.

The frontend should be component-driven.

Avoid massive components containing unrelated functionality.

Keep business logic out of presentation components.

## 3.4 Database

**SQLite**

Use SQLite for persistent local application data.

Use a Go-compatible SQLite driver and a migration system.

Responsibilities:

- Music metadata.
- Artists.
- Albums.
- Playlists.
- Playlist tracks.
- Liked songs.
- Listening history.
- Playback settings.
- Track analysis.
- Local file indexing.
- Queue snapshots.

Use migrations from the beginning.

Do not make database schema changes without corresponding migrations.

## 3.5 Streaming integration

**Kotlin/JVM adapter**

The application should investigate and integrate MetroList's existing streaming ecosystem where technically and legally appropriate.

Relevant projects:

MetroList:
https://github.com/MetrolistGroup/Metrolist

InnerTubeX:
https://github.com/MetrolistGroup/innertubex

QuackJS:
https://github.com/MetrolistGroup/quackjs

Faraday:
https://github.com/MetrolistGroup/faraday

The Kotlin component should be a separate streaming adapter rather than turning the entire application into a Kotlin application.

Investigate compatibility, supported operations, maintenance status, dependency versions, and licensing before integration.

Do not copy GPL-covered implementation code into an independently licensed application without evaluating the resulting obligations.

The adapter should expose a stable protocol to Go.

Initially investigate JSON-RPC over standard input/output.

If the adapter requires a more appropriate transport for streaming or segmented media, document and implement that alternative.

The adapter must not become a bottleneck for audio streaming.

---

# 4. ARCHITECTURAL PRINCIPLES

The architecture must be modular and provider-independent.

The following principles are mandatory.

## 4.1 Separation of concerns

Keep these subsystems independent:

1. Frontend.
2. Application core.
3. Music catalog.
4. Streaming providers.
5. Playback orchestration.
6. Audio decoding.
7. Audio output.
8. Transition engine.
9. Database.
10. Local music library.
11. Lyrics.
12. Artwork and caching.
13. Native platform integration.

Do not allow the frontend to communicate directly with the streaming adapter.

Do not allow the streaming provider to own application playback state.

Do not let the UI determine audio timing.

## 4.2 Provider independence

The playback engine must not depend on YouTube Music-specific types.

Define generic models:

- Track.
- Artist.
- Album.
- Playlist.
- MediaSource.
- StreamFormat.
- PlaybackState.
- QueueItem.
- TrackAnalysis.
- TransitionPlan.

A track is a logical music entity.

A media source describes where the actual audio comes from.

A track can have multiple media sources.

Example:

Track:

- Title.
- Artist.
- Album.
- Duration.
- Artwork.

Media sources:

- YouTube Music.
- Local FLAC.
- Local MP3.

Never use a temporary streaming URL as the permanent identifier of a track.

## 4.3 Explicit interfaces

Define stable interfaces at subsystem boundaries.

Examples:

```go
type MusicProvider interface {
    Search(ctx context.Context, query string) (SearchResults, error)
    GetHome(ctx context.Context) (HomeFeed, error)
    GetAlbum(ctx context.Context, id string) (Album, error)
    GetArtist(ctx context.Context, id string) (Artist, error)
    GetPlaylist(ctx context.Context, id string) (Playlist, error)
    ResolveTrack(ctx context.Context, id string) (MediaSource, error)
}
```

```go
type PlaybackController interface {
    Play(ctx context.Context, track Track) error
    Pause() error
    Resume() error
    Seek(position time.Duration) error
    Next() error
    Previous() error
    SetVolume(volume float64) error
}
```

These are conceptual contracts. Adapt their signatures to the actual implementation.

Avoid creating interfaces for every struct.

---

# 5. APPLICATION STRUCTURE

Establish a structure similar to:

```text
music-player/
│
├── app.go
├── main.go
├── go.mod
│
├── internal/
│   ├── app/
│   │   ├── bootstrap.go
│   │   └── lifecycle.go
│   │
│   ├── catalog/
│   │   ├── models.go
│   │   ├── provider.go
│   │   └── service.go
│   │
│   ├── playback/
│   │   ├── engine.go
│   │   ├── controller.go
│   │   ├── state.go
│   │   ├── queue.go
│   │   └── events.go
│   │
│   ├── audio/
│   │   ├── decoder.go
│   │   ├── output.go
│   │   ├── mixer.go
│   │   ├── buffer.go
│   │   └── device.go
│   │
│   ├── transition/
│   │   ├── analyzer.go
│   │   ├── planner.go
│   │   ├── executor.go
│   │   └── models.go
│   │
│   ├── providers/
│   │   ├── youtube/
│   │   └── local/
│   │
│   ├── library/
│   ├── lyrics/
│   ├── storage/
│   │   ├── sqlite.go
│   │   ├── migrations/
│   │   └── repositories/
│   │
│   └── platform/
│       └── darwin/
│           ├── audio/
│           ├── media/
│           └── window/
│
├── streaming-adapter/
│   ├── settings.gradle.kts
│   ├── build.gradle.kts
│   └── src/
│
├── frontend/
│   ├── src/
│   │   ├── app/
│   │   ├── components/
│   │   │   ├── ui/
│   │   │   ├── player/
│   │   │   ├── library/
│   │   │   └── navigation/
│   │   ├── pages/
│   │   ├── hooks/
│   │   ├── stores/
│   │   ├── services/
│   │   ├── styles/
│   │   └── types/
│   │
│   └── package.json
│
├── assets/
├── build/
├── docs/
└── tests/
```

This is the target architecture, not an instruction to create hundreds of empty files.

Create files when implementing the relevant functionality.

You may refine this structure when there is a concrete engineering reason.

Document significant deviations.

---

# 6. STREAMING SUBSYSTEM

The primary streaming provider will be YouTube Music.

The implementation should investigate MetroList's streaming architecture and determine the most appropriate way to reuse compatible dependencies or independently implement the necessary functionality.

## 6.1 Required capabilities

- Search songs.
- Search artists.
- Search albums.
- Search playlists.
- Retrieve home content.
- Retrieve album information.
- Retrieve artist information.
- Retrieve playlist information.
- Retrieve track metadata.
- Resolve playable media sources.
- Handle temporary stream URLs.
- Refresh expired sources.
- Handle network failures.
- Handle cancellation.
- Handle authentication sessions where supported.

## 6.2 Kotlin adapter responsibilities

The adapter should own provider-specific functionality.

Investigate:

- InnerTube requests.
- Client configuration.
- Search operations.
- Player operations.
- Cipher transformations.
- Stream extraction.
- SABR/UMP compatibility.
- Segmented media transport.
- Session management.

Do not assume every returned stream is an ordinary HTTP audio file.

Support stream types based on verified implementation capabilities.

## 6.3 Adapter communication

Go should communicate with the adapter through a documented protocol.

The protocol must support:

- Request IDs.
- Typed responses.
- Error codes.
- Cancellation.
- Timeouts.
- Logging.
- Adapter health checks.
- Process lifecycle management.

Do not send large audio buffers through JSON-RPC.

Prefer direct streaming or an appropriate binary transport.

The adapter should not expose account credentials or authentication cookies to the React frontend.

## 6.4 Reliability

Implement:

- Retry policies.
- Request timeouts.
- Expired URL detection.
- Stream refresh.
- Cancellation propagation.
- Network error classification.
- Graceful adapter shutdown.

Never retry indefinitely.

Do not bypass DRM, paid access controls, or other access restrictions.

Respect applicable service terms and dependency licenses.

---

# 7. AUDIO PLAYBACK SUBSYSTEM

This is a critical part of the application.

The audio subsystem must be independent of the UI and provider implementation.

Investigate an architecture using:

- FFmpeg for decoding where appropriate.
- AVAudioEngine/Core Audio for macOS audio output.
- A platform abstraction for future Windows and Linux support.

Validate licensing and distribution requirements before bundling FFmpeg.

## 7.1 Playback features

Implement:

- Play.
- Pause.
- Resume.
- Seek.
- Next.
- Previous.
- Volume.
- Playback speed where supported.
- Shuffle.
- Repeat one.
- Repeat all.
- Queue management.
- Audio output selection.
- Playback recovery.
- Buffer management.

## 7.2 Audio pipeline

Target architecture:

```text
Media Source
     |
     v
Source Reader
     |
     v
Audio Decoder
     |
     v
PCM Audio Buffer
     |
     v
Audio Processing
     |
     v
Audio Mixer
     |
     v
Native Audio Output
```

The audio pipeline should support multiple simultaneous audio decks.

At minimum, the mixer should be capable of mixing two decoded tracks.

## 7.3 Real-time audio requirements

- Do not perform network requests inside audio callbacks.
- Do not block real-time audio threads.
- Avoid memory allocations inside critical audio callbacks.
- Use bounded buffers.
- Handle underruns.
- Handle sample-rate conversion.
- Handle channel layout conversion.
- Avoid clipping.
- Handle audio device interruptions.

Keep audio rendering independent from Go's ordinary application request lifecycle.

Use native or dedicated audio threads where necessary.

---

# 8. FLOW — INTELLIGENT TRANSITION ENGINE

Flow is the application's signature feature.

It should provide an experience inspired by Apple Music AutoMix, but implemented independently.

Flow should intelligently determine how two consecutive songs transition into each other.

Do not implement it as merely a crossfade slider with a different name.

## 8.1 Transition modes

### Mode 1: Off

Normal playback.

### Mode 2: Gapless

- Avoid unnecessary silence between tracks.
- Preload upcoming tracks.
- Schedule seamless handoffs where supported.

### Mode 3: Crossfade

- Play two tracks simultaneously.
- Gradually fade out the outgoing track.
- Gradually fade in the incoming track.
- Support configurable duration.
- Use suitable fade curves.

### Mode 4: Flow

Intelligent transition planning using audio analysis.

## 8.2 Audio analysis

Investigate Essentia and other suitable analysis libraries.

Extract:

- BPM.
- Musical key.
- Loudness.
- Intro silence.
- Outro silence.
- Energy.
- Beat positions.
- Beat grid.
- Vocal activity where feasible.

Example model:

```go
type TrackAnalysis struct {
    BPM          float64
    MusicalKey   string
    LoudnessLUFS float64
    Energy       float64
    BeatGrid     []float64
}
```

The model should also support confidence scores and analysis status.

## 8.3 Transition planning

Create a dedicated transition planner.

It should consider:

- BPM compatibility.
- Musical key compatibility.
- Loudness differences.
- Energy differences.
- Intro/outro structure.
- Vocal overlap.
- Beat alignment.
- Tempo adjustment limits.
- Available buffered audio.

The planner should output a transition plan.

The audio mixer executes that plan.

Keep these responsibilities separate.

## 8.4 Transition execution

Implement:

- Two-deck playback.
- Gain automation.
- Equal-power crossfade curves.
- Beat-aligned start times.
- Optional tempo matching.
- Pitch preservation where supported.
- Controlled transition duration.
- Safe fallback to conventional crossfade.

If analysis is unavailable or unreliable, fall back gracefully.

Never introduce silence simply because intelligent analysis failed.

## 8.5 Flow settings

Expose:

- Enable Flow.
- Transition duration.
- Beat matching.
- Harmonic mixing.
- Tempo adjustment.
- Loudness normalization.
- Vocal overlap preference.
- Automatic analysis.

Do not advertise a stream as lossless based on internal PCM processing.

Clearly distinguish source audio quality from playback processing quality.

---

# 9. MUSIC LIBRARY

The application must support a persistent personal music library.

## 9.1 Database entities

Create appropriate SQLite tables for:

- Tracks.
- Artists.
- Albums.
- Playlists.
- Playlist tracks.
- Liked tracks.
- Listening history.
- Playback queue.
- Track analysis.
- Local files.
- Artwork metadata.
- User settings.

Use stable IDs and foreign-key relationships.

Add indexes for common queries.

Use transactions for multi-step operations.

## 9.2 Local music support

Support:

- MP3.
- FLAC.
- WAV.
- AAC.
- M4A.
- OGG.
- Opus.
- ALAC.

Implement:

- Folder selection.
- Recursive scanning.
- Metadata extraction.
- Artwork extraction.
- Duplicate detection.
- File watching.
- Missing-file detection.
- Library refresh.

Do not duplicate audio files unnecessarily.

Use metadata references and file paths.

---

# 10. MUSIC DISCOVERY

Implement a unified catalog layer.

Features:

- Home feed.
- Search.
- Search suggestions.
- Recently played.
- Albums.
- Artists.
- Playlists.
- Moods.
- Genres.
- Charts.
- Related tracks.
- Radio-style playback where supported.

Search results should be cached appropriately.

Do not make every screen dependent on synchronous API requests.

Provide loading, empty and error states.

Preserve provider-specific identifiers.

---

# 11. LYRICS SYSTEM

Implement a dedicated lyrics subsystem.

Required features:

- Plain lyrics.
- Synchronized lyrics.
- Current-line highlighting.
- Automatic scrolling.
- Manual scrolling.
- Lyrics caching.
- Missing lyrics handling.

Investigate whether synchronized lyrics are available through the primary streaming integration.

Do not assume all tracks have synchronized lyrics.

Keep lyrics retrieval separate from playback.

The player should continue working if lyrics are unavailable.

---

# 12. ARTWORK AND CACHING

Implement an independent artwork service.

Features:

- Album artwork.
- Artist imagery where available.
- Thumbnail caching.
- Artwork extraction from local files.
- Missing-artwork fallbacks.
- Image resizing.
- Artwork-derived background colors.
- Cache cleanup.

Avoid downloading the same artwork repeatedly.

Do not store all artwork in memory.

Use local cache files and database references.

The audio cache and artwork cache must be independent.

---

# 13. QUEUE AND PLAYBACK MANAGEMENT

Implement a dedicated queue manager.

Features:

- Add to queue.
- Play next.
- Remove.
- Reorder.
- Shuffle.
- Repeat one.
- Repeat all.
- Queue persistence.
- Clear queue.
- Smart continuation where supported.

The queue must support both streaming tracks and local files.

Implement proper queue state transitions.

Ensure rapid next/previous operations do not create overlapping playback tasks or stale stream references.

---

# 14. FRONTEND DESIGN SYSTEM

The UI is a major product priority.

Do not build a generic admin dashboard.

Build a premium desktop music application.

## 14.1 Visual identity

Use:

- Dark-first interface.
- Refined typography.
- Controlled spacing.
- High-quality artwork presentation.
- Subtle translucent surfaces.
- Carefully chosen gradients.
- Smooth navigation.
- Consistent corner radii.
- Restrained shadows.
- Subtle hover states.
- Beautiful loading transitions.

Avoid:

- Excessive neon.
- Overly saturated colors.
- Unnecessary borders.
- Randomly rounded components.
- Excessive card nesting.
- Generic dashboard layouts.
- Inconsistent iconography.
- Cluttered playback controls.

## 14.2 Application layout

Create:

### Sidebar

- Home.
- Explore.
- Search.
- Library.
- Playlists.
- Liked songs.
- Albums.
- Artists.
- Local music.

### Main content

Dynamic page content based on navigation.

### Persistent player bar

- Artwork.
- Track title.
- Artist.
- Like button.
- Previous.
- Play/pause.
- Next.
- Playback progress.
- Volume.
- Queue.
- Lyrics.
- Flow status.

### Now Playing view

- Large album artwork.
- Track metadata.
- Playback controls.
- Progress.
- Lyrics panel.
- Queue access.
- Transition indicator.

## 14.3 Screens

Implement the following screens:

1. Home.
2. Explore.
3. Search.
4. Library.
5. Playlists.
6. Album details.
7. Artist details.
8. Liked songs.
9. Now Playing.
10. Queue.
11. Lyrics.
12. Settings.

## 14.4 UI state

Use Zustand for local interface state.

Use TanStack Query for server/application data fetching.

The Go playback subsystem must remain the source of truth for playback.

Do not maintain competing playback states between React and Go.

Use Wails events for state updates.

## 14.5 Animations

Use Framer Motion for:

- Page transitions.
- Sidebar transitions.
- Artwork presentation.
- Queue interactions.
- Modal transitions.
- Hover effects.
- Playback state changes.

Animations should be smooth and restrained.

Respect reduced-motion preferences.

Do not sacrifice performance for visual effects.

---

# 15. MACOS NATIVE INTEGRATION

macOS is the first-class platform.

Implement:

- Native window management.
- Native title bar.
- macOS traffic-light controls.
- Native menus.
- Global media shortcuts.
- Now Playing integration.
- Media key support.
- Notifications.
- System tray/menu bar integration where appropriate.
- Audio device changes.
- File and folder selection.
- Background playback.
- Application launch preferences.
- Proper application lifecycle handling.

Investigate Apple's MediaPlayer and Core Audio APIs for native media integration.

Do not assume Wails automatically implements all macOS media functionality.

Use native platform-specific code where required.

Do not expose platform-specific implementation details throughout the application core.

---

# 16. SETTINGS

Create a dedicated settings screen.

Organize it into categories.

## Appearance

- Dark theme.
- Light theme.
- System theme.
- Accent color.
- Artwork background effects.
- Animation preferences.

## Playback

- Default playback behaviour.
- Shuffle.
- Repeat.
- Playback speed.
- Volume normalization.

## Flow

- Flow enable/disable.
- Crossfade duration.
- Beat matching.
- Harmonic mixing.
- Tempo adjustment.
- Loudness normalization.

## Audio

- Output device.
- Audio quality preferences.
- Sample rate where supported.
- Buffer preferences.

## Library

- Music folders.
- Automatic scanning.
- Artwork caching.
- Cache management.

## General

- Startup behaviour.
- Keyboard shortcuts.
- Notifications.
- Application updates.

Persist settings in SQLite or another appropriate local persistence mechanism.

---

# 17. PERFORMANCE AND RELIABILITY

Performance is a product requirement.

The application should:

- Start quickly.
- Navigate smoothly.
- Avoid unnecessary re-renders.
- Avoid unbounded memory usage.
- Avoid excessive network requests.
- Avoid blocking the UI.
- Avoid audio interruptions.
- Recover from stream failures.
- Recover from device changes.
- Handle application sleep/wake.
- Handle interrupted network connections.

Use profiling tools.

Do not optimize blindly.

Measure actual performance.

## Audio quality

The application should preserve the quality of the available source as far as the decoder, processing chain and output device permit.

Do not claim lossless playback when the source is lossy.

Do not introduce unnecessary transcoding.

Keep quality-related processing configurable.

---

# 18. TESTING STRATEGY

Every major subsystem requires tests.

## Go

- Unit tests.
- Service tests.
- Database tests.
- Provider tests.
- Queue tests.
- Playback state tests.
- Error handling tests.

## Kotlin

- Adapter protocol tests.
- API mapping tests.
- Session tests.
- Stream resolution tests.
- Cancellation tests.

## React

- Component tests.
- State management tests.
- Navigation tests.
- Interaction tests.

## Integration

- Go/Kotlin communication.
- Playback lifecycle.
- Stream resolution.
- Database persistence.
- Queue transitions.

## Audio

Test:

- Playback start.
- Pause and resume.
- Seek.
- Decoder errors.
- Buffer underruns.
- Audio device interruption.
- Gapless transitions.
- Crossfade.
- Two-deck mixing.
- Flow fallback.

Do not mark a feature complete simply because the code compiles.

A feature is complete only when its expected behaviour has been tested.

---

# 19. SECURITY AND PRIVACY

- Store credentials in macOS Keychain.
- Never expose credentials to the frontend.
- Avoid logging authentication tokens.
- Validate external URLs.
- Validate file paths.
- Handle untrusted metadata safely.
- Restrict process permissions.
- Use secure IPC.
- Avoid executing untrusted downloaded code.
- Respect service access restrictions.
- Avoid bypassing DRM or paid access controls.

Document any third-party service limitations.

---

# 20. DEVELOPMENT PHASES

Follow this order.

Do not attempt to implement the entire application in one massive code-generation operation.

## PHASE 1 — FOUNDATION

Tasks:

1. Inspect repository.
2. Verify development environment.
3. Initialize Wails 3.
4. Configure Go.
5. Configure React and TypeScript.
6. Configure Tailwind.
7. Establish frontend/backend communication.
8. Establish folder structure.
9. Add basic application lifecycle.
10. Add linting and formatting.
11. Add initial tests.
12. Create architecture documentation.

Deliverable:

A working desktop application with a basic interface.

## PHASE 2 — DESIGN SYSTEM

Tasks:

1. Create design tokens.
2. Build sidebar.
3. Build main layout.
4. Build player bar.
5. Build track rows.
6. Build album cards.
7. Build navigation.
8. Build search screen.
9. Build now-playing screen.
10. Add animations.
11. Add mock music data.

Deliverable:

A visually polished interface using mock data.

## PHASE 3 — STREAMING ADAPTER

Tasks:

1. Research MetroList implementation.
2. Audit InnerTubeX.
3. Audit QuackJS.
4. Verify licensing.
5. Create Kotlin adapter.
6. Implement protocol.
7. Implement health checks.
8. Implement search.
9. Implement catalog operations.
10. Implement stream resolution.
11. Investigate SABR/UMP support.
12. Implement error handling.

Deliverable:

A working provider integration that can retrieve catalog data and resolve playable media sources.

## PHASE 4 — AUDIO ENGINE

Tasks:

1. Choose and validate decoding implementation.
2. Implement audio source abstraction.
3. Implement decoding.
4. Implement PCM buffers.
5. Implement native audio output.
6. Implement play/pause.
7. Implement seek.
8. Implement volume.
9. Implement queue.
10. Implement preloading.
11. Implement stream recovery.

Deliverable:

Reliable playback of streaming and local audio.

## PHASE 5 — LIBRARY

Tasks:

1. Integrate SQLite.
2. Add migrations.
3. Add repositories.
4. Add playlists.
5. Add liked songs.
6. Add history.
7. Add local file scanning.
8. Add metadata extraction.
9. Add artwork caching.
10. Add persistence.

Deliverable:

A persistent music library.

## PHASE 6 — FLOW

Tasks:

1. Implement gapless playback.
2. Implement dual-deck mixing.
3. Implement crossfade.
4. Investigate and integrate audio analysis.
5. Implement BPM analysis.
6. Implement key detection.
7. Implement loudness analysis.
8. Implement transition planning.
9. Implement beat alignment.
10. Implement tempo matching.
11. Implement intelligent fallbacks.
12. Add Flow settings and UI.

Deliverable:

A functioning intelligent transition engine.

## PHASE 7 — ADVANCED FEATURES

Tasks:

1. Lyrics.
2. Synchronized lyrics.
3. Full-screen player.
4. Queue improvements.
5. Search enhancements.
6. Recommendations.
7. Radio.
8. Local library improvements.
9. Additional audio settings.

Deliverable:

A feature-complete music application.

## PHASE 8 — MACOS POLISH

Tasks:

1. Native media controls.
2. Media shortcuts.
3. Native menus.
4. Notifications.
5. Background playback.
6. Audio device switching.
7. Sleep/wake recovery.
8. Signing.
9. Notarization.
10. DMG packaging.

Deliverable:

A polished, distributable macOS application.

---

# 21. IMPLEMENTATION RULES FOR THE AI AGENT

These instructions are mandatory.

## Rule 1 — Inspect before changing

Before implementing anything:

- Inspect repository structure.
- Read existing documentation.
- Inspect existing dependencies.
- Check current Git status.
- Understand existing code.
- Identify missing functionality.

Never overwrite existing work without understanding it.

## Rule 2 — Verify documentation

When using a library:

- Consult official documentation.
- Check current APIs.
- Verify dependency versions.
- Verify compatibility.
- Avoid deprecated APIs.
- Do not invent methods or configuration options.

Use Context7 MCP when available.

## Rule 3 — Build incrementally

Implement one meaningful feature at a time.

After each feature:

1. Format code.
2. Run tests.
3. Run type checking.
4. Build the application.
5. Fix errors.
6. Update documentation.

Do not leave the project in a broken state.

## Rule 4 — No fake implementations

Never present placeholder functionality as complete.

Mock data is acceptable during UI development.

However:

- Clearly identify mock services.
- Keep mock services separate from real services.
- Do not hardcode fake search results into production services.
- Do not simulate successful audio playback without actual audio output.
- Do not claim Flow works when only a crossfade has been implemented.

## Rule 5 — Avoid overengineering

Do not introduce unnecessary abstractions.

Do not create empty packages for future functionality.

Do not implement speculative features before they are required.

Prefer working, maintainable code.

## Rule 6 — Protect the audio pipeline

Never block the audio rendering thread with:

- Network requests.
- Database operations.
- UI operations.
- Synchronous stream resolution.
- Long-running calculations.

Use dedicated workers and bounded queues.

## Rule 7 — Maintain documentation

Maintain:

- docs/architecture.md
- docs/streaming.md
- docs/playback.md
- docs/transitions.md
- docs/database.md
- docs/development.md

Update documentation when architecture changes.

## Rule 8 — Keep Git clean

Use meaningful branches and commits.

Suggested branches:

- feat/foundation
- feat/design-system
- feat/streaming-adapter
- feat/playback-engine
- feat/library
- feat/flow-engine
- feat/macos-integration

Do not commit secrets, credentials, build artifacts, or unnecessary generated files.

Do not merge changes without reviewing the diff.

## Rule 9 — Be transparent

At the end of every implementation session, report:

- What was implemented.
- What files changed.
- What tests were run.
- Whether the build succeeds.
- Known limitations.
- Remaining tasks.
- Recommended next step.

Never claim success without verifying it.

## Rule 10 — Make sensible decisions independently

Do not interrupt implementation to ask about insignificant details.

Choose sensible defaults.

Document important decisions.

Ask the user only when an irreversible decision, major product direction, missing credential, or genuinely ambiguous requirement makes it necessary.

---

# 22. FIRST EXECUTION INSTRUCTIONS

START HERE.

Do not attempt to implement all eight phases immediately.

Your first task is to establish the project foundation.

Execute the following sequence:

### Step 1

Inspect the current repository and development environment.

Determine:

- Operating system.
- Go version.
- Node version.
- Package manager.
- Wails installation.
- Existing repository state.
- Available MCP tools.

### Step 2

Verify current Wails 3 project initialization and configuration.

Do not use outdated Wails 2 instructions.

### Step 3

Initialize the desktop application.

Set up:

- Go backend.
- React frontend.
- TypeScript.
- Tailwind CSS.
- Frontend/backend bindings.

### Step 4

Establish the initial project architecture.

Create only the necessary directories and files.

### Step 5

Create the initial UI shell.

It should include:

- Sidebar.
- Main content area.
- Persistent player bar.
- Search entry point.
- Navigation.
- Mock album artwork.
- Mock track data.

The player controls should have working UI interactions, but do not falsely claim that real audio playback exists yet.

### Step 6

Create the initial architecture documentation.

Document:

- Application structure.
- Backend/frontend communication.
- Planned subsystem boundaries.
- Streaming adapter design.
- Audio architecture.
- Development commands.

### Step 7

Build and run the application.

Verify that:

- The desktop window opens.
- The frontend renders.
- Navigation works.
- No critical console errors occur.
- Go and frontend builds succeed.

### Step 8

Review the result.

Identify architectural problems and fix them before proceeding.

### Step 9

Commit the initial working foundation.

Use a meaningful commit message.

### Step 10

Report the implementation results and propose the next concrete task.

Do not automatically jump into advanced streaming or audio implementation until the foundation is verified.

---

# 23. DEFINITION OF DONE

The application is considered complete only when:

- It runs as a native desktop application.
- The UI is polished and responsive.
- YouTube Music integration works within the supported access model.
- Local music playback works.
- Playback controls work reliably.
- Queue management works.
- Library persistence works.
- Search and catalog browsing work.
- Lyrics work where available.
- Gapless playback works where supported.
- Crossfade works.
- Flow performs intelligent transitions.
- macOS media controls work.
- Application settings persist.
- Tests cover critical subsystems.
- The application can be packaged and distributed.
- Architecture and setup documentation are maintained.

---

# FINAL DIRECTIVE

Build this application as if it were going to become a serious, publicly distributed desktop music product.

Prioritize correctness, maintainability, playback reliability, visual quality, and a genuinely enjoyable listening experience.

Do not rush into advanced functionality while the underlying foundation is unstable.

Do not build a generic clone.

Build an independent product with its own visual identity and its own signature experience.

**The first priority is a beautiful, functioning desktop foundation. The ultimate goal is a premium music player where the listening experience, especially Flow, feels exceptional.**

Begin by inspecting the repository and executing Phase 1.
