import { Events } from "@wailsio/runtime";
import * as AppBindings from "../../bindings/overtune/internal/app/service";
import type { AppInfo } from "../../bindings/overtune/internal/app/models";
import type {
  Album,
  Artist,
  ArtistCredit,
  ExploreFeed,
  HomeFeed,
  Playlist,
  SearchResults,
  Track,
} from "../../bindings/overtune/internal/catalog/models";
import type { State as PlaybackState } from "../../bindings/overtune/internal/playback/models";
import type { FlowSettings } from "../../bindings/overtune/internal/transition/models";
import type { LyricsResult } from "../../bindings/overtune/internal/lyrics/models";
import type { ScanSummary } from "../../bindings/overtune/internal/library/models";
import type { AuthStatus } from "../../bindings/overtune/internal/providers/youtube/models";
import type { AudioLevels, StreamingTelemetry } from "../../bindings/overtune/internal/audio/models";
import {
  SessionState,
  type AccountStatus,
  type DeviceInfo,
  type SyncStatus,
  type UserProfile,
} from "../../bindings/overtune/internal/auth/models";
import type {
  DiscoveryCollection,
  DiscoveryOption,
  DiscoveryResponse,
  DiscoveryTaxonomy,
} from "../../bindings/overtune/internal/discovery/models";
import type {
  FeedItem,
  FeedSection,
  PersonalizedHomeFeed,
  RecommendationFeedbackRequest,
  TasteDimensionScore,
  TasteProfile,
} from "../../bindings/overtune/internal/recommendations/models";
import {
  NativePermissionState,
  UpdatePhase,
  type NotificationPreferences as UpdateNotificationPreferences,
  type NotificationState as UpdateNotificationState,
  type UpdateStatus,
} from "../../bindings/overtune/internal/updater/models";
import { getDemoBackend, isWailsRuntime } from "./demoBackend";

export type {
  AccountStatus,
  AppInfo,
  Album,
  Artist,
  ArtistCredit,
  AudioLevels,
  AuthStatus,
  DeviceInfo,
  DiscoveryCollection,
  DiscoveryOption,
  DiscoveryResponse,
  DiscoveryTaxonomy,
  ExploreFeed,
  FeedItem,
  FeedSection,
  FlowSettings,
  HomeFeed,
  LyricsResult,
  PersonalizedHomeFeed,
  Playlist,
  RecommendationFeedbackRequest,
  StreamingTelemetry,
  ScanSummary,
  SyncStatus,
  TasteDimensionScore,
  TasteProfile,
  SearchResults,
  Track,
  PlaybackState,
  UpdateNotificationPreferences,
  UpdateNotificationState,
  UpdateStatus,
  UserProfile,
};
export { NativePermissionState, UpdatePhase };

/**
 * When the UI runs inside the Wails webview every call is forwarded to the Go
 * backend exactly as before. When it is opened in a plain browser (vite dev
 * server, preview builds, design review) the in-memory demo backend keeps the
 * entire interface interactive using the curated preview catalog.
 */
const demo = () => getDemoBackend();
const isDemo = () => !isWailsRuntime();

