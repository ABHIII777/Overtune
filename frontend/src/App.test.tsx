import { describe, expect, it, vi, beforeEach } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import App from "./App";
import { useUIStore } from "./stores/uiStore";

const { mockTrack, mockPlaybackState } = vi.hoisted(() => ({
  mockTrack: {
    id: "trk-1",
    title: "Blurred",
    artistId: "art-1",
    artistName: "Kiasmos",
    albumId: "alb-1",
    albumTitle: "Blurred EP",
    durationMs: 304000,
    artworkUrl: "data:image/svg+xml;utf8,<svg></svg>",
    sourceType: "mock",
    isLiked: true,
    accentColor: "#38bdf8",
    bpm: 120,
    musicalKey: "8A",
  },
  mockPlaybackState: {
    status: "stopped",
    currentTrack: null,
    positionMs: 0,
    durationMs: 0,
    volume: 0.82,
    isMuted: false,
    shuffle: false,
    repeat: "off",
    transition: "flow",
    queue: [],
    queueIndex: -1,
    audioEngineReady: false,
  },
}));

vi.mock("./services/overtuneClient", () => ({
  overtuneClient: {
    getAppInfo: vi.fn().mockResolvedValue({
      name: "Overtune",
      version: "0.1.0",
      phase: "Production",
      catalogSource: "youtube+local",
      audioEngineReady: true,
      streamingReady: true,
    }),
    getHome: vi.fn().mockResolvedValue({
      quickPicks: [mockTrack],
      featuredAlbums: [
        {
          id: "alb-1",
          title: "Blurred EP",
          artistId: "art-1",
          artistName: "Kiasmos",
          releaseYear: 2017,
          artworkUrl: "data:image/svg+xml;utf8,<svg></svg>",
          trackCount: 1,
          accentColor: "#38bdf8",
          tracks: [mockTrack],
        },
      ],
      moodPlaylists: [],
      recentlyPlayed: [],
    }),
    getExplore: vi.fn().mockResolvedValue({
      moods: [{ id: "mood-focus", title: "Deep Focus", accentColor: "#38bdf8" }],
      topTracks: [mockTrack],
      newReleases: [],
    }),
    search: vi.fn().mockResolvedValue({
      tracks: [mockTrack],
      albums: [],
      artists: [],
      playlists: [],
      continuation: "",
    }),
    searchMore: vi.fn().mockResolvedValue({
      tracks: [],
      albums: [],
      artists: [],
      playlists: [],
      continuation: "",
    }),
    searchSuggestions: vi.fn().mockResolvedValue([]),
    startTrackRadio: vi.fn().mockResolvedValue(mockPlaybackState),
    getAudioLevels: vi.fn().mockResolvedValue({
      leftRms: 0,
      rightRms: 0,
      peak: 0,
      bands: Array.from({ length: 12 }, () => 0),
    }),
    getAlbum: vi.fn(),
    getArtist: vi.fn(),
    getPlaylist: vi.fn(),
    getPlaybackState: vi.fn().mockResolvedValue(mockPlaybackState),
    playTrack: vi.fn().mockResolvedValue({
      ...mockPlaybackState,
      status: "playing",
      currentTrack: mockTrack,
      durationMs: mockTrack.durationMs,
      queue: [mockTrack],
      queueIndex: 0,
    }),
    playTrackData: vi.fn().mockResolvedValue({
      ...mockPlaybackState,
      status: "playing",
      currentTrack: mockTrack,
      durationMs: mockTrack.durationMs,
      queue: [mockTrack],
      queueIndex: 0,
    }),
    playQueueIndex: vi.fn().mockResolvedValue(mockPlaybackState),
    reorderQueue: vi.fn().mockResolvedValue(mockPlaybackState),
    playNextTrack: vi.fn().mockResolvedValue(mockPlaybackState),
    addTrackDataToQueue: vi.fn().mockResolvedValue(mockPlaybackState),
    togglePlayPause: vi.fn().mockResolvedValue(mockPlaybackState),
    nextTrack: vi.fn().mockResolvedValue(mockPlaybackState),
    previousTrack: vi.fn().mockResolvedValue(mockPlaybackState),
    seek: vi.fn().mockResolvedValue(mockPlaybackState),
    setVolume: vi.fn().mockResolvedValue(mockPlaybackState),
    toggleMute: vi.fn().mockResolvedValue(mockPlaybackState),
    toggleShuffle: vi.fn().mockResolvedValue(mockPlaybackState),
    cycleRepeat: vi.fn().mockResolvedValue(mockPlaybackState),
    setTransitionMode: vi.fn().mockResolvedValue(mockPlaybackState),
    addToQueue: vi.fn().mockResolvedValue(mockPlaybackState),
    removeFromQueue: vi.fn().mockResolvedValue(mockPlaybackState),
    clearQueue: vi.fn().mockResolvedValue(mockPlaybackState),
    toggleLike: vi.fn().mockResolvedValue(mockTrack),
    toggleLikeTrack: vi.fn().mockResolvedValue(mockTrack),
    listLikedTracks: vi.fn().mockResolvedValue([mockTrack]),
    listAllLibraryTracks: vi.fn().mockResolvedValue([mockTrack]),
    listRecentHistory: vi.fn().mockResolvedValue([]),
    getFlowSettings: vi.fn().mockResolvedValue({
      enabled: true,
      transitionDurationMs: 6000,
      beatMatching: true,
      harmonicMixing: true,
      tempoAdjustment: true,
      loudnessNormalization: true,
      avoidVocalOverlap: true,
    }),
    updateFlowSettings: vi.fn(),
    getLyrics: vi.fn().mockResolvedValue({
      trackId: "trk-1",
      plainLyrics: "Opening line of Blurred",
      lines: [{ startMs: 0, endMs: 4000, text: "Opening line of Blurred" }],
      isSynced: true,
      source: "lrclib",
      available: true,
    }),
    scanLocalFolder: vi.fn().mockResolvedValue({ scannedFiles: 0, addedTracks: 0 }),
    selectAndScanLocalFolder: vi.fn().mockResolvedValue({ scannedFiles: 0, addedTracks: 0 }),
    listLocalTracks: vi.fn().mockResolvedValue([]),
    listLocalFolders: vi.fn().mockResolvedValue([]),
    createPlaylist: vi.fn(),
    addTrackToPlaylist: vi.fn(),
    removeTrackFromPlaylist: vi.fn(),
    listUserPlaylists: vi.fn().mockResolvedValue([]),
    setStreamingAuth: vi.fn(),
    clearStreamingAuth: vi.fn(),
    getStreamingAuthStatus: vi.fn().mockResolvedValue({ authenticated: false, hasVisitorData: true }),
    subscribePlaybackState: vi.fn(() => () => {}),
    subscribeAudioLevels: vi.fn(() => () => {}),
    getUpdateStatus: vi.fn().mockResolvedValue({
      phase: "idle",
      currentVersion: "0.1.0",
      latestVersion: "",
      releaseTitle: "",
      releaseNotes: "",
      releaseUrl: "",
      assetName: "",
      assetSize: 0,
      downloadedBytes: 0,
      totalBytes: 0,
      progressPct: 0,
      lastCheckedAt: 0,
      canAutoInstall: false,
    }),
    checkForUpdates: vi.fn().mockResolvedValue({
      phase: "available",
      currentVersion: "0.1.0",
      latestVersion: "0.2.0",
      releaseTitle: "Overtune v0.2.0",
      releaseNotes: "Stable update",
      releaseUrl: "https://github.com/ABHIII777/Overtune/releases/tag/v0.2.0",
      assetName: "Overtune-0.2.0-arm64.app.zip",
      assetSize: 1024,
      downloadedBytes: 0,
      totalBytes: 1024,
      progressPct: 0,
      lastCheckedAt: 1700000000,
      canAutoInstall: true,
    }),
    downloadUpdate: vi.fn(),
    installStagedUpdate: vi.fn(),
    subscribeUpdateStatus: vi.fn(() => () => {}),
    getUpdateNotificationState: vi.fn().mockResolvedValue({
      showInApp: false,
      releaseVersion: "",
      currentVersion: "0.2.1",
      releaseTitle: "",
      releaseNotes: "",
      releaseUrl: "",
      firstDetectedAt: 0,
      lastNotifiedAt: 0,
      deferredUntil: 0,
      dismissedVersion: "",
      nativeNotifiedVersion: "",
      preferences: {
        inAppEnabled: true,
        nativeEnabled: true,
        nativePermission: "not_requested",
      },
    }),
    remindUpdateLater: vi.fn(),
    dismissUpdateNotification: vi.fn(),
    setUpdateNotificationPrefs: vi.fn(),
    requestNativeNotificationPermission: vi.fn(),
    subscribeUpdateNotification: vi.fn(() => () => {}),
    subscribeUpdaterOpen: vi.fn(() => () => {}),
  },
  NativePermissionState: {
    PermissionNotRequested: "not_requested",
    PermissionGranted: "granted",
    PermissionDenied: "denied",
  },
  UpdatePhase: {
    PhaseIdle: "idle",
    PhaseChecking: "checking",
    PhaseUpToDate: "up_to_date",
    PhaseAvailable: "available",
    PhaseDownloading: "downloading",
    PhaseVerifying: "verifying",
    PhaseReady: "ready",
    PhaseInstalling: "installing",
    PhaseError: "error",
  },
}));

