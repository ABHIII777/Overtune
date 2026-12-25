import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { LyricsView, findActiveLineIndex } from "./LyricsView";
import { overtuneClient } from "../../../services/overtuneClient";
import * as usePlaybackMod from "../../../hooks/usePlayback";
import {
  RepeatMode,
  Status,
  TransitionMode,
} from "../../../../bindings/overtune/internal/playback/models";
import type { Track } from "../../../services/overtuneClient";

const TRACK: Track = {
  id: "trk-lyrics",
  title: "Starlight",
  artistId: "UC-1",
  artistName: "Muse",
  albumId: "MPREb_1",
  albumTitle: "Black Holes",
  durationMs: 240000,
  artworkUrl: "",
  sourceType: "youtube",
  isLiked: false,
  accentColor: "#F0B994",
};

function mockPlayback(
  positionMs: number,
  seek = vi.fn().mockResolvedValue({}),
  status: Status = Status.StatusPlaying
) {
  vi.spyOn(usePlaybackMod, "usePlayback").mockReturnValue({
    state: {
      status,
      currentTrack: TRACK,
      positionMs,
      durationMs: 240000,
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
    },
    playTrack: vi.fn(),
    playTrackData: vi.fn(),
    playQueueIndex: vi.fn(),
    reorderQueue: vi.fn(),
    playNextTrack: vi.fn(),
    addTrackDataToQueue: vi.fn(),
    togglePlayPause: vi.fn(),
    nextTrack: vi.fn(),
    previousTrack: vi.fn(),
    seek,
    setVolume: vi.fn(),
    toggleMute: vi.fn(),
    toggleShuffle: vi.fn(),
    cycleRepeat: vi.fn(),
    setTransitionMode: vi.fn(),
    setAutoplayEnabled: vi.fn(),
    dismissRecommendation: vi.fn(),
    addToQueue: vi.fn(),
    removeFromQueue: vi.fn(),
    clearQueue: vi.fn(),
  });
  return seek;
}

describe("LyricsView", () => {
  it("computes active line via binary search", () => {
    const lines = [
      { timeMs: 1000, text: "A" },
      { timeMs: 5000, text: "B" },
      { timeMs: 10000, text: "C" },
    ];
    expect(findActiveLineIndex(lines, 500)).toBe(0);
    expect(findActiveLineIndex(lines, 5000)).toBe(1);
    expect(findActiveLineIndex(lines, 9999)).toBe(1);
    expect(findActiveLineIndex(lines, 12000)).toBe(2);
  });

  it("illuminates word-timestamped lyrics accurately and supports seeking", async () => {
    const seek = mockPlayback(10600);
    vi.spyOn(overtuneClient, "getLyrics").mockResolvedValue({
      trackId: TRACK.id,
      plainLyrics: "Hello world tonight\nSecond line",
      isSynced: true,
      source: "local-lrc",
      available: true,
      lines: [
        {
          timeMs: 10000,
          endTimeMs: 14000,
          text: "Hello world tonight",
          words: [
            { timeMs: 10000, endTimeMs: 10500, text: "Hello" },
            { timeMs: 10500, endTimeMs: 11200, text: "world" },
            { timeMs: 11200, endTimeMs: 14000, text: "tonight" },
          ],
        },
        {
          timeMs: 14000,
          text: "Second line",
        },
      ],
    });

    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });

    render(
      <QueryClientProvider client={queryClient}>
        <LyricsView />
      </QueryClientProvider>
    );

    await waitFor(() => {
      expect(screen.getByText("Hello")).toBeInTheDocument();
    });

    expect(screen.getByText("Hello")).toHaveAttribute("data-word-state", "sung");
    const activeWord = document.querySelector('[data-word-state="active"]');
    expect(activeWord).not.toBeNull();
    expect(activeWord?.textContent).toContain("world");
    expect(activeWord).toHaveAttribute("data-word-progress");
    expect(screen.getByText("tonight")).toHaveAttribute("data-word-state", "upcoming");

    const viewport = screen.getByTestId("lyrics-viewport");
    expect(viewport).toHaveAttribute("data-max-visible-lines", "17");

    const secondBtn = screen.getByRole("button", { name: "Second line" });
    expect(secondBtn).toHaveAttribute("data-synced-mode", "line");
    expect(secondBtn).toHaveAttribute("data-status", "upcoming");

    fireEvent.click(secondBtn);
    expect(seek).toHaveBeenCalledWith(14000);
  });

  it("renders static plain text for unsynchronized lyrics", async () => {
    mockPlayback(5000);
    vi.spyOn(overtuneClient, "getLyrics").mockResolvedValue({
      trackId: TRACK.id,
      plainLyrics: "Unsynced line one\nUnsynced line two",
      isSynced: false,
      source: "youtube-music",
      available: true,
      lines: [],
    });

    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });

    render(
      <QueryClientProvider client={queryClient}>
        <LyricsView />
      </QueryClientProvider>
    );

    await waitFor(() => {
      expect(screen.getByText(/Unsynced line one/)).toBeInTheDocument();
    });
    expect(screen.queryByRole("button", { name: /Unsynced line one/ })).not.toBeInTheDocument();
  });

  it("tracks line-level progressive sweep when paused at exact positionMs", async () => {
    mockPlayback(12000, vi.fn().mockResolvedValue({}), Status.StatusPaused);
    vi.spyOn(overtuneClient, "getLyrics").mockResolvedValue({
      trackId: TRACK.id,
      plainLyrics: "First line\nActive line\nNext line",
      isSynced: true,
      source: "youtube-music-synced",
      available: true,
      lines: [
        { timeMs: 5000, endTimeMs: 10000, text: "First line" },
        { timeMs: 10000, endTimeMs: 14000, text: "Active line" },
        { timeMs: 14000, endTimeMs: 18000, text: "Next line" },
      ],
    });

    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });

    render(
      <QueryClientProvider client={queryClient}>
        <LyricsView />
      </QueryClientProvider>
    );

    await waitFor(() => {
      expect(screen.getByRole("button", { name: "Active line" })).toBeInTheDocument();
    });

    const activeBtn = screen.getByRole("button", { name: "Active line" });
    expect(activeBtn).toHaveAttribute("data-status", "active");
    expect(activeBtn).toHaveAttribute("data-synced-mode", "line");
    expect(activeBtn).toHaveAttribute("data-line-progress", "50");
  });
});
