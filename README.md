<div align="center">
  <img src="build/appicon.png" width="112" height="112" alt="Overtune app icon" />

  <h1>Overtune</h1>

  <p><strong>A cinematic, macOS-first desktop music player crafted for uninterrupted listening.</strong></p>

  <p>
    Stream YouTube Music, play your local lossless library, explore personalized discovery, and experience beat-matched Flow transitions inside a native macOS desktop app.
  </p>

  <p>
    <a href="https://github.com/ABHIII777/Overtune/releases">
      <img src="https://img.shields.io/badge/Download_for_macOS-GitHub_Releases-E9B995?style=for-the-badge&logo=apple&logoColor=141210" alt="Download for macOS" />
    </a>
    <a href="https://github.com/ABHIII777/Overtune/releases">
      <img src="https://img.shields.io/badge/Status-Pre--Release_(v0.1.0)-1E1B18?style=for-the-badge" alt="Status: Pre-Release v0.1.0" />
    </a>
    <a href="#download-and-installation">
      <img src="https://img.shields.io/badge/macOS-12.0%2B_(Apple_Silicon_%26_Intel)-1E1B18?style=for-the-badge" alt="macOS 12.0+ Apple Silicon and Intel" />
    </a>
  </p>

  <p>
    <a href="#features">Features</a> ·
    <a href="#four-visual-themes">Themes</a> ·
    <a href="#download-and-installation">Download &amp; Install</a> ·
    <a href="#privacy-and-accounts">Privacy &amp; Accounts</a> ·
    <a href="#support-and-community">Support</a>
  </p>
</div>

---

## What is Overtune?

Most desktop music players feel like wrapped web dashboards. **Overtune** is built as a dedicated macOS listening environment—pairing high-resolution 1440p artwork, editorial typography, and native Core Audio output with local-first personalization and intelligent queue curation.

---

## Screenshots

