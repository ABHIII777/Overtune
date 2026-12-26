# Overtune — macOS Update Notification System

## 1. Architecture Overview

Overtune's update notification system sits directly on top of the existing Go updater (`internal/updater/`) without introducing a second update checker or download pipeline:

1. **Updater Source of Truth (`internal/updater/service.go`):**
   - `CheckForUpdates` queries GitHub Releases (`ABHIII777/Overtune`), filters out `draft` and `prerelease` entries, compares stable SemVer (`MAJOR.MINOR.PATCH`), and validates `.app.zip` + `checksums.txt`.
   - When a newer stable release is detected, `handleDetectedRelease` evaluates persistence, reminder deferral, dismissal state, and native macOS notification eligibility.
2. **Wails 3 Native macOS Notifications (`main.go`):**
   - Uses Wails 3's built-in `github.com/wailsapp/wails/v3/pkg/services/notifications` (`UNUserNotificationCenter` on macOS).
   - Clicking a delivered macOS notification brings Overtune's window to the foreground (`win.Show(); win.Focus()`) and emits `"updater:open"` to open **Settings → Software Updates**.
3. **In-App Notification (`frontend/src/components/updater/UpdateNotificationBanner.tsx`):**
   - Consumes `useUpdater()` (`["updater", "status"]` + `["updater", "notification"]` synced via `"updater:status"` and `"updater:notification"` events).
   - Renders a non-intrusive floating card above the `PlayerBar` across all four themes (*Material Dark*, *Glassmorphism*, *Neumorphism*, *Cinematic*) without interrupting playback, queue, lyrics, or navigation.

---

## 2. Reminder, Dismissal & Permission Policy

- **First detection:** Marks `showInApp = true` (if enabled) and sends one native macOS notification (if enabled and authorized).
- **Remind Me Later:** Sets `deferred_until = now + 24h` (UTC). Hides the in-app banner immediately and suppresses repeat native alerts until the 24-hour window expires or a newer version is published.
- **Dismiss:** Persists `dismissed_version = <version>` in SQLite so the same release is never shown again across restarts. A genuinely newer release (`vNext > dismissed_version`) triggers a new notification.
- **Update installed:** `InstallStagedUpdate()` clears `release_version`, `deferred_until`, `dismissed_version`, and `native_notified_version`.
- **Native macOS Permission:** Requested at most once when `native_permission == "not_requested"`. If denied by macOS, Overtune records `"denied"`, never re-prompts, shows System Settings guidance in **Settings → Software Updates**, and continues delivering in-app notifications.

---

## 3. SQLite Persistence

Migration `internal/storage/migrations/009_update_notifications.sql` adds the single-row `update_notifications` table storing UTC Unix timestamps:
- `in_app_enabled`, `native_enabled`, `native_permission`
- `release_version`, `first_detected_at`, `last_notified_at`
- `deferred_until`, `dismissed_version`, `native_notified_version`, `updated_at`

---

## 4. Settings Controls

Under **Settings → Software Updates**, users can independently toggle:
- **In-app update notifications**
- **Native macOS notifications** (plus one-time permission trigger when `not_requested`, or System Settings instructions when `denied`)
- Manual **Check for Updates**, **Download & Stage**, and **Restart & Install** actions.

---

## 5. Verification

```bash
# Go updater, storage migration, and app service tests
go test -v ./internal/updater ./internal/storage ./internal/app

# Frontend unit tests & production build
npm --prefix frontend test -- --run
npm --prefix frontend run build

# Packaged macOS .app bundle
wails3 task darwin:package
```
