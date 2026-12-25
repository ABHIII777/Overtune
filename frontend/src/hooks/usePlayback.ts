import { useEffect } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { overtuneClient, type PlaybackState, type Track } from "../services/overtuneClient";
import {
  RepeatMode,
  Status,
  TransitionMode,
} from "../../bindings/overtune/internal/playback/models";

const PLAYBACK_QUERY_KEY = ["playback", "state"] as const;

let nextPlaybackRequestId = 0;
let latestPlaybackRequestId = 0;

function allocatePlaybackRequestId(): number {
  nextPlaybackRequestId += 1;
  latestPlaybackRequestId = nextPlaybackRequestId;
  return nextPlaybackRequestId;
}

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

  const sync = (nextState: PlaybackState, requestId?: number) => {
    if (requestId !== undefined && requestId !== latestPlaybackRequestId) {
      return nextState;
    }
    queryClient.setQueryData(PLAYBACK_QUERY_KEY, nextState);
    return nextState;
  };

  return {
    state,
    playTrack: async (trackId: string, queueIds: string[] = []) => {
      const reqId = allocatePlaybackRequestId();
      try {
        return sync(await overtuneClient.playTrack(trackId, queueIds), reqId);
      } catch (err) {
        console.error("[overtune:playback] playTrack failed", { reqId, trackId, err });
        throw err;
      }
    },
    playTrackData: async (track: Track, queue: Track[] = []) => {
      const reqId = allocatePlaybackRequestId();
      console.debug("[overtune:playback] playTrackData start", {
        reqId,
        trackId: track.id,
        title: track.title,
      });
      try {
        const next = await overtuneClient.playTrackData(track, queue);
        console.debug("[overtune:playback] playTrackData resolved", {
          reqId,
          trackId: track.id,
          status: next.status,
          buffering: next.buffering,
          lastError: next.lastError,
        });
        return sync(next, reqId);
      } catch (err) {
        console.error("[overtune:playback] playTrackData failed", {
          reqId,
          trackId: track.id,
          err,
        });
        throw err;
      }
    },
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
