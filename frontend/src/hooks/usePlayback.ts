import { useEffect } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { overtuneClient, type PlaybackState, type Track } from "../services/overtuneClient";
import {
  RepeatMode,
  Status,
  TransitionMode,
} from "../../bindings/overtune/internal/playback/models";

const PLAYBACK_QUERY_KEY = ["playback", "state"] as const;

const FALLBACK_STATE: PlaybackState = {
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
  audioEngineReady: false,
  buffering: false,
  lastError: "",
  flowStatus: "",
};

export function usePlayback() {
  const queryClient = useQueryClient();

  const { data: state = FALLBACK_STATE } = useQuery({
    queryKey: PLAYBACK_QUERY_KEY,
    queryFn: () => overtuneClient.getPlaybackState(),
    staleTime: Infinity,
  });

  useEffect(() => {
    return overtuneClient.subscribePlaybackState((nextState) => {
      queryClient.setQueryData(PLAYBACK_QUERY_KEY, nextState);
    });
  }, [queryClient]);

  const sync = (nextState: PlaybackState) => {
    queryClient.setQueryData(PLAYBACK_QUERY_KEY, nextState);
    return nextState;
  };

  return {
    state,
    playTrack: async (trackId: string, queueIds: string[] = []) =>
      sync(await overtuneClient.playTrack(trackId, queueIds)),
    playTrackData: async (track: Track, queue: Track[] = []) =>
      sync(await overtuneClient.playTrackData(track, queue)),
    playQueueIndex: async (index: number) =>
      sync(await overtuneClient.playQueueIndex(index)),
    reorderQueue: async (fromIndex: number, toIndex: number) =>
      sync(await overtuneClient.reorderQueue(fromIndex, toIndex)),
    playNextTrack: async (track: Track) =>
      sync(await overtuneClient.playNextTrack(track)),
    addTrackDataToQueue: async (track: Track) =>
      sync(await overtuneClient.addTrackDataToQueue(track)),
    togglePlayPause: async () => sync(await overtuneClient.togglePlayPause()),
    nextTrack: async () => sync(await overtuneClient.nextTrack()),
    previousTrack: async () => sync(await overtuneClient.previousTrack()),
    seek: async (positionMs: number) => sync(await overtuneClient.seek(positionMs)),
    setVolume: async (volume: number) => sync(await overtuneClient.setVolume(volume)),
    toggleMute: async () => sync(await overtuneClient.toggleMute()),
    toggleShuffle: async () => sync(await overtuneClient.toggleShuffle()),
    cycleRepeat: async () => sync(await overtuneClient.cycleRepeat()),
    setTransitionMode: async (mode: string) =>
      sync(await overtuneClient.setTransitionMode(mode)),
    setAutoplayEnabled: async (enabled: boolean) =>
      sync(await overtuneClient.setAutoplayEnabled(enabled)),
    dismissRecommendation: async (track: Track, queueIndex: number) =>
      sync(await overtuneClient.dismissRecommendation(track, queueIndex)),
    addToQueue: async (trackId: string) =>
      sync(await overtuneClient.addToQueue(trackId)),
    removeFromQueue: async (index: number) =>
      sync(await overtuneClient.removeFromQueue(index)),
    clearQueue: async () => sync(await overtuneClient.clearQueue()),
  };
}
