# OVERTUNE — SECURITY AUDIT REPORT

**Audit Date:** 2026-12-25  
**Scope:** Go Backend, Wails 3 Desktop Shell, React/TypeScript Frontend, Kotlin/JVM Streaming Adapter, Rust Media Core, SQLite Persistence, Google OAuth 2.0 / OIDC, macOS Packaging & Keychain.

---

## 1. Executive Summary

This audit inspected Overtune's codebase, dependencies, IPC surfaces, authentication flow, local persistence, subprocess boundaries, and macOS packaging. Five confirmed security weaknesses were identified and remediated across the frontend WebView CSP, local SQLite/cache file permissions, OAuth loopback HTTP server hardening, browser URL validation, and local folder scanner path restrictions. No hardcoded secrets or vulnerable npm dependencies (`npm audit`: 0 vulnerabilities) were found in the repository.

---

## 2. Application Attack Surface

- **Entry Points:** `main.go` (Wails 3 desktop shell), `AppBindings` (85 bound Go methods), `http://127.0.0.1:<port>/oauth/callback` (ephemeral PKCE loopback listener), `streaming-adapter` (JSON-RPC 2.0 over stdin/stdout).
- **External Network Communication:**
  - Google OAuth/OIDC (`accounts.google.com`, `oauth2.googleapis.com`, `www.googleapis.com/oauth2/v3/certs`).
  - YouTube Music catalog/stream resolution via Kotlin adapter & `yt-dlp`.
  - Remote HTTPS audio streams (`internal/audio/source_reader.go`, `rust-media-core` via `reqwest` + `rustls-tls`).
- **Process Execution:** `ffmpeg`, `ffprobe`, `yt-dlp`, `java -jar`, `security` (macOS Keychain via stdin `-i`), `open` (system browser).
- **Persistence:** SQLite (`modernc.org/sqlite`), macOS Keychain (`com.overtune.player`), `localStorage` (theme preference & recent searches).

---

## 3. Dependency Inventory

- **Go (`go1.26.4` darwin/arm64):** `github.com/wailsapp/wails/v3 v3.0.0`, `modernc.org/sqlite v1.64.0`, `github.com/google/uuid v1.6.0`. *(Note: `govulncheck` and `osv-scanner` were not installed in this environment.)*
- **Frontend (`npm audit`):** React/TypeScript/Vite/TanStack Query/Zustand/Vitest — `npm audit` reported **0 vulnerabilities**.
- **Kotlin/JVM (`Temurin-21.0.7`):** Kotlin `2.1.10`, `kotlinx-serialization-json:1.8.0`, `kotlinx-coroutines-core:1.10.1`.
- **Rust (`rustc 1.90.0`):** `overtune_media_core` (`reqwest 0.12` with `rustls-tls`, `rusqlite 0.32` bundled, `tokio 1.43`, `sha2 0.10`, `libc 0.2`). *(Note: `cargo-audit` was not installed in this environment.)*

---

## 4. Vulnerability Findings

| ID | Severity | Component | Finding | Status |
|---|---|---|---|---|
| SEC-01 | **High** | `frontend/index.html` | Missing Content Security Policy (`CSP`) meta tag in WebView shell. | **Fixed** |
| SEC-02 | **Medium** | `internal/storage/sqlite.go`, `internal/library/artwork.go` | DB directory (`0o755`), SQLite DB (`0o644`), and artwork cache (`0o755`/`0o644`) were world-readable on shared macOS hosts. | **Fixed** |
| SEC-03 | **Medium** | `internal/auth/service.go` | Ephemeral OAuth loopback server lacked `ReadHeaderTimeout`/`ReadTimeout`/`WriteTimeout`/`MaxHeaderBytes` and `Cache-Control: no-store` / `X-Content-Type-Options: nosniff` headers. | **Fixed** |
| SEC-04 | **Medium** | `internal/auth/service.go` | `openBrowser` did not validate URL scheme/host before invoking `open`. | **Fixed** |
| SEC-05 | **Medium** | `internal/library/scanner.go` | `ScanFolderWithProgress` did not block scanning sensitive macOS system roots (`/System`, `/Library`, `/etc`, `/usr`, `/bin`, `/sbin`, `/dev`). | **Fixed** |
| SEC-06 | **Low** | Google OAuth Desktop Flow | Google `/token` endpoint requires `client_secret` for Desktop clients; must not be committed to source control. | **Mitigated** (`.env` gitignored + `OVERTUNE_GOOGLE_CLIENT_SECRET` runtime-only) |
| SEC-07 | **Info** | `build/darwin/Info.plist`, signing | Production binary uses ad-hoc signing (`codesign --sign -`); Apple Developer ID + Hardened Runtime + Notarization needed before public distribution. | **Tracked** (Manual Release Action) |

---

## 5. Severity and Exploitability Summary

- **High (1):** SEC-01 (no CSP defense-in-depth in WebView).
- **Medium (4):** SEC-02 (local multi-user data exposure), SEC-03 (localhost Slowloris / header caching), SEC-04 (unvalidated browser launch URL), SEC-05 (arbitrary system directory traversal in scanner).
- **Low / Info (2):** SEC-06 (Google Desktop `client_secret` runtime handling), SEC-07 (Developer ID notarization for distribution).

---

## 6. Applied Security Patches & Code-Level Fixes

- Added strict CSP `<meta http-equiv="Content-Security-Policy">` in `frontend/index.html`.
- Hardened SQLite DB directory (`0o700`) and DB file permissions (`0o600`) in `internal/storage/sqlite.go`.
- Hardened artwork cache directory (`0o700`) and cache files (`0o600`) in `internal/library/artwork.go`.
- Added HTTPS + `accounts.google.com` host validation in `openBrowser`, plus HTTP timeouts and `no-store` / `nosniff` headers in `internal/auth/service.go`.
- Blocked sensitive macOS system directories in `internal/library/scanner.go`.
- Added `.env` / `.env.local` / `.env.*.local` to `.gitignore` and restricted `.env` to `0o600`.
- Added regression tests in `internal/app/security_test.go`.

---

## 7. Tests Executed & Results

- `go test ./...` — **PASS** (all packages including `internal/auth`, `internal/app` security tests, `internal/storage`, `internal/recommendations`, `internal/library`).
- `npm --prefix frontend audit` — **PASS** (0 vulnerabilities).
- `npm --prefix frontend test -- --run` — **PASS** (13 test files, 35/35 tests).
- `npm --prefix frontend run build` — **PASS** (`tsc` + Vite production bundle).
- `go build -tags production ... && codesign --force --deep --sign - bin/overtune.app` — **PASS**.

---

## 8. Remaining Vulnerabilities, Accepted Risks & Manual Actions

- **Scanner Coverage:** `govulncheck`, `cargo-audit`, `gitleaks`, and `osv-scanner` binaries were not installed in this environment; running them in CI is recommended.
- **macOS Distribution:** Before distributing outside your Mac, sign with an Apple Developer ID certificate, enable Hardened Runtime (`--options runtime`), and notarize with `xcrun notarytool`.
- **Google OAuth:** Keep `OVERTUNE_GOOGLE_CLIENT_SECRET` strictly in your local `.env` (`0o600`) or macOS environment — never commit it to Git.

---

## 9. Recommended Security Practices for Future Development

1. Run `govulncheck ./...`, `cargo audit`, `npm audit`, and `gitleaks` in GitHub Actions CI with least-privilege `permissions: contents: read`.
2. Keep remote cross-device sync behind an authenticated backend API rather than trusting client-asserted user IDs.
3. Preserve `ValidateSource` and parameterized SQL queries on all new features.
