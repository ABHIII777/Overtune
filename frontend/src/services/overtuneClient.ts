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

export type {
  AppInfo,
  Album,
  Artist,
  ExploreFeed,
  HomeFeed,
  Playlist,
  SearchResults,
  Track,
  PlaybackState,
};

export const overtuneClient = {
  getAppInfo: () => AppBindings.GetAppInfo(),
  getHome: () => AppBindings.GetHome(),
  getExplore: () => AppBindings.GetExplore(),
  search: (query: string) => AppBindings.Search(query),
  getAlbum: (id: string) => AppBindings.GetAlbum(id),
  getArtist: (id: string) => AppBindings.GetArtist(id),
  getPlaylist: (id: string) => AppBindings.GetPlaylist(id),
  getPlaybackState: () => AppBindings.GetPlaybackState(),
  playTrack: (trackId: string, queueIds: string[] = []) =>
    AppBindings.PlayTrack(trackId, queueIds),
  togglePlayPause: () => AppBindings.TogglePlayPause(),
  nextTrack: () => AppBindings.NextTrack(),
  previousTrack: () => AppBindings.PreviousTrack(),
  seek: (positionMs: number) => AppBindings.Seek(positionMs),
  setVolume: (volume: number) => AppBindings.SetVolume(volume),
  toggleMute: () => AppBindings.ToggleMute(),
  toggleShuffle: () => AppBindings.ToggleShuffle(),
  cycleRepeat: () => AppBindings.CycleRepeat(),
  setTransitionMode: (mode: string) => AppBindings.SetTransitionMode(mode),
  addToQueue: (trackId: string) => AppBindings.AddToQueue(trackId),
  removeFromQueue: (index: number) => AppBindings.RemoveFromQueue(index),
  clearQueue: () => AppBindings.ClearQueue(),
  toggleLike: (trackId: string) => AppBindings.ToggleLike(trackId),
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
};
