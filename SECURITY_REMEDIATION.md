# OVERTUNE — SECURITY REMEDIATION TRACKER

| ID | Finding | Severity | Status | Changed Files | Verification Evidence |
|---|---|---|---|---|---|
| SEC-01 | Missing Content Security Policy in WebView | High | **Remediated** | `frontend/index.html` | `npm --prefix frontend run build` + `vitest run --run` (35/35 passed) |
| SEC-02 | Permissive `0755`/`0644` permissions on SQLite DB and artwork cache | Medium | **Remediated** | `internal/storage/sqlite.go`, `internal/library/artwork.go` | `TestSecurityInputValidationAndPermissions` verifies `perm & 0o077 == 0` (`0600`) |
| SEC-03 | OAuth loopback `http.Server` missing timeouts and security headers | Medium | **Remediated** | `internal/auth/service.go` | `go test -v ./internal/auth/...` passed |
| SEC-04 | Unvalidated URL passed to `open` browser command | Medium | **Remediated** | `internal/auth/service.go` | `url.Parse` enforces `https://accounts.google.com` |
| SEC-05 | Local folder scanner allowed sensitive OS system roots | Medium | **Remediated** | `internal/library/scanner.go` | `TestSecurityInputValidationAndPermissions` rejects `/`, `/System`, `/etc` |
| SEC-06 | Google Desktop `client_secret` handling | Low | **Mitigated** | `.gitignore`, `internal/auth/oidc.go`, local `.env` (`0600`) | `git status` confirms `.env` is ignored; `go test ./internal/auth/...` passed |
| SEC-07 | Ad-hoc signing instead of Apple Developer ID + Notarization | Info | **Open (Release)** | `build/darwin/Info.plist` | Requires Apple Developer ID cert + `notarytool` before public distribution |
