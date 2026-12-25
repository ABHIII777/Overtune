# OVERTUNE — Search First-Click Playback Audit

## 1. Investigation Summary

We audited the complete Search-to-Playback lifecycle across React (`App.tsx`, `SearchPage.tsx`, `SearchResultsView.tsx`, `TrackRow.tsx`, `usePlayback.ts`, `PlayerBar.tsx`), Wails IPC bindings (`overtuneClient.ts`), Go (`internal/app/bootstrap.go`, `internal/playback/controller.go`, `internal/playback/engine.go`), and macOS Core Audio (`internal/platform/darwin/audio/output.go`).

### Findings
1. **Stale buffering snapshot in `Controller.PlayTrack` (`internal/playback/controller.go`):**
   `Controller.PlayTrack` captured `snap := c.snapshotLocked()` *before* `c.startEngineAsync(...)` set `c.state.Buffering = true`. As a result, `PlayTrack` emitted `buffering=true` inside `startEngineAsync`, then immediately overwrote it with `buffering=false` from the stale `snap` in both the emitted `"playback:state"` event and the `PlayTrackData` return value.
2. **Missing request-ID ordering and error surfacing in `usePlayback.ts` and `SearchPage.tsx`:**
   `usePlayback.ts` called `sync(await overtuneClient.playTrackData(track, queue))` without a monotonic request ID, allowing out-of-order responses from rapid clicks to overwrite newer track selections, and `SearchPage.tsx` fired `void playTrackData(t, [t])` without catching/logging rejections.
3. **Live backend & frontend verification:**
   - Note on reproduction: In `TestLiveSearchFirstClickPlayback` (real `NewService`, real YouTube adapter `Search("Blinding Lights")`, `RecordSearchSelection`, `PlayTrackData`, real FFmpeg + `CoreAudioOutput`) and in `SearchPage.test.tsx` (full `<App />` render with mocked IPC), playback started on the **first** click without remounting `SearchPage` (`viewKey` in `App.tsx` remains `"search-"`).
   - If the issue recurs in the desktop WebView, the added `[overtune:search]` and `[overtune:playback]` diagnostics trace every step from click to stream resolution without logging tokens, cookies, or signed URLs.

## 2. Files Modified

- `internal/playback/controller.go` — Set `c.state.Buffering = c.engine != nil && c.resolver != nil` before capturing `snap` in `PlayTrack`; added scoped `[overtune:playback]` resolution diagnostics in `startEngineAsync`.
- `internal/app/bootstrap.go` — Added scoped `[overtune:playback]` entry log in `PlayTrackData`.
- `frontend/src/hooks/usePlayback.ts` — Added monotonic `allocatePlaybackRequestId()` stale-response guard and `try/catch` error logging in `playTrack` and `playTrackData`.
- `frontend/src/pages/SearchPage.tsx` — Added mount/unmount and click/error diagnostics in `onPlayTrack` and `recordSearchSelection`.
- `frontend/src/pages/SearchPage.test.tsx` — Added Vitest regression tests for first-click Search playback, rapid two-track stale-response protection, and navigation away/back preservation.
- `internal/app/service_test.go` — Added `TestLiveSearchFirstClickPlayback` live integration test (`OVERTUNE_LIVE_TEST=1`).

## 3. Tests & Build Verification

- `npm --prefix frontend test -- --run`: **14 test files, 38 tests passed** (including 3 new tests in `SearchPage.test.tsx`).
- `go test ./internal/playback ./internal/app`: **passed**.
- `OVERTUNE_LIVE_TEST=1 go test -v ./internal/app -run TestLiveSearchFirstClickPlayback`: **passed** (`Blinding Lights` resolved and reached `pos=3285ms`, `status=playing`, `buffering=false`, `err=""` on the first `PlayTrackData` call).
- `wails3 build`: **succeeded** (`bin/overtune.app` rebuilt).
