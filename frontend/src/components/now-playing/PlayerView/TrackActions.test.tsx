import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { TrackActions } from "./TrackActions";
import { PlayerView } from "./PlayerView";
import * as usePlaybackMod from "../../../hooks/usePlayback";
import {
  RepeatMode,
  Status,
  TransitionMode,
} from "../../../../bindings/overtune/internal/playback/models";
import type { Track } from "../../../services/overtuneClient";

const TRACK: Track = {
  id: "trk-1",
  title: "Midnight City",
  artistId: "UC-1",
  artistName: "M83",
  albumId: "MPREb_1",
  albumTitle: "Hurry Up, We're Dreaming",
  durationMs: 243000,
  artworkUrl: "",
  sourceType: "youtube",
  isLiked: false,
  accentColor: "#F0B994",
};

describe("TrackActions transition control", () => {
  it("renders transition mode as an interactive button and calls onCycleTransition", () => {
    const onCycleTransition = vi.fn();
    const queryClient = new QueryClient();

    render(
      <QueryClientProvider client={queryClient}>
        <TrackActions
          track={TRACK}
          transition={TransitionMode.TransitionFlow}
          onCycleTransition={onCycleTransition}
        />
      </QueryClientProvider>
    );

    const btn = screen.getByRole("button", { name: /Transition mode: Flow/i });
    fireEvent.click(btn);
    expect(onCycleTransition).toHaveBeenCalledTimes(1);
  });

  it("cycles from Flow -> Crossfade -> Gapless -> Off -> Flow in PlayerView", () => {
    const setTransitionMode = vi.fn().mockResolvedValue({});
    const baseState = {
      status: Status.StatusPlaying,
      currentTrack: TRACK,
      positionMs: 10000,
      durationMs: 243000,
      volume: 0.8,
      isMuted: false,
      shuffle: false,
      repeat: RepeatMode.RepeatOff,
      transition: TransitionMode.TransitionFlow,
      queue: [TRACK],
      queueMeta: [{ source: "user" }],
      queueIndex: 0,
      autoplayEnabled: true,
      autoplayStatus: "idle",
      audioEngineReady: true,
      buffering: false,
      lastError: "",
      flowStatus: "",
    };

    const spy = vi.spyOn(usePlaybackMod, "usePlayback");
    const makeHook = (transition: TransitionMode) => ({
      state: { ...baseState, transition },
      playTrack: vi.fn(),
      playTrackData: vi.fn(),
      playQueueIndex: vi.fn(),
      reorderQueue: vi.fn(),
      playNextTrack: vi.fn(),
      addTrackDataToQueue: vi.fn(),
      togglePlayPause: vi.fn(),
      nextTrack: vi.fn(),
      previousTrack: vi.fn(),
      seek: vi.fn(),
      setVolume: vi.fn(),
      toggleMute: vi.fn(),
      toggleShuffle: vi.fn(),
      cycleRepeat: vi.fn(),
      setTransitionMode,
      setAutoplayEnabled: vi.fn(),
      dismissRecommendation: vi.fn(),
      addToQueue: vi.fn(),
      removeFromQueue: vi.fn(),
      clearQueue: vi.fn(),
    });

    const queryClient = new QueryClient();
    const transitions: Array<[TransitionMode, TransitionMode, string]> = [
      [TransitionMode.TransitionFlow, TransitionMode.TransitionCrossfade, "Flow"],
      [TransitionMode.TransitionCrossfade, TransitionMode.TransitionGapless, "Crossfade"],
      [TransitionMode.TransitionGapless, TransitionMode.TransitionOff, "Gapless"],
      [TransitionMode.TransitionOff, TransitionMode.TransitionFlow, "Off"],
    ];

    spy.mockReturnValue(makeHook(TransitionMode.TransitionFlow));
    const { rerender } = render(
      <QueryClientProvider client={queryClient}>
        <PlayerView />
      </QueryClientProvider>
    );

    for (const [current, expectedNext, label] of transitions) {
      spy.mockReturnValue(makeHook(current));
      rerender(
        <QueryClientProvider client={queryClient}>
          <PlayerView />
        </QueryClientProvider>
      );
      fireEvent.click(
        screen.getByRole("button", { name: new RegExp(`Transition mode: ${label}`, "i") })
      );
      expect(setTransitionMode).toHaveBeenLastCalledWith(expectedNext);
    }
  });
});