describe("Overtune App Shell", () => {
  beforeEach(() => {
    useUIStore.setState({ activePage: "home", selectedId: null, searchQuery: "" });
  });

  it("renders Home feed and plays a track when clicked", async () => {
    render(<App />);

    await waitFor(() => {
      expect(screen.getAllByText("Blurred").length).toBeGreaterThan(0);
    });

    fireEvent.click(screen.getAllByRole("button", { name: "Play Blurred" })[0]);

    await waitFor(() => {
      expect(screen.getByRole("button", { name: "Pause" })).toBeInTheDocument();
    });
  });

  it("navigates to Search and Settings via the sidebar", async () => {
    render(<App />);

    fireEvent.click(screen.getByRole("button", { name: "Search" }));
    await waitFor(() => {
      expect(screen.getByLabelText("Search catalog")).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole("button", { name: "Explore" }));
    await waitFor(() => {
      expect(screen.getByText("Deep Focus")).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole("button", { name: "Settings" }));
    await waitFor(() => {
      expect(screen.getByText("Flow — Intelligent Transitions")).toBeInTheDocument();
    });
    expect(screen.getByText("Software Updates")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Check for Updates" }));
    await waitFor(() => {
      expect(screen.getByRole("button", { name: /Download & Stage v0\.2\.0/i })).toBeInTheDocument();
    });

    expect(document.documentElement.getAttribute("data-theme")).toBe("material-dark");

    fireEvent.click(screen.getByRole("button", { name: /Glassmorphism/i }));
    expect(document.documentElement.getAttribute("data-theme")).toBe("glassmorphism");

    fireEvent.click(screen.getByRole("button", { name: /Neumorphism/i }));
    expect(document.documentElement.getAttribute("data-theme")).toBe("neumorphism");

    fireEvent.click(screen.getByRole("button", { name: /Material Dark/i }));
    expect(document.documentElement.getAttribute("data-theme")).toBe("material-dark");
  });

  it("switches smoothly between Player, Queue, and Lyrics in Now Playing", async () => {
    render(<App />);

    await waitFor(() => {
      expect(screen.getAllByText("Blurred").length).toBeGreaterThan(0);
    });
    fireEvent.click(screen.getAllByRole("button", { name: "Play Blurred" })[0]);

    // Open Now Playing from mini-player
    const blurredButtons = screen.getAllByRole("button", { name: "Blurred" });
    fireEvent.click(blurredButtons[blurredButtons.length - 1]);
    await waitFor(() => {
      expect(screen.getByRole("tab", { name: /Player/i })).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole("tab", { name: /Queue/i }));
    await waitFor(() => {
      expect(screen.getByText("Up Next")).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole("tab", { name: /Lyrics/i }));
    await waitFor(() => {
      expect(screen.getByText("Synchronized")).toBeInTheDocument();
    });
  });
});