> Genuine application screenshots are being prepared for [`docs/assets/`](docs/assets) alongside the first packaged macOS release. See [GitHub Releases](https://github.com/ABHIII777/Overtune/releases) for upcoming release previews.

---

## Features

### Discovery & Search
- **Home Feed & Global Discovery** — Featured Now Playing hero, curated *Made for You* playlists, *Popular Tracks* powered by YouTube Music Charts, *Featured Albums*, and *Explore by Mood* across languages and cultures.
- **Unified Search** — Search across songs, albums, artists, and playlists with live suggestions, recent search history, full track durations, and one-click *Save Album* to your library.
- **Artist & Album Pages** — Dedicated artist pages with biographies and full discographies, plus individual navigation for multi-artist collaborations.

### Immersive Playback & Lyrics
- **Now Playing Workspace** — Unified **Player**, **Queue**, and **Lyrics** views (`Cmd/Ctrl + 1 / 2 / 3`) that switch seamlessly without interrupting audio.
- **Synchronized Karaoke Lyrics** — Playback-synchronized line and word-level highlighting (when timed lyrics are available), click-to-seek lines, and clean plain-lyrics fallback.
- **Flow Transitions** — Dual-deck mixing with BPM onset detection, Camelot key estimation, and LUFS loudness normalization, plus selectable transition modes (*Flow*, *Crossfade*, *Off*).
- **Smart Queue** — Automatically continues playback when your upcoming queue runs empty using local-first taste signals (plays, completions, skips, likes, and dislikes), while always respecting manual queue edits and one-click dismissals.
- **Intelligent Audio Cache** — Tracks played frequently in a rolling 24-hour window are cached locally with a sliding 24-hour TTL so repeat listening stays instant and offline-friendly.

### Personal Library & Desktop Integration
- **Your Collection** — Manage *Liked Songs*, custom *Playlists*, *Saved Albums*, *Artists*, and *Local Music* folders (MP3, FLAC, WAV, AAC, M4A, OGG, Opus, and ALAC).
- **Native macOS Experience** — Lock-free Core Audio output, macOS Control Center & hardware media key support, and macOS Keychain credential storage.

### Availability Overview

| Capability | Status |
| :--- | :--- |
| YouTube Music catalog streaming, search & charts | Available |
| Local lossless & compressed audio library scanning | Available |
| Now Playing, Queue, Synchronized Lyrics & Flow transitions | Available |
| Local-first Smart Queue & personalized Home recommendations | Available |
| Four visual themes + theme-matched startup intros | Available |
| Google OAuth account linking (7-day closure session policy) | Available |
| Packaged DMG releases & universal binaries | In preparation |
| Cloud cross-device sync & account entitlements | Planned |
| Automatic in-app updater | Not yet available |

---

## Four Visual Themes

Switch themes anytime in **Settings**. Every theme includes its own surface system, typography treatment, and startup launch intro.

| Theme | Aesthetic |
| :--- | :--- |
| **Material Dark** *(Default)* | Clean, structured dark surfaces with restrained elevation and crisp UI typography. |
| **Glassmorphism** | Translucent frosted panels, background blur, layered depth, and ambient lighting. |
| **Neumorphism** | Sculpted tactile surfaces with soft opposing shadows and consistent directional light. |
| **Cinematic** | Atmospheric obsidian surfaces, warm peach accents, and expressive editorial serif display titles. |

---

## Download and Installation

Packaged macOS releases are published on the [GitHub Releases](https://github.com/ABHIII777/Overtune/releases) page.

- **Latest Release:** [github.com/ABHIII777/Overtune/releases](https://github.com/ABHIII777/Overtune/releases) *(pre-release `v0.1.0` — packaged DMG builds are in preparation; no public DMG is published yet)*
- **Supported OS:** macOS 12.0 (Monterey) or later
- **Supported Architectures:** Apple Silicon (`arm64`) and Intel (`amd64`)

### Installing from DMG (when released)
1. Download the `.dmg` for your Mac from [GitHub Releases](https://github.com/ABHIII777/Overtune/releases).
2. Open the `.dmg` and drag **Overtune** into your **Applications** folder.
3. **First launch:** Overtune is not currently Apple-notarized. On first launch, macOS Gatekeeper may ask for confirmation—Control-click **Overtune.app** in Applications and choose **Open**, or allow it under **System Settings → Privacy & Security → Open Anyway**.

---

## Releases and Updates

- **Where versions are published:** All releases and release notes are published on [GitHub Releases](https://github.com/ABHIII777/Overtune/releases).
- **How to update:** Overtune does not currently include an automatic in-app updater. To update, download the latest release from GitHub Releases and replace `Overtune.app` in **Applications**.

---

## Privacy and Accounts

Overtune works without an account—your library, listening history, and taste profile are stored locally in SQLite on your Mac.

- **Optional Google Sign-In:** Uses Google OAuth 2.0 / OIDC Authorization Code Flow with PKCE via your system browser to assign a persistent internal Overtune UUID. Tokens are stored in **macOS Keychain**, never in plaintext files, and sessions remain active across normal restarts under a 7-day application-closure expiration policy. See [`AUTHENTICATION.md`](AUTHENTICATION.md) for full details.
- **Separate YouTube Music Authorization:** Optional YouTube Music browser cookie authorization is stored independently in macOS Keychain and is completely separate from your Overtune Google account.

---

## Technology

Overtune is built with a multi-layer native desktop architecture:

- **Wails 3** — Native macOS windowing, menus, and Go-to-WebView IPC
- **React & TypeScript** — Responsive frontend interface and theme system
- **Go** — Application orchestration, playback controller, Flow transitions, and Smart Queue engine
- **Rust Media Core** — Intelligent frequency-aware audio caching and media core bridge
- **Kotlin / JVM** — Isolated YouTube Music catalog & stream resolution adapter over JSON-RPC
- **SQLite** — Local-first persistence for library, lyrics cache, taste profile, and playback state

---

## Support and Community

- **Bug Reports & Feature Requests:** [GitHub Issues](https://github.com/ABHIII777/Overtune/issues)
- **Releases & Changelog:** [GitHub Releases](https://github.com/ABHIII777/Overtune/releases)

When reporting a bug, please include your macOS version, Mac architecture (Apple Silicon or Intel), Overtune version, and steps to reproduce.

---

## Contributing and License

Contributions, bug reports, and feedback are welcome via [GitHub Issues](https://github.com/ABHIII777/Overtune/issues) and pull requests on [ABHIII777/Overtune](https://github.com/ABHIII777/Overtune).

**License:** No `LICENSE` file is currently included in this repository. All rights remain reserved by the repository author until a license is added.
