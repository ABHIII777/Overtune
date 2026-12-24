import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { QueueView } from "./QueueView";
import * as usePlaybackMod from "../../../hooks/usePlayback";
import * as artistNav from "../../../utils/artistNav";
import {
  RepeatMode,
  Status,
  TransitionMode,
} from "../../../../bindings/overtune/internal/playback/models";
import type { Track } from "../../../services/overtuneClient";

const TRACK_NOW: Track = {
  id: "trk-now",
  title: "All The Stars",
  artistId: "UC-kendrick",
  artistName: "Kendrick Lamar & SZA",
  artists: [
    { id: "UC-kendrick", name: "Kendrick Lamar", role: "primary", providerId: "UC-kendrick" },
    { id: "UC-sza", name: "SZA", role: "primary", providerId: "UC-sza" },
  ],
  albumId: "MPREb_bp",
  albumTitle: "Black Panther The Album",
  durationMs: 232000,
  artworkUrl: "https://lh3.googleusercontent.com/now=w1440-h1440-l90-rj",
  sourceType: "youtube",
  isLiked: false,
  accentColor: "#F0B994",
};

const TRACK_NEXT: Track = {
  id: "trk-next",
  title: "After Hours",
  artistId: "UC-weeknd",
  artistName: "The Weeknd",
  artists: [
    { id: "UC-weeknd", name: "The Weeknd", role: "primary", providerId: "UC-weeknd" },
  ],
  albumId: "MPREb_ah",
  albumTitle: "After Hours",
  durationMs: 361000,
  artworkUrl: "https://lh3.googleusercontent.com/next=w1440-h1440-l90-rj",
  sourceType: "youtube",
  isLiked: false,
  accentColor: "#F0B994",
};

describe("QueueView", () => {
  it("renders full-screen Queue sections, Next badge, and queue management actions", () => {
    const playQueueIndex = vi.fn().mockResolvedValue({});
    const reorderQueue = vi.fn().mockResolvedValue({});
    const removeFromQueue = vi.fn().mockResolvedValue({});
    const openArtistSpy = vi
      .spyOn(artistNav, "openArtistPage")
      .mockResolvedValue();

    vi.spyOn(usePlaybackMod, "usePlayback").mockReturnValue({
      state: {
        status: Status.StatusPlaying,
        currentTrack: TRACK_NOW,
        positionMs: 12000,
        durationMs: 232000,
        volume: 0.8,
        isMuted: false,
        shuffle: false,
        repeat: RepeatMode.RepeatOff,
        transition: TransitionMode.TransitionFlow,
        queue: [TRACK_NOW, TRACK_NEXT],
        queueMeta: [{ source: "user" }, { source: "user" }],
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
      playQueueIndex,
      reorderQueue,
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
      setTransitionMode: vi.fn(),
      setAutoplayEnabled: vi.fn(),
      dismissRecommendation: vi.fn(),
      addToQueue: vi.fn(),
      removeFromQueue,
      clearQueue: vi.fn(),
    });

    const queryClient = new QueryClient();
    render(
      <QueryClientProvider client={queryClient}>
        <QueueView />
      </QueryClientProvider>
    );

    expect(screen.getByRole("heading", { name: "Queue" })).toBeInTheDocument();
    expect(screen.getByText("1 track up next")).toBeInTheDocument();
    expect(screen.getByText("Next")).toBeInTheDocument();
    expect(screen.getByText("06:01")).toBeInTheDocument();

    // Play queued track
    fireEvent.click(screen.getByRole("button", { name: "After Hours" }));
    expect(playQueueIndex).toHaveBeenCalledWith(1);

    // Multi-artist navigation in Playing Now
    fireEvent.click(screen.getByRole("button", { name: "SZA" }));
    expect(openArtistSpy).toHaveBeenCalledWith("UC-sza", "SZA");

    // Clear Upcoming requires confirmation
    fireEvent.click(screen.getByRole("button", { name: "Clear Upcoming" }));
    fireEvent.click(screen.getByRole("button", { name: "Confirm Clear" }));
    expect(removeFromQueue).toHaveBeenCalledWith(1);

    openArtistSpy.mockRestore();
  });
});
