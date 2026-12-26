import { beforeEach, describe, expect, it, vi } from "vitest";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import App from "../App";
import { useUIStore } from "../stores/uiStore";
import { RepeatMode, Status, TransitionMode } from "../../bindings/overtune/internal/playback/models";

const { mockTrackA, mockTrackB, basePlaybackState } = vi.hoisted(() => {
  const trackA = {
    id: "vid-search-1",
    title: "Blinding Lights",
    artistId: "UC-weeknd",
    artistName: "The Weeknd",
    artists: [{ id: "UC-weeknd", name: "The Weeknd", role: "primary", providerId: "UC-weeknd" }],
    albumId: "MPREb_after",
    albumTitle: "After Hours",
    durationMs: 200000,
    artworkUrl: "https://lh3.googleusercontent.com/art1=w1440-h1440-l90-rj",
    sourceType: "youtube",
    isLiked: false,
    accentColor: "#E9B995",
    bpm: 171,
    musicalKey: "1A",
  };
  const trackB = {
    ...trackA,
    id: "vid-search-2",
    title: "Starboy",
    albumTitle: "Starboy",
    durationMs: 230000,
  };
  return {
    mockTrackA: trackA,
    mockTrackB: trackB,
    basePlaybackState: {
      status: 0,
      currentTrack: null,
      positionMs: 0,
      durationMs: 0,
      volume: 0.82,
      isMuted: false,
      shuffle: false,
      repeat: 0,
      transition: 0,
      queue: [],
      queueMeta: [],
      queueIndex: -1,
      autoplayEnabled: true,
      autoplayStatus: "idle",
      audioEngineReady: true,
      buffering: false,
      lastError: "",
      flowStatus: "",
    },
  };
});

const { clientMocks } = vi.hoisted(() => ({
  clientMocks: {
    playTrackData: vi.fn(),
    recordSearchSelection: vi.fn().mockResolvedValue(undefined),
    search: vi.fn(),
    getPlaybackState: vi.fn(),
  },
}));

