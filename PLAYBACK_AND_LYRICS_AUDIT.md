# OVERTUNE — PLAYBACK, ALBUM TRACK RESOLUTION & LYRICS AUDIT

## 1. Architecture & Data Flow
`AlbumPage` / `SearchResultsView` -> `overtuneClient.playTrackData` -> Go `Service.PlayTrackData` -> `playback.Controller` -> `resolveTrackSource` (Kotlin `InnerTubeClient.resolveTrack` + `yt-dlp` fallback) -> `playback.Engine` (dual-deck `AudioMixer` + `FFmpegDecoder` + `CoreAudioOutput`).  
Lyrics flow independently via `LyricsView` -> `overtuneClient.getLyrics(track.id)` -> Go `Service.GetLyrics` -> `lyrics.Service` (SQLite `lyrics_cache`) -> Kotlin `InnerTubeClient.getLyrics`.

---

## 2. Root Causes Identified & Proven

### Bug A — Premature Cutoff / Fade-Out (~3:21–3:29) on Album Playback
1. **YouTube Music Album Browse vs Audio Playlist (`OMV` vs `ATV`):**  
   Live Innertube inspection of *Hurry Up Tomorrow* (`MPREb_YWjvGjCFaW6`) proved that YouTube Music's album browse endpoint returns `id = "2kjolTLZ_Mg"` (`MUSIC_VIDEO_TYPE_OMV` — the `3:29` / `209,000 ms` Official Music Video) on the *São Paulo* row while displaying the album track's `durationMs = 302000` (`5:02`).  
   Meanwhile, the album's actual audio playlist (`VLOLAK5uy_kkKeSGVtKNzSp4XxbiwqgAPI4xy6GY5EA`) holds **`id = "p8_ugAjWI5I"`** (`MUSIC_VIDEO_TYPE_ATV` — the full `5:02` / `302,000 ms` studio audio track).
2. **Gapless / Duration Handling:**  
   - `Controller.startEngineAsync` previously only updated `DurationMs` when `c.state.DurationMs == 0`, allowing stale/short durations to trigger early crossfade.
   - `TransitionGapless` previously triggered a `300ms` fade `400ms` before `DurationMs`, and `handleEOF()` did not switch to an already-preloaded standby deck (causing a ~1s network/decoder pause).

### Bug B — Broken / Unsynchronized Lyrics on Album Track
- **Shared Root Cause + Secondary Lyrics Bug:**  
  1. Because `getAlbum` assigned `2kjolTLZ_Mg` (the `OMV` music video) instead of `p8_ugAjWI5I` (the `ATV` album audio), `getLyrics("2kjolTLZ_Mg")` fetched music-video captions where every line had `startTimeMilliseconds` missing/`0`.
  2. `InnerTubeClient.parseLyricsBrowse` formatted all 63 lines as `[00:00.00]...` and returned `source = "youtube-music-synced"`, and `lyrics.Service` / `bootstrap.go` marked `IsSynced = true` whenever `len(lines) > 0`, locking `LyricsView` on the final line at `0:00`.
  3. Switching album tracks to the `ATV` recording (`p8_ugAjWI5I`) resolves real synchronized timestamps (`[00:00.03]`, `[00:07.58]`, `[00:11.05]`, ...).

---

## 3. Implemented Fixes
- **`streaming-adapter/src/main/kotlin/com/overtune/streaming/InnerTubeClient.kt`:**
  - `getAlbum`: extracts the album's `OLAK5uy_...` audio playlist ID (`extractAlbumAudioPlaylistId`), fetches `VL$audioPlaylistId`, and reconciles track IDs via `reconcileAlbumAudioTracks` so album rows resolve to `MUSIC_VIDEO_TYPE_ATV` studio audio IDs while keeping album metadata (`albumId`, `albumTitle`, multi-artist credits, artwork, `durationMs`).
  - `parseLyricsBrowse`: checks `hasNonZeroTimestamp` so all-zero `timedLyricsData` is returned as unsynchronized plain lyrics (`syncedLrc = ""`, `source = "youtube-music"`).
- **`internal/lyrics/service.go` & `internal/app/bootstrap.go`:**
  - Added `lyrics.HasUsableSync(lines)` rejecting all-zero `[00:00.00]` LRC payloads in both cached and live provider results.
- **`internal/playback/engine.go` & `internal/playback/controller.go`:**
  - Added `PreloadStandbyFull` (with `FallbackOpener` + `CacheKey`), excluded `TransitionGapless` from pre-EOF fade triggers, implemented zero-gap `DurationMs: 0` standby deck switching in `handleEOF()`, and prevented `stream.DurationMs` from downgrading a longer known `DurationMs`.

---

## 4. Verification & Regression Coverage
- **Kotlin Adapter Tests (`gradle test jar`):** Added `reconcileAlbumAudioTracks` and `parseLyricsBrowse` all-zero tests in `AdapterTest.kt` — passed.
- **Live Adapter Verification (`overtune-streaming-adapter-0.1.0.jar`):** Verified *Hurry Up Tomorrow* (`MPREb_YWjvGjCFaW6`) returns `p8_ugAjWI5I` (`302000 ms`), `resolveTrack` returns `302000 ms`, `getLyrics("p8_ugAjWI5I")` returns `youtube-music-synced` (`[00:00.03]...`), and `getLyrics("2kjolTLZ_Mg")` returns plain `youtube-music` without `[00:00.00]` timestamps.
- **Go Tests (`go test ./...`):** Added `TestAllZeroTimestampsRejectedAsSynced` in `internal/lyrics/service_test.go`; all Go packages passed.
