# Streaming Subsystem & Adapter

## Overview

Overtune isolates YouTube Music / InnerTube integration inside an independent Kotlin/JVM process (`streaming-adapter/`) communicating with the Go backend (`internal/providers/youtube`) over **JSON-RPC 2.0 on stdin/stdout**.

The React frontend never communicates directly with the streaming adapter and never receives authentication cookies or credentials.

## Licensing Audit (MetroList Ecosystem)

We audited the MetroList ecosystem prior to implementation:

- `MetrolistGroup/Metrolist` — **GPL-3.0**
- `MetrolistGroup/innertubex` — **GPL-3.0**
- `MetrolistGroup/quackjs` — **GPL-3.0-only**
- `MetrolistGroup/faraday` — **GPL-3.0** ecosystem

Because GPL-3.0 is a strong copyleft license, Overtune **does not copy or link any GPL-3.0 code** into the Go/Wails application or the Kotlin adapter. Instead, `streaming-adapter/` is an independent Kotlin/JVM implementation using `kotlinx-serialization-json`, `kotlinx-coroutines-core`, and `java.net.http.HttpClient` (Apache-2.0 / standard JDK).

## JSON-RPC 2.0 Protocol (stdio)

- **Transport:** Newline-delimited JSON-RPC 2.0 frames over `stdin` (Go -> Kotlin) and `stdout` (Kotlin -> Go). Diagnostic logs are written strictly to `stderr`.
- **Supported Methods:**
  - `health` — Returns adapter status, version, and capabilities.
  - `search` (`{ "query": "..." }`) — Queries InnerTube `search` (`WEB_REMIX`) and maps tracks, albums, artists, and playlists.
  - `getHome` — Queries InnerTube `browse` (`FEmusic_home`).
  - `getExplore` — Queries InnerTube `browse` (`FEmusic_explore`).
  - `getAlbum` (`{ "id": "..." }`), `getArtist` (`{ "id": "..." }`), `getPlaylist` (`{ "id": "..." }`).
  - `resolveTrack` (`{ "id": "..." }`) — Queries InnerTube `player` (`ANDROID_MUSIC`) to return a `MediaSource` (`url`, `mimeType`, `bitrateBps`, `sampleRateHz`, `expiresAtEpochMs`).
  - `cancel` (`{ "id": "..." }`) — Cancels an in-flight coroutine request by ID.

## Reliability & Limitations

- **Error Classification:** Errors include `category` (`network`, `rate_limited`, `not_found`, `drm_protected`, `auth_required`, `unplayable`, `stream_unsupported`, `parse_error`) and `retryable` boolean.
- **Bounded Retries:** Go's `youtube.Provider` retries only `retryable: true` errors up to 2 times with short backoff.
- **DRM & Ciphered Streams:** Overtune does not bypass DRM or paid access controls. Streams requiring JS signature deciphering or SABR/UMP-only transport without a direct audio URL return `stream_unsupported`.
- **No Audio Buffers Over RPC:** Only stream metadata and resolved URLs cross JSON-RPC; Go's Phase 4 audio pipeline will stream audio directly from the resolved `MediaSource` URL.
