import {
  CURATED_ALBUMS,
  CURATED_HERO_TRACK,
  CURATED_ALL_TRACKS,
  CURATED_ARTISTS,
  CURATED_PLAYLISTS,
  CURATED_POPULAR_TRACKS,
  CURATED_RECENT_TRACKS,
  CURATED_TRACKS,
  findCuratedAlbum,
  findCuratedArtist,
  findCuratedPlaylist,
  findCuratedTrack,
} from "../data/midnightCatalog";
import type {
  Album,
  AppInfo,
  Artist,
  AudioLevels,
  AuthStatus,
  ExploreFeed,
  FlowSettings,
  HomeFeed,
  LyricsResult,
  PersonalizedHomeFeed,
  Playlist,
  RecommendationFeedbackRequest,
  ScanSummary,
  SearchResults,
  StreamingTelemetry,
  TasteProfile,
  Track,
} from "./overtuneClient";
import {
  CandidateSource,
  FeedEntityType,
} from "../../bindings/overtune/internal/recommendations/models";
import type { State as PlaybackState } from "../../bindings/overtune/internal/playback/models";
import {
  RepeatMode,
  Status,
  TransitionMode,
} from "../../bindings/overtune/internal/playback/models";

/**
 * The desktop app boots inside the Wails webview, which injects
 * `window._wails.flags` before any module runs. When that marker is absent
 * (plain `vite` / browser preview) every bound call is served by the
 * in-memory demo backend below so the interface stays fully interactive.
 */
export function isWailsRuntime(): boolean {
  if (typeof window === "undefined") return false;
  const host = window as unknown as {
    _wails?: { flags?: unknown; invoke?: unknown };
    wails?: unknown;
  };
  return Boolean(
    host.wails ||
      (host._wails && (host._wails.flags || host._wails.invoke)) ||
      window.location?.hostname === "wails.localhost"
  );
}

const REPEAT_ORDER: RepeatMode[] = [
  RepeatMode.RepeatOff,
  RepeatMode.RepeatAll,
  RepeatMode.RepeatOne,
];

let queueId = 0;

