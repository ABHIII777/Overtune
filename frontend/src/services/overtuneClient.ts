import { Events } from "@wailsio/runtime";
import * as AppBindings from "../../bindings/overtune/internal/app/service";
import type { AppInfo } from "../../bindings/overtune/internal/app/models";
import type {
  Album,
  Artist,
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

export type {
  AppInfo,
  Album,
  Artist,
  AudioLevels,
  AuthStatus,
  ExploreFeed,
  FlowSettings,
  HomeFeed,
  LyricsResult,
  Playlist,
  StreamingTelemetry,
  ScanSummary,
  SearchResults,
  Track,
  PlaybackState,
};

export const overtuneClient = {
  getAppInfo: () => AppBindings.GetAppInfo(),
  getHome: () => AppBindings.GetHome(),
  getExplore: () => AppBindings.GetExplore(),
  search: (query: string) => AppBindings.Search(query),
  searchMore: (query: string, continuation: string) =>
    AppBindings.SearchMore(query, continuation),
  searchSuggestions: (query: string) => AppBindings.SearchSuggestions(query),
  startTrackRadio: (track: Track) => AppBindings.StartTrackRadio(track),
  getAudioLevels: () => AppBindings.GetAudioLevels(),
  getAlbum: (id: string) => AppBindings.GetAlbum(id),
  getArtist: (id: string) => AppBindings.GetArtist(id),
  getPlaylist: (id: string) => AppBindings.GetPlaylist(id),
  getPlaybackState: () => AppBindings.GetPlaybackState(),
  playTrack: (trackId: string, queueIds: string[] = []) =>
    AppBindings.PlayTrack(trackId, queueIds),
  playTrackData: (track: Track, queue: Track[] = []) =>
    AppBindings.PlayTrackData(track, queue),
  playQueueIndex: (index: number) => AppBindings.PlayQueueIndex(index),
  reorderQueue: (fromIndex: number, toIndex: number) =>
    AppBindings.ReorderQueue(fromIndex, toIndex),
  playNextTrack: (track: Track) => AppBindings.PlayNextTrack(track),
  addTrackDataToQueue: (track: Track) => AppBindings.AddTrackDataToQueue(track),
  togglePlayPause: () => AppBindings.TogglePlayPause(),
  nextTrack: () => AppBindings.NextTrack(),
  previousTrack: () => AppBindings.PreviousTrack(),
  seek: (positionMs: number) => AppBindings.SeekTo(positionMs),
  setVolume: (volume: number) => AppBindings.SetVolume(volume),
  toggleMute: () => AppBindings.ToggleMute(),
  toggleShuffle: () => AppBindings.ToggleShuffle(),
  cycleRepeat: () => AppBindings.CycleRepeat(),
  setTransitionMode: (mode: string) => AppBindings.SetTransitionMode(mode),
  addToQueue: (trackId: string) => AppBindings.AddToQueue(trackId),
  removeFromQueue: (index: number) => AppBindings.RemoveFromQueue(index),
  clearQueue: () => AppBindings.ClearQueue(),
  toggleLike: (trackId: string) => AppBindings.ToggleLike(trackId),
  toggleLikeTrack: (track: Track) => AppBindings.ToggleLikeTrack(track),
  listLikedTracks: () => AppBindings.ListLikedTracks(),
  reorderLikedTracks: (fromIndex: number, toIndex: number) =>
    AppBindings.ReorderLikedTracks(fromIndex, toIndex),
  listAllLibraryTracks: () => AppBindings.ListAllLibraryTracks(),
  listRecentHistory: () => AppBindings.ListRecentHistory(),
  getFlowSettings: () => AppBindings.GetFlowSettings(),
  updateFlowSettings: (settings: FlowSettings) => AppBindings.UpdateFlowSettings(settings),
  getLyrics: (trackId: string) => AppBindings.GetLyrics(trackId),
  scanLocalFolder: (folderPath: string) => AppBindings.ScanLocalFolder(folderPath),
  selectAndScanLocalFolder: () => AppBindings.SelectAndScanLocalFolder(),
  listLocalTracks: () => AppBindings.ListLocalTracks(),
  listLocalFolders: () => AppBindings.ListLocalFolders(),
  createPlaylist: (title: string, description: string) =>
    AppBindings.CreatePlaylist(title, description),
  addTrackToPlaylist: (playlistId: string, track: Track) =>
    AppBindings.AddTrackToPlaylist(playlistId, track),
  removeTrackFromPlaylist: (playlistId: string, position: number) =>
    AppBindings.RemoveTrackFromPlaylist(playlistId, position),
  reorderPlaylistTracks: (playlistId: string, fromIndex: number, toIndex: number) =>
    AppBindings.ReorderPlaylistTracks(playlistId, fromIndex, toIndex),
  renamePlaylist: (playlistId: string, title: string, description: string) =>
    AppBindings.RenamePlaylist(playlistId, title, description),
  deletePlaylist: (playlistId: string) =>
    AppBindings.DeletePlaylist(playlistId),
  listUserPlaylists: () => AppBindings.ListUserPlaylists(),
  toggleSaveAlbum: (album: Album) => AppBindings.ToggleSaveAlbum(album),
  isAlbumSaved: (albumId: string) => AppBindings.IsAlbumSaved(albumId),
  listSavedAlbums: () => AppBindings.ListSavedAlbums(),
  toggleFollowArtist: (artist: Artist) => AppBindings.ToggleFollowArtist(artist),
  isArtistSaved: (artistId: string) => AppBindings.IsArtistSaved(artistId),
  listSavedArtists: () => AppBindings.ListSavedArtists(),
  getStreamingTelemetry: () => AppBindings.GetStreamingTelemetry(),
  setStreamingAuth: (cookie: string) => AppBindings.SetStreamingAuth(cookie),
  clearStreamingAuth: () => AppBindings.ClearStreamingAuth(),
  getStreamingAuthStatus: () => AppBindings.GetStreamingAuthStatus(),
  subscribePlaybackState: (handler: (state: PlaybackState) => void) => {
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
};