vi.mock("../services/overtuneClient", () => ({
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
      quickPicks: [],
      featuredAlbums: [],
      moodPlaylists: [],
      recentlyPlayed: [],
    }),
    getHomeFeed: vi.fn().mockResolvedValue({
      sections: [],
      isColdStart: true,
    }),
    getExplore: vi.fn().mockResolvedValue({
      moods: [],
      topTracks: [],
      newReleases: [],
    }),
    search: clientMocks.search,
    searchMore: vi.fn().mockResolvedValue({
      tracks: [],
      albums: [],
      artists: [],
      playlists: [],
      continuation: "",
    }),
    searchSuggestions: vi.fn().mockResolvedValue([]),
    listUserPlaylists: vi.fn().mockResolvedValue([]),
    listSavedAlbums: vi.fn().mockResolvedValue([]),
    getAccountStatus: vi.fn().mockResolvedValue({
      signedIn: false,
      sessionState: "signed_out",
      oauthConfigured: false,
      authInProgress: false,
      device: { id: "d1", name: "Mac", platform: "darwin", lastSeenAt: 0 },
      sync: { pendingCount: 0, lastSyncAt: 0 },
    }),
    getPlaybackState: clientMocks.getPlaybackState,
    playTrackData: clientMocks.playTrackData,
    recordSearchSelection: clientMocks.recordSearchSelection,
    subscribePlaybackState: vi.fn(() => () => {}),
    subscribeAudioLevels: vi.fn(() => () => {}),
    getAudioLevels: vi.fn().mockResolvedValue({ leftRms: 0, rightRms: 0, peak: 0, bands: [] }),
    getStreamingAuthStatus: vi.fn().mockResolvedValue({ authenticated: false, hasVisitorData: true }),
    getFlowSettings: vi.fn().mockResolvedValue({}),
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
    checkForUpdates: vi.fn(),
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

describe("SearchPage first-click playback", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    useUIStore.setState({
      activePage: "home",
      selectedId: null,
      searchQuery: "",
      history: [{ page: "home", selectedId: null }],
      historyIndex: 0,
    });
    clientMocks.getPlaybackState.mockResolvedValue({
      ...basePlaybackState,
      status: Status.StatusStopped,
      repeat: RepeatMode.RepeatOff,
      transition: TransitionMode.TransitionFlow,
    });
    clientMocks.search.mockResolvedValue({
      tracks: [mockTrackA, mockTrackB],
      albums: [],
      artists: [],
      playlists: [],
      continuation: "",
    });
    clientMocks.playTrackData.mockImplementation(async (track) => ({
      ...basePlaybackState,
      status: Status.StatusPlaying,
      currentTrack: track,
      durationMs: track.durationMs,
      queue: [track],
      queueIndex: 0,
      repeat: RepeatMode.RepeatOff,
      transition: TransitionMode.TransitionFlow,
    }));
  });

  it("starts playback on the very first click of a search result and preserves search results", async () => {
    render(<App />);

    // Navigate to Search
    fireEvent.click(screen.getByRole("button", { name: "Search" }));
    const input = await screen.findByLabelText("Search catalog");

    // Search for a song
    fireEvent.change(input, { target: { value: "Blinding Lights" } });

    // Wait for search results to render
    await waitFor(() => {
      expect(screen.getByRole("button", { name: "Play Blinding Lights" })).toBeInTheDocument();
    });

    // Click the search result ONCE
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Play Blinding Lights" }));
    });

    await waitFor(() => {
      expect(clientMocks.playTrackData).toHaveBeenCalledTimes(1);
    });
    expect(clientMocks.playTrackData).toHaveBeenCalledWith(mockTrackA, [mockTrackA]);

    // Search results and query must remain visible
    expect(useUIStore.getState().activePage).toBe("search");
    expect((screen.getByLabelText("Search catalog") as HTMLInputElement).value).toBe("Blinding Lights");
    expect(screen.getByRole("button", { name: "Play Starboy" })).toBeInTheDocument();
  });

  it("ignores stale playTrackData responses when rapidly clicking two different search results", async () => {
    let resolveFirst!: (val: unknown) => void;
    let resolveSecond!: (val: unknown) => void;
    clientMocks.playTrackData
      .mockImplementationOnce(
        () =>
          new Promise((res) => {
            resolveFirst = res;
          })
      )
      .mockImplementationOnce(
        () =>
          new Promise((res) => {
            resolveSecond = res;
          })
      );

    render(<App />);
    fireEvent.click(screen.getByRole("button", { name: "Search" }));
    const input = await screen.findByLabelText("Search catalog");
    fireEvent.change(input, { target: { value: "The Weeknd" } });

    await waitFor(() => {
      expect(screen.getByRole("button", { name: "Play Blinding Lights" })).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole("button", { name: "Play Blinding Lights" }));
    fireEvent.click(screen.getByRole("button", { name: "Play Starboy" }));

    expect(clientMocks.playTrackData).toHaveBeenCalledTimes(2);

    await act(async () => {
      resolveSecond({
        ...basePlaybackState,
        status: Status.StatusPlaying,
        currentTrack: mockTrackB,
        durationMs: mockTrackB.durationMs,
      });
    });

    // Resolve the older request AFTER the newer one; it must NOT overwrite Starboy.
    await act(async () => {
      resolveFirst({
        ...basePlaybackState,
        status: Status.StatusPlaying,
        currentTrack: mockTrackA,
        durationMs: mockTrackA.durationMs,
      });
    });

    // PlayerBar should still show Starboy, not Blinding Lights
    await waitFor(() => {
      const player = screen.getByRole("contentinfo", { name: "Player" });
      expect(player.textContent).toContain("Starboy");
      expect(player.textContent).not.toContain("Blinding Lights");
    });
  });

  it("preserves search results and starts playback on first click after navigating away and back", async () => {
    render(<App />);
    fireEvent.click(screen.getByRole("button", { name: "Search" }));
    const input = await screen.findByLabelText("Search catalog");
    fireEvent.change(input, { target: { value: "Blinding Lights" } });

    await waitFor(() => {
      expect(screen.getByRole("button", { name: "Play Blinding Lights" })).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole("button", { name: "Home" }));
    await waitFor(() => {
      expect(useUIStore.getState().activePage).toBe("home");
    });

    fireEvent.click(screen.getByRole("button", { name: "Search" }));
    await waitFor(() => {
      expect(screen.getByRole("button", { name: "Play Blinding Lights" })).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole("button", { name: "Play Blinding Lights" }));
    await waitFor(() => {
      expect(clientMocks.playTrackData).toHaveBeenCalledTimes(1);
    });
  });
});