function createDemoBackend() {
  const likedIds = new Set<string>();
  let likedOrder: string[] = [];

  let playback: PlaybackState = {
    status: Status.StatusStopped,
    currentTrack: null,
    positionMs: 0,
    durationMs: 0,
    volume: 0.82,
    isMuted: false,
    shuffle: false,
    repeat: RepeatMode.RepeatOff,
    transition: TransitionMode.TransitionFlow,
    queue: [],
    queueMeta: [],
    queueIndex: -1,
    autoplayEnabled: true,
    autoplayStatus: "idle",
    audioEngineReady: true,
    buffering: false,
    lastError: "",
    flowStatus: "",
  };

  let userPlaylists: Playlist[] = [];
  let savedAlbums: Album[] = [];
  let savedArtists: Artist[] = [];
  let flowSettings: FlowSettings = {
    enabled: true,
    transitionDurationMs: 6000,
    beatMatching: true,
    harmonicMixing: true,
    tempoAdjustment: true,
    loudnessNormalization: true,
    avoidVocalOverlap: true,
  };

  const listeners = new Set<(state: PlaybackState) => void>();

  const withLike = (track: Track): Track => ({
    ...track,
    isLiked: likedIds.has(track.id),
  });

  const snapshot = (): PlaybackState => ({
    ...playback,
    currentTrack: playback.currentTrack ? withLike(playback.currentTrack) : null,
    queue: (playback.queue ?? []).map(withLike),
  });

  const emit = () => {
    const next = snapshot();
    listeners.forEach((listener) => listener(next));
    return next;
  };

  const hydratePlaylist = (playlist: Playlist): Playlist => ({
    ...playlist,
    tracks: (playlist.tracks ?? []).map(withLike),
  });

  const playTrackNow = (track: Track, queue: Track[]) => {
    const nextQueue = queue.length > 0 ? queue : [track];
    const idx = Math.max(
      0,
      nextQueue.findIndex((item) => item.id === track.id),
    );
    playback = {
      ...playback,
      status: Status.StatusPlaying,
      currentTrack: track,
      positionMs: 0,
      durationMs: track.durationMs || 0,
      queue: nextQueue,
      queueIndex: idx,
      buffering: false,
      lastError: "",
    };
    return emit();
  };

  const stepQueue = (delta: number) => {
    const queue = playback.queue ?? [];
    if (queue.length === 0) return emit();
    let index = playback.queueIndex + delta;
    if (index < 0) index = playback.repeat === RepeatMode.RepeatOff ? 0 : queue.length - 1;
    if (index >= queue.length) index = playback.repeat === RepeatMode.RepeatOff ? queue.length - 1 : 0;
    const track = queue[index];
    playback = {
      ...playback,
      status: Status.StatusPlaying,
      currentTrack: track,
      queueIndex: index,
      positionMs: 0,
      durationMs: track.durationMs || 0,
    };
    return emit();
  };

  return {
    // ---------------------------------------------------------------- catalog
    async getHome(): Promise<HomeFeed> {
      return {
        quickPicks: [
          CURATED_TRACKS.duskTillDawn,
          CURATED_TRACKS.perfect,
          CURATED_TRACKS.betterWithYou,
          CURATED_TRACKS.goldenHour,
          CURATED_TRACKS.everythingIWanted,
          CURATED_TRACKS.itWillBeOkay,
          CURATED_TRACKS.someoneLikeYou,
        ].map(withLike),
        featuredAlbums: CURATED_ALBUMS.map((album) => ({
          ...album,
          tracks: (album.tracks ?? []).map(withLike),
        })),
        moodPlaylists: CURATED_PLAYLISTS.map(hydratePlaylist),
        recentlyPlayed: CURATED_RECENT_TRACKS.map(withLike),
      };
    },

    async getExplore(): Promise<ExploreFeed> {
      return {
        moods: [
          { id: "mood-late-night", title: "Late Night Drive", accentColor: "#F0B994" },
          { id: "mood-falling", title: "Falling in Love", accentColor: "#E8A0A6" },
          { id: "mood-acoustic", title: "Acoustic Mornings", accentColor: "#E3B58F" },
          { id: "mood-midnight", title: "Midnight Memories", accentColor: "#B79CA8" },
          { id: "mood-vibes", title: "Good Vibes", accentColor: "#E79B71" },
          { id: "mood-sunrise", title: "Slow Sunrise", accentColor: "#D9B28E" },
        ],
        topTracks: CURATED_POPULAR_TRACKS.map(withLike),
        newReleases: CURATED_ALBUMS,
      };
    },

    async search(query: string): Promise<SearchResults> {
      const q = query.trim().toLowerCase();
      if (!q) {
        return { tracks: [], albums: [], artists: [], playlists: [], continuation: "" };
      }
      const match = (value: string) => value.toLowerCase().includes(q);
      return {
        tracks: CURATED_ALL_TRACKS.filter(
          (track) => match(track.title) || match(track.artistName),
        ).map(withLike),
        albums: CURATED_ALBUMS.filter(
          (album) => match(album.title) || match(album.artistName),
        ),
        artists: CURATED_ARTISTS.filter((artist) => match(artist.name)),
        playlists: CURATED_PLAYLISTS.filter(
          (playlist) => match(playlist.title) || match(playlist.description),
        ),
        continuation: "",
      };
    },

    async searchMore(): Promise<SearchResults> {
      return { tracks: [], albums: [], artists: [], playlists: [], continuation: "" };
    },

    async searchSuggestions(query: string): Promise<string[] | null> {
      const q = query.trim().toLowerCase();
      if (!q) return [];
      const pool = [
        ...CURATED_ARTISTS.map((artist) => artist.name),
        ...CURATED_ALL_TRACKS.map((track) => track.title),
        ...CURATED_PLAYLISTS.map((playlist) => playlist.title),
      ];
      return pool.filter((item) => item.toLowerCase().includes(q)).slice(0, 6);
    },

    async getAlbum(id: string): Promise<Album> {
      const album = findCuratedAlbum(id);
      if (!album) throw new Error("Album not found");
      return { ...album, tracks: (album.tracks ?? []).map(withLike) };
    },

    async getArtist(id: string): Promise<Artist> {
      const artist = findCuratedArtist(id);
      if (!artist) throw new Error("Artist not found");
      return {
        ...artist,
        topTracks: (artist.topTracks ?? []).map(withLike),
      };
    },

    async getPlaylist(id: string): Promise<Playlist> {
      const playlist = findCuratedPlaylist(id) ?? userPlaylists.find((p) => p.id === id);
      if (!playlist) throw new Error("Playlist not found");
      return hydratePlaylist(playlist);
    },

    // --------------------------------------------------------------- playback
    async getPlaybackState(): Promise<PlaybackState> {
      return snapshot();
    },

    async playTrack(trackId: string, queueIds: string[] = []): Promise<PlaybackState> {
      const track = findCuratedTrack(trackId);
      if (!track) return emit();
      const queue = queueIds
        .map((id) => findCuratedTrack(id))
        .filter((item): item is Track => Boolean(item));
      return playTrackNow(track, queue);
    },

    async playTrackData(track: Track, queue: Track[] = []): Promise<PlaybackState> {
      return playTrackNow(track, queue);
    },

    async startTrackRadio(track: Track): Promise<PlaybackState> {
      const queue = [
        track,
        ...CURATED_POPULAR_TRACKS.filter((item) => item.id !== track.id),
      ];
      return playTrackNow(track, queue);
    },

    async getAudioLevels(): Promise<AudioLevels> {
      return {
        leftRms: 0,
        rightRms: 0,
        peak: 0,
        bands: Array.from({ length: 12 }, () => 0),
      };
    },

    async playQueueIndex(index: number): Promise<PlaybackState> {
      const queue = playback.queue ?? [];
      const track = queue[index];
      if (!track) return emit();
      playback = {
        ...playback,
        status: Status.StatusPlaying,
        currentTrack: track,
        queueIndex: index,
        positionMs: 0,
        durationMs: track.durationMs || 0,
      };
      return emit();
    },

    async reorderQueue(fromIndex: number, toIndex: number): Promise<PlaybackState> {
      const queue = [...(playback.queue ?? [])];
      if (
        fromIndex < 0 ||
        toIndex < 0 ||
        fromIndex >= queue.length ||
        toIndex >= queue.length
      ) {
        return emit();
      }
      const currentId = playback.currentTrack?.id;
      const [moved] = queue.splice(fromIndex, 1);
      queue.splice(toIndex, 0, moved);
      playback = {
        ...playback,
        queue,
        queueIndex: currentId ? queue.findIndex((item) => item.id === currentId) : playback.queueIndex,
      };
      return emit();
    },

    async playNextTrack(track: Track): Promise<PlaybackState> {
      const queue = [...(playback.queue ?? [])];
      const insertAt = Math.min(queue.length, playback.queueIndex + 1);
      queue.splice(Math.max(0, insertAt), 0, track);
      playback = { ...playback, queue };
      return emit();
    },

    async addTrackDataToQueue(track: Track): Promise<PlaybackState> {
      playback = { ...playback, queue: [...(playback.queue ?? []), track] };
      return emit();
    },

    async togglePlayPause(): Promise<PlaybackState> {
      if (!playback.currentTrack) {
        return playTrackNow(CURATED_TRACKS.perfect, [...CURATED_POPULAR_TRACKS]);
      }
      playback = {
        ...playback,
        status:
          playback.status === Status.StatusPlaying
            ? Status.StatusPaused
            : Status.StatusPlaying,
      };
      return emit();
    },

    async nextTrack(): Promise<PlaybackState> {
      return stepQueue(1);
    },

    async previousTrack(): Promise<PlaybackState> {
      if (playback.positionMs > 3000) {
        playback = { ...playback, positionMs: 0 };
        return emit();
      }
      return stepQueue(-1);
    },

    async seek(positionMs: number): Promise<PlaybackState> {
      const clamped = Math.max(0, Math.min(positionMs, playback.durationMs || 0));
      playback = { ...playback, positionMs: clamped };
      return emit();
    },

    async setVolume(volume: number): Promise<PlaybackState> {
      playback = {
        ...playback,
        volume: Math.max(0, Math.min(1, volume)),
        isMuted: false,
      };
      return emit();
    },

    async toggleMute(): Promise<PlaybackState> {
      playback = { ...playback, isMuted: !playback.isMuted };
      return emit();
    },

    async toggleShuffle(): Promise<PlaybackState> {
      playback = { ...playback, shuffle: !playback.shuffle };
      return emit();
    },

    async cycleRepeat(): Promise<PlaybackState> {
      const idx = REPEAT_ORDER.indexOf(playback.repeat);
      const next = REPEAT_ORDER[(idx + 1) % REPEAT_ORDER.length];
      playback = { ...playback, repeat: next };
      return emit();
    },

    async setTransitionMode(mode: string): Promise<PlaybackState> {
      playback = { ...playback, transition: mode as TransitionMode };
      return emit();
    },

    async addToQueue(trackId: string): Promise<PlaybackState> {
      const track = findCuratedTrack(trackId);
      if (!track) return emit();
      playback = { ...playback, queue: [...(playback.queue ?? []), track] };
      return emit();
    },

    async removeFromQueue(index: number): Promise<PlaybackState> {
      const queue = [...(playback.queue ?? [])];
      if (index < 0 || index >= queue.length) return emit();
      queue.splice(index, 1);
      playback = {
        ...playback,
        queue,
        queueIndex: Math.max(0, Math.min(playback.queueIndex, queue.length - 1)),
      };
      return emit();
    },

    async clearQueue(): Promise<PlaybackState> {
      playback = { ...playback, queue: [], queueIndex: -1 };
      return emit();
    },

    // ---------------------------------------------------------------- library
    async toggleLike(trackId: string): Promise<Track> {
      if (likedIds.has(trackId)) {
        likedIds.delete(trackId);
        likedOrder = likedOrder.filter((id) => id !== trackId);
      } else {
        likedIds.add(trackId);
        likedOrder = [trackId, ...likedOrder];
      }
      const track = findCuratedTrack(trackId);
      return track
        ? withLike(track)
        : { ...CURATED_HERO_TRACK, id: trackId, isLiked: likedIds.has(trackId) };
    },

    async toggleLikeTrack(track: Track): Promise<Track> {
      await this.toggleLike(track.id);
      return withLike(track);
    },

    async listLikedTracks(): Promise<Track[] | null> {
      const ordered = likedOrder
        .map((id) => findCuratedTrack(id))
        .filter((item): item is Track => Boolean(item));
      return ordered.map(withLike);
    },

    async reorderLikedTracks(fromIndex: number, toIndex: number): Promise<void> {
      if (
        fromIndex < 0 ||
        toIndex < 0 ||
        fromIndex >= likedOrder.length ||
        toIndex >= likedOrder.length
      ) {
        return;
      }
      const [moved] = likedOrder.splice(fromIndex, 1);
      likedOrder.splice(toIndex, 0, moved);
    },

    async listAllLibraryTracks(): Promise<Track[] | null> {
      return CURATED_ALL_TRACKS.map(withLike);
    },

    async listRecentHistory(): Promise<Track[] | null> {
      return CURATED_RECENT_TRACKS.map(withLike);
    },

    // ------------------------------------------------------------- flow/lyrics
    async getFlowSettings(): Promise<FlowSettings> {
      return { ...flowSettings };
    },

    async updateFlowSettings(settings: FlowSettings): Promise<FlowSettings> {
      flowSettings = { ...settings };
      return { ...flowSettings };
    },

    async getLyrics(trackId: string): Promise<LyricsResult> {
      const track = findCuratedTrack(trackId);
      if (!track) {
        return {
          trackId,
          plainLyrics: "",
          lines: [],
          isSynced: false,
          source: "none",
          available: false,
        };
      }
      const lines = [
        { timeMs: 12_000, text: "Streetlights blur into gold" },
        { timeMs: 34_000, text: "Every hour feels borrowed" },
        { timeMs: 58_000, text: "You hum along to the radio" },
        { timeMs: 82_000, text: "And the whole night slows down" },
        { timeMs: 107_000, text: "Every moment with you feels like the perfect song" },
        { timeMs: 138_000, text: "Hold on to this one" },
        { timeMs: 176_000, text: "Let the city fade to black" },
        { timeMs: 212_000, text: "We're exactly where we belong" },
      ];
      return {
        trackId,
        plainLyrics: lines.map((line) => line.text).join("\n"),
        lines,
        isSynced: true,
        source: "overtune-preview",
        available: true,
      };
    },

    // ------------------------------------------------------------------ local
    async scanLocalFolder(): Promise<ScanSummary> {
      return { scannedFiles: 0, addedTracks: 0, missingFiles: 0 };
    },

    async selectAndScanLocalFolder(): Promise<ScanSummary> {
      return { scannedFiles: 0, addedTracks: 0, missingFiles: 0 };
    },

    async listLocalTracks(): Promise<Track[] | null> {
      return [];
    },

    async listLocalFolders(): Promise<string[] | null> {
      return [];
    },

    // -------------------------------------------------------------- playlists
    async createPlaylist(title: string, description: string): Promise<Playlist> {
      const playlist: Playlist = {
        id: `pl-demo-${Date.now()}-${queueId++}`,
        title,
        description,
        artworkUrl: "",
        trackCount: 0,
        accentColor: "#F0B994",
        tracks: [],
      };
      userPlaylists = [playlist, ...userPlaylists];
      return playlist;
    },

    async addTrackToPlaylist(playlistId: string, track: Track): Promise<void> {
      userPlaylists = userPlaylists.map((playlist) =>
        playlist.id === playlistId
          ? {
              ...playlist,
              tracks: [...(playlist.tracks ?? []), track],
              trackCount: (playlist.tracks ?? []).length + 1,
            }
          : playlist,
      );
    },

    async removeTrackFromPlaylist(playlistId: string, position: number): Promise<void> {
      userPlaylists = userPlaylists.map((playlist) => {
        if (playlist.id !== playlistId) return playlist;
        const tracks = [...(playlist.tracks ?? [])];
        tracks.splice(position, 1);
        return { ...playlist, tracks, trackCount: tracks.length };
      });
    },

    async reorderPlaylistTracks(
      playlistId: string,
      fromIndex: number,
      toIndex: number,
    ): Promise<void> {
      userPlaylists = userPlaylists.map((playlist) => {
        if (playlist.id !== playlistId) return playlist;
        const tracks = [...(playlist.tracks ?? [])];
        if (
          fromIndex < 0 ||
          toIndex < 0 ||
          fromIndex >= tracks.length ||
          toIndex >= tracks.length
        ) {
          return playlist;
        }
        const [moved] = tracks.splice(fromIndex, 1);
        tracks.splice(toIndex, 0, moved);
        return { ...playlist, tracks };
      });
    },

    async renamePlaylist(
      playlistId: string,
      title: string,
      description: string,
    ): Promise<void> {
      userPlaylists = userPlaylists.map((playlist) =>
        playlist.id === playlistId ? { ...playlist, title, description } : playlist,
      );
    },

    async deletePlaylist(playlistId: string): Promise<void> {
      userPlaylists = userPlaylists.filter((playlist) => playlist.id !== playlistId);
    },

    async listUserPlaylists(): Promise<Playlist[] | null> {
      return userPlaylists;
    },

    async toggleSaveAlbum(album: Album): Promise<boolean> {
      const wasSaved = savedAlbums.some((item) => item.id === album.id);
      if (wasSaved) {
        savedAlbums = savedAlbums.filter((item) => item.id !== album.id);
      } else {
        savedAlbums = [...savedAlbums, album];
      }
      return !wasSaved;
    },

    async isAlbumSaved(albumId: string): Promise<boolean> {
      return savedAlbums.some((album) => album.id === albumId);
    },

    async listSavedAlbums(): Promise<Album[] | null> {
      return savedAlbums;
    },

    async toggleFollowArtist(artist: Artist): Promise<boolean> {
      const wasFollowing = savedArtists.some((item) => item.id === artist.id);
      if (wasFollowing) {
        savedArtists = savedArtists.filter((item) => item.id !== artist.id);
      } else {
        savedArtists = [...savedArtists, artist];
      }
      return !wasFollowing;
    },

    async isArtistSaved(artistId: string): Promise<boolean> {
      return savedArtists.some((artist) => artist.id === artistId);
    },

    async listSavedArtists(): Promise<Artist[] | null> {
      return savedArtists;
    },

    // -------------------------------------------------------------- streaming
    async getStreamingTelemetry(): Promise<StreamingTelemetry> {
      return {
        dnsMs: 0,
        connectMs: 0,
        tlsMs: 0,
        ttfbMs: 0,
        streamResolutionMs: 0,
        timeToFirstPcmMs: 0,
        timeToFirstAudibleMs: 0,
        networkThroughputBps: 0,
        encodedBufferBytes: 0,
        encodedBufferCap: 0,
        pcmBufferSamples: 0,
        pcmBufferCap: 0,
        decoderThroughputX: 0,
        underrunCount: 0,
        trackSwitchLatencyMs: 0,
        cacheHit: false,
      };
    },

    async setStreamingAuth(): Promise<AuthStatus> {
      return { authenticated: true, hasVisitorData: true };
    },

    async clearStreamingAuth(): Promise<AuthStatus> {
      return { authenticated: false, hasVisitorData: true };
    },

    async getStreamingAuthStatus(): Promise<AuthStatus> {
      return { authenticated: false, hasVisitorData: true };
    },

    async getHomeFeed(): Promise<PersonalizedHomeFeed> {
      const now = Math.floor(Date.now() / 1000);
      return {
        generatedAt: now,
        profileVersion: 1,
        isColdStart: false,
        fromCache: false,
        stale: false,
        sections: [
          {
            id: "made_for_you",
            title: "Made For You",
            subtitle: "Personalized from your listening, likes, and searches",
            type: FeedEntityType.FeedEntityTrack,
            generatedAt: now,
            expiresAt: now + 1200,
            items: CURATED_POPULAR_TRACKS.slice(0, 6).map((t) => ({
              stableId: t.id,
              entityType: FeedEntityType.FeedEntityTrack,
              score: 0.9,
              reason: "Recommended for your taste",
              source: CandidateSource.SourceLibrary,
              track: withLike(t),
              album: null,
              artist: null,
            })),
          },
          {
            id: "your_rotation",
            title: "Your Rotation",
            subtitle: "Tracks you keep coming back to",
            type: FeedEntityType.FeedEntityTrack,
            generatedAt: now,
            expiresAt: now + 1200,
            items: CURATED_RECENT_TRACKS.slice(0, 5).map((t) => ({
              stableId: t.id,
              entityType: FeedEntityType.FeedEntityTrack,
              score: 0.8,
              reason: "In your recent rotation",
              source: CandidateSource.SourceLibrary,
              track: withLike(t),
              album: null,
              artist: null,
            })),
          },
        ],
      };
    },

    async getTasteProfile(): Promise<TasteProfile> {
      return {
        version: 1,
        isColdStart: true,
        totalEvents: 0,
        likedCount: likedIds.size,
        searchCount: 0,
        topGenres: [],
        topArtists: [],
        topLanguages: [],
        topAlbums: [],
        discoveryGenres: [],
        computedAt: Math.floor(Date.now() / 1000),
      };
    },

    async submitRecommendationFeedback(_req: RecommendationFeedbackRequest): Promise<void> {},

    async getAppInfo(): Promise<AppInfo> {
      return {
        name: "Overtune",
        version: "0.1.0",
        phase: "Preview",
        catalogSource: "overtune-preview",
        audioEngineReady: false,
        streamingReady: false,
      };
    },

    // ---------------------------------------------------------------- events
    subscribePlaybackState(handler: (state: PlaybackState) => void) {
      listeners.add(handler);
      return () => {
        listeners.delete(handler);
      };
    },
  };
}

export type DemoBackend = ReturnType<typeof createDemoBackend>;

let singleton: DemoBackend | null = null;

export function getDemoBackend(): DemoBackend {
  if (!singleton) singleton = createDemoBackend();
  return singleton;
}