export const overtuneClient = {
  getAppInfo: () =>
    isDemo() ? demo().getAppInfo() : AppBindings.GetAppInfo(),
  getHome: () =>
    isDemo() ? demo().getHome() : AppBindings.GetHome(),
  getExplore: () =>
    isDemo() ? demo().getExplore() : AppBindings.GetExplore(),
  getDiscoveryTaxonomy: (): Promise<DiscoveryTaxonomy> =>
    isDemo()
      ? Promise.resolve({
          languages: [
            { id: "all", label: "All Languages" },
            { id: "english", label: "English" },
            { id: "hindi", label: "Hindi" },
            { id: "spanish", label: "Spanish" },
            { id: "korean", label: "Korean" },
            { id: "japanese", label: "Japanese" },
            { id: "punjabi", label: "Punjabi" },
          ],
          moods: [
            { id: "all", label: "All Moods" },
            { id: "romantic", label: "Romantic" },
            { id: "chill", label: "Chill" },
            { id: "energetic", label: "Energetic" },
            { id: "melancholic", label: "Melancholic" },
            { id: "focus", label: "Focus" },
            { id: "late-night", label: "Late Night" },
          ],
          genres: [
            { id: "all", label: "All Genres" },
            { id: "pop", label: "Pop" },
            { id: "k-pop", label: "K-Pop" },
            { id: "j-pop", label: "J-Pop" },
            { id: "latin-pop", label: "Latin Pop" },
            { id: "bollywood", label: "Bollywood" },
          ],
        })
      : AppBindings.GetDiscoveryTaxonomy(),
  discoverGlobal: async (
    language: string,
    mood: string,
    genre: string
  ): Promise<DiscoveryResponse> => {
    if (!isDemo()) {
      return AppBindings.DiscoverGlobal(language, mood, genre);
    }
    const home = await demo().getHome();
    return {
      language,
      mood,
      genre,
      partial: false,
      usedFallback: false,
      collections: (home.moodPlaylists ?? []).map((pl) => ({
        id: pl.id,
        title: pl.title,
        subtitle: pl.description,
        artworkUrl: pl.artworkUrl,
        playlist: pl,
      })),
    };
  },
  search: (query: string) =>
    isDemo() ? demo().search(query) : AppBindings.Search(query),
  searchMore: (query: string, continuation: string) =>
    isDemo()
      ? demo().searchMore()
      : AppBindings.SearchMore(query, continuation),
  searchSuggestions: (query: string) =>
    isDemo() ? demo().searchSuggestions(query) : AppBindings.SearchSuggestions(query),
  startTrackRadio: (track: Track) =>
    isDemo() ? demo().startTrackRadio(track) : AppBindings.StartTrackRadio(track),
  getAudioLevels: () =>
    isDemo() ? demo().getAudioLevels() : AppBindings.GetAudioLevels(),
  getAlbum: (id: string) =>
    isDemo() ? demo().getAlbum(id) : AppBindings.GetAlbum(id),
  getArtist: (id: string) =>
    isDemo() ? demo().getArtist(id) : AppBindings.GetArtist(id),
  getPlaylist: (id: string) =>
    isDemo() ? demo().getPlaylist(id) : AppBindings.GetPlaylist(id),
  getPlaybackState: () =>
    isDemo() ? demo().getPlaybackState() : AppBindings.GetPlaybackState(),
  playTrack: (trackId: string, queueIds: string[] = []) =>
    isDemo()
      ? demo().playTrack(trackId, queueIds)
      : AppBindings.PlayTrack(trackId, queueIds),
  playTrackData: (track: Track, queue: Track[] = []) =>
    isDemo()
      ? demo().playTrackData(track, queue)
      : AppBindings.PlayTrackData(track, queue),
  playQueueIndex: (index: number) =>
    isDemo() ? demo().playQueueIndex(index) : AppBindings.PlayQueueIndex(index),
  reorderQueue: (fromIndex: number, toIndex: number) =>
    isDemo()
      ? demo().reorderQueue(fromIndex, toIndex)
      : AppBindings.ReorderQueue(fromIndex, toIndex),
  playNextTrack: (track: Track) =>
    isDemo() ? demo().playNextTrack(track) : AppBindings.PlayNextTrack(track),
  addTrackDataToQueue: (track: Track) =>
    isDemo()
      ? demo().addTrackDataToQueue(track)
      : AppBindings.AddTrackDataToQueue(track),
  togglePlayPause: () =>
    isDemo() ? demo().togglePlayPause() : AppBindings.TogglePlayPause(),
  nextTrack: () =>
    isDemo() ? demo().nextTrack() : AppBindings.NextTrack(),
  previousTrack: () =>
    isDemo() ? demo().previousTrack() : AppBindings.PreviousTrack(),
  seek: (positionMs: number) =>
    isDemo() ? demo().seek(positionMs) : AppBindings.SeekTo(positionMs),
  setVolume: (volume: number) =>
    isDemo() ? demo().setVolume(volume) : AppBindings.SetVolume(volume),
  toggleMute: () =>
    isDemo() ? demo().toggleMute() : AppBindings.ToggleMute(),
  toggleShuffle: () =>
    isDemo() ? demo().toggleShuffle() : AppBindings.ToggleShuffle(),
  cycleRepeat: () =>
    isDemo() ? demo().cycleRepeat() : AppBindings.CycleRepeat(),
  setTransitionMode: (mode: string) =>
    isDemo()
      ? demo().setTransitionMode(mode)
      : AppBindings.SetTransitionMode(mode),
  setAutoplayEnabled: (enabled: boolean) =>
    isDemo()
      ? demo().getPlaybackState()
      : AppBindings.SetAutoplayEnabled(enabled),
  dismissRecommendation: (track: Track, queueIndex: number) =>
    isDemo()
      ? demo().removeFromQueue(queueIndex)
      : AppBindings.DismissRecommendation(track, queueIndex),
  dislikeTrack: (track: Track) =>
    isDemo() ? Promise.resolve() : AppBindings.DislikeTrack(track),
  addToQueue: (trackId: string) =>
    isDemo() ? demo().addToQueue(trackId) : AppBindings.AddToQueue(trackId),
  removeFromQueue: (index: number) =>
    isDemo() ? demo().removeFromQueue(index) : AppBindings.RemoveFromQueue(index),
  clearQueue: () =>
    isDemo() ? demo().clearQueue() : AppBindings.ClearQueue(),
  toggleLike: (trackId: string) =>
    isDemo() ? demo().toggleLike(trackId) : AppBindings.ToggleLike(trackId),
  toggleLikeTrack: (track: Track) =>
    isDemo() ? demo().toggleLikeTrack(track) : AppBindings.ToggleLikeTrack(track),
  listLikedTracks: () =>
    isDemo() ? demo().listLikedTracks() : AppBindings.ListLikedTracks(),
  reorderLikedTracks: (fromIndex: number, toIndex: number) =>
    isDemo()
      ? demo().reorderLikedTracks(fromIndex, toIndex)
      : AppBindings.ReorderLikedTracks(fromIndex, toIndex),
  listAllLibraryTracks: () =>
    isDemo() ? demo().listAllLibraryTracks() : AppBindings.ListAllLibraryTracks(),
  listRecentHistory: () =>
    isDemo() ? demo().listRecentHistory() : AppBindings.ListRecentHistory(),
  getFlowSettings: () =>
    isDemo() ? demo().getFlowSettings() : AppBindings.GetFlowSettings(),
  updateFlowSettings: (settings: FlowSettings) =>
    isDemo()
      ? demo().updateFlowSettings(settings)
      : AppBindings.UpdateFlowSettings(settings),
  getLyrics: (trackId: string) =>
    isDemo() ? demo().getLyrics(trackId) : AppBindings.GetLyrics(trackId),
  scanLocalFolder: (folderPath: string) =>
    isDemo()
      ? demo().scanLocalFolder()
      : AppBindings.ScanLocalFolder(folderPath),
  selectAndScanLocalFolder: () =>
    isDemo()
      ? demo().selectAndScanLocalFolder()
      : AppBindings.SelectAndScanLocalFolder(),
  listLocalTracks: () =>
    isDemo() ? demo().listLocalTracks() : AppBindings.ListLocalTracks(),
  listLocalFolders: () =>
    isDemo() ? demo().listLocalFolders() : AppBindings.ListLocalFolders(),
  createPlaylist: (title: string, description: string) =>
    isDemo()
      ? demo().createPlaylist(title, description)
      : AppBindings.CreatePlaylist(title, description),
  addTrackToPlaylist: (playlistId: string, track: Track) =>
    isDemo()
      ? demo().addTrackToPlaylist(playlistId, track)
      : AppBindings.AddTrackToPlaylist(playlistId, track),
  removeTrackFromPlaylist: (
    playlistId: string,
    position: number,
  ) =>
    isDemo()
      ? demo().removeTrackFromPlaylist(playlistId, position)
      : AppBindings.RemoveTrackFromPlaylist(playlistId, position),
  reorderPlaylistTracks: (
    playlistId: string,
    fromIndex: number,
    toIndex: number,
  ) =>
    isDemo()
      ? demo().reorderPlaylistTracks(playlistId, fromIndex, toIndex)
      : AppBindings.ReorderPlaylistTracks(playlistId, fromIndex, toIndex),
  renamePlaylist: (
    playlistId: string,
    title: string,
    description: string,
  ) =>
    isDemo()
      ? demo().renamePlaylist(playlistId, title, description)
      : AppBindings.RenamePlaylist(playlistId, title, description),
  deletePlaylist: (playlistId: string) =>
    isDemo()
      ? demo().deletePlaylist(playlistId)
      : AppBindings.DeletePlaylist(playlistId),
  listUserPlaylists: () =>
    isDemo() ? demo().listUserPlaylists() : AppBindings.ListUserPlaylists(),
  toggleSaveAlbum: (album: Album) =>
    isDemo() ? demo().toggleSaveAlbum(album) : AppBindings.ToggleSaveAlbum(album),
  isAlbumSaved: (albumId: string) =>
    isDemo() ? demo().isAlbumSaved(albumId) : AppBindings.IsAlbumSaved(albumId),
  listSavedAlbums: () =>
    isDemo() ? demo().listSavedAlbums() : AppBindings.ListSavedAlbums(),
  toggleFollowArtist: (artist: Artist) =>
    isDemo()
      ? demo().toggleFollowArtist(artist)
      : AppBindings.ToggleFollowArtist(artist),
  isArtistSaved: (artistId: string) =>
    isDemo() ? demo().isArtistSaved(artistId) : AppBindings.IsArtistSaved(artistId),
  listSavedArtists: () =>
    isDemo() ? demo().listSavedArtists() : AppBindings.ListSavedArtists(),
  getStreamingTelemetry: () =>
    isDemo()
      ? demo().getStreamingTelemetry()
      : AppBindings.GetStreamingTelemetry(),
  setStreamingAuth: (cookie: string) =>
    isDemo()
      ? demo().setStreamingAuth()
      : AppBindings.SetStreamingAuth(cookie),
  clearStreamingAuth: () =>
    isDemo() ? demo().clearStreamingAuth() : AppBindings.ClearStreamingAuth(),
  getStreamingAuthStatus: () =>
    isDemo()
      ? demo().getStreamingAuthStatus()
      : AppBindings.GetStreamingAuthStatus(),
  getHomeFeed: () =>
    isDemo() ? demo().getHomeFeed() : AppBindings.GetHomeFeed(),
  refreshHomeFeed: () =>
    isDemo() ? demo().getHomeFeed() : AppBindings.RefreshHomeFeed(),
  getTasteProfile: () =>
    isDemo() ? demo().getTasteProfile() : AppBindings.GetTasteProfile(),
  submitRecommendationFeedback: (req: RecommendationFeedbackRequest) =>
    isDemo()
      ? demo().submitRecommendationFeedback(req)
      : AppBindings.SubmitRecommendationFeedback(req),
  recordSearchSelection: (
    query: string,
    selectedId: string,
    selectedType: string,
    artistId: string,
    artistName: string,
    albumId: string,
    albumTitle: string
  ) =>
    isDemo()
      ? Promise.resolve()
      : AppBindings.RecordSearchSelection(
          query,
          selectedId,
          selectedType,
          artistId,
          artistName,
          albumId,
          albumTitle
        ),
  clearListeningHistory: () =>
    isDemo() ? Promise.resolve() : AppBindings.ClearListeningHistory(),
  resetTasteProfile: () =>
    isDemo() ? Promise.resolve() : AppBindings.ResetTasteProfile(),
  refreshRecommendationProfile: () =>
    isDemo()
      ? demo().getHomeFeed()
      : AppBindings.RefreshRecommendationProfile(),
  getAccountStatus: (): Promise<AccountStatus> =>
    isDemo()
      ? Promise.resolve({
          signedIn: false,
          sessionState: SessionState.SessionStateSignedOut,
          oauthConfigured: false,
          authInProgress: false,
          device: {
            id: "browser-preview",
            name: "Browser Preview",
            platform: "web",
            lastSeenAt: 0,
          },
          sync: { pendingCount: 0, lastSyncAt: 0 },
        })
      : AppBindings.GetAccountStatus(),
  signInWithGoogle: (): Promise<AccountStatus> =>
    isDemo()
      ? Promise.reject(new Error("Google sign-in requires the desktop Wails runtime"))
      : AppBindings.SignInWithGoogle(),
  cancelGoogleSignIn: (): Promise<void> =>
    isDemo() ? Promise.resolve() : AppBindings.CancelGoogleSignIn(),
  signOutGoogle: (): Promise<AccountStatus> =>
    isDemo()
      ? Promise.resolve({
          signedIn: false,
          sessionState: SessionState.SessionStateSignedOut,
          oauthConfigured: false,
          authInProgress: false,
          device: {
            id: "browser-preview",
            name: "Browser Preview",
            platform: "web",
            lastSeenAt: 0,
          },
          sync: { pendingCount: 0, lastSyncAt: 0 },
        })
      : AppBindings.SignOutGoogle(),
  syncAccountNow: (): Promise<SyncStatus> =>
    isDemo()
      ? Promise.resolve({ pendingCount: 0, lastSyncAt: 0 })
      : AppBindings.SyncAccountNow(),
  subscribePlaybackState: (handler: (state: PlaybackState) => void) => {
    if (isDemo()) {
      return demo().subscribePlaybackState(handler);
    }
    const off = Events.On("playback:state", (ev: { data: PlaybackState }) => {
      if (ev?.data) {
        handler(ev.data);
      }
    });
    return () => {
      if (typeof off === "function") {
        off();
      }
    };
  },
  subscribeAudioLevels: (handler: (levels: AudioLevels) => void) => {
    if (isDemo()) {
      return () => {};
    }
    const off = Events.On("audio:levels", (ev: { data: AudioLevels }) => {
      if (ev?.data) {
        handler(ev.data);
      }
    });
    return () => {
      if (typeof off === "function") {
        off();
      }
    };
  },
  getUpdateStatus: (): Promise<UpdateStatus> =>
    isDemo()
      ? Promise.resolve({
          phase: UpdatePhase.PhaseIdle,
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
        })
      : AppBindings.GetUpdateStatus(),
  checkForUpdates: (force = false): Promise<UpdateStatus> =>
    isDemo()
      ? Promise.resolve({
          phase: UpdatePhase.PhaseUpToDate,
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
          lastCheckedAt: Math.floor(Date.now() / 1000),
          canAutoInstall: false,
        })
      : AppBindings.CheckForUpdates(force),
  downloadUpdate: (): Promise<UpdateStatus> =>
    isDemo()
      ? Promise.reject(new Error("Updates require the desktop Wails runtime"))
      : AppBindings.DownloadUpdate(),
  installStagedUpdate: (): Promise<void> =>
    isDemo()
      ? Promise.reject(new Error("Updates require the desktop Wails runtime"))
      : AppBindings.InstallStagedUpdate(),
  subscribeUpdateStatus: (handler: (status: UpdateStatus) => void) => {
    if (isDemo()) {
      return () => {};
    }
    const off = Events.On("updater:status", (ev: { data: UpdateStatus }) => {
      if (ev?.data) {
        handler(ev.data);
      }
    });
    return () => {
      if (typeof off === "function") {
        off();
      }
    };
  },
  getUpdateNotificationState: (): Promise<UpdateNotificationState> =>
    isDemo()
      ? Promise.resolve({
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
            nativePermission: NativePermissionState.PermissionNotRequested,
          },
        })
      : AppBindings.GetUpdateNotificationState(),
  remindUpdateLater: (): Promise<UpdateNotificationState> =>
    isDemo()
      ? overtuneClient.getUpdateNotificationState()
      : AppBindings.RemindUpdateLater(),
  dismissUpdateNotification: (): Promise<UpdateNotificationState> =>
    isDemo()
      ? overtuneClient.getUpdateNotificationState()
      : AppBindings.DismissUpdateNotification(),
  setUpdateNotificationPrefs: (
    inAppEnabled: boolean,
    nativeEnabled: boolean
  ): Promise<UpdateNotificationState> =>
    isDemo()
      ? overtuneClient.getUpdateNotificationState()
      : AppBindings.SetUpdateNotificationPrefs(inAppEnabled, nativeEnabled),
  requestNativeNotificationPermission: (): Promise<UpdateNotificationState> =>
    isDemo()
      ? overtuneClient.getUpdateNotificationState()
      : AppBindings.RequestNativeNotificationPermission(),
  subscribeUpdateNotification: (
    handler: (state: UpdateNotificationState) => void
  ) => {
    if (isDemo()) {
      return () => {};
    }
    const off = Events.On(
      "updater:notification",
      (ev: { data: UpdateNotificationState }) => {
        if (ev?.data) {
          handler(ev.data);
        }
      }
    );
    return () => {
      if (typeof off === "function") {
        off();
      }
    };
  },
  subscribeUpdaterOpen: (handler: (version: string) => void) => {
    if (isDemo()) {
      return () => {};
    }
    const off = Events.On("updater:open", (ev: { data: string }) => {
      handler(ev?.data ?? "");
    });
    return () => {
      if (typeof off === "function") {
        off();
      }
    };
  },
};
