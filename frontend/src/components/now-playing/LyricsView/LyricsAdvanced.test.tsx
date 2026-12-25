import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { LyricsView } from "./LyricsView";
import { overtuneClient } from "../../../services/overtuneClient";
import * as usePlaybackMod from "../../../hooks/usePlayback";
import * as playbackModels from "../../../../bindings/overtune/internal/playback/models";
import type { State as PlaybackState, Status } from "../../../../bindings/overtune/internal/playback/models";
import type { Track } from "../../../services/overtuneClient";
import type { LyricsResult } from "../../../../bindings/overtune/internal/lyrics/models";

const { StatusPlaying, StatusPaused } = playbackModels.Status as unknown as {
  StatusPlaying: Status;
  StatusPaused: Status;
};

const TRACK: Track = {
  id: "trk-advanced",
  title: "Karaoke Night",
  artistId: "art-1",
  artistName: "Overtune",
  albumId: "alb-1",
  albumTitle: "Stage",
  durationMs: 240000,
  artworkUrl: "",
  sourceType: "local",
  isLiked: false,
  accentColor: "#F0B994",
};

const makeState = (
  overrides: Partial<PlaybackState> = {}
): PlaybackState => ({
  status: StatusPlaying,
  currentTrack: TRACK,
  positionMs: 0,
  durationMs: 240000,
  volume: 0.8,
  isMuted: false,
  shuffle: false,
  repeat: "off" as PlaybackState["repeat"],
  transition: "flow" as PlaybackState["transition"],
  queue: [TRACK],
  queueMeta: [{ source: "user" }],
  queueIndex: 0,
  autoplayEnabled: true,
  autoplayStatus: "idle",
  audioEngineReady: true,
  buffering: false,
  lastError: "",
  flowStatus: "",
  ...overrides,
});

function installPlayback(initial: PlaybackState) {
  let state = initial;
  const seek = vi.fn().mockResolvedValue(undefined);
  vi.spyOn(usePlaybackMod, "usePlayback").mockImplementation(
    () =>
      ({
        state,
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
      }) as unknown as ReturnType<typeof usePlaybackMod.usePlayback>
  );
  return {
    seek,
    setState(next: Partial<PlaybackState>) {
      state = { ...state, ...next };
    },
  };
}

function renderLyrics() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  const ui = () => (
    <QueryClientProvider client={queryClient}>
      <LyricsView />
    </QueryClientProvider>
  );
  return { queryClient, ui, ...render(ui()) };
}

const WORD_LYRICS: LyricsResult = {
  trackId: TRACK.id,
  plainLyrics: "Hello world tonight",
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
      endTimeMs: 18000,
      text: "Second line",
      words: [
        { timeMs: 14000, endTimeMs: 15000, text: "Second" },
        { timeMs: 15000, endTimeMs: 18000, text: "line" },
      ],
    },
  ],
};

afterEach(() => {
  vi.restoreAllMocks();
});

describe("LyricsView playback synchronization and layout", () => {
  it("advances word highlights from the real position and freezes when paused", async () => {
    const playback = installPlayback(makeState({ positionMs: 10250 }));
    vi.spyOn(overtuneClient, "getLyrics").mockResolvedValue(WORD_LYRICS);

    const { ui, rerender } = renderLyrics();
    await waitFor(() => expect(screen.getByText("Hello")).toBeInTheDocument());

    expect(screen.getByText("Hello")).toHaveAttribute("data-word-state", "active");
    expect(screen.getByText("Hello")).toHaveAttribute("data-word-progress", "50");
    expect(screen.getByText("world")).toHaveAttribute("data-word-state", "upcoming");

    // Real playback clock moves to the second word.
    playback.setState({ positionMs: 10850 });
    rerender(ui());
    await waitFor(() =>
      expect(screen.getByText("world")).toHaveAttribute("data-word-state", "active")
    );
    expect(screen.getByText("Hello")).toHaveAttribute("data-word-state", "sung");
    expect(screen.getByText("world")).toHaveAttribute("data-word-progress", "50");

    // Paused: the same position keeps exactly the same word highlighted.
    playback.setState({ status: StatusPaused, positionMs: 10850 });
    rerender(ui());
    await waitFor(() =>
      expect(screen.getByText("world")).toHaveAttribute("data-word-state", "active")
    );
    expect(screen.getByText("world")).toHaveAttribute("data-word-progress", "50");

    // Seeking forward jumps immediately to the correct line/word.
    playback.setState({ status: StatusPaused, positionMs: 15200 });
    rerender(ui());
    await waitFor(() =>
      expect(screen.getByText("line")).toHaveAttribute("data-word-state", "active")
    );
    expect(screen.getByRole("button", { name: "Second line" })).toHaveAttribute(
      "data-status",
      "active"
    );
    expect(screen.getByText("Second")).toHaveAttribute("data-word-state", "sung");

    // Seeking backward restores earlier highlighting without replaying timing.
    playback.setState({ positionMs: 10010 });
    rerender(ui());
    await waitFor(() =>
      expect(screen.getByText("Hello")).toHaveAttribute("data-word-state", "active")
    );
    expect(screen.getByText("world")).toHaveAttribute("data-word-state", "upcoming");
    expect(screen.getByRole("button", { name: "Hello world tonight" })).toHaveAttribute(
      "data-status",
      "active"
    );
  });

  it("does not create an independent browser timer for playback ticks", async () => {
    installPlayback(makeState({ positionMs: 10850 }));
    vi.spyOn(overtuneClient, "getLyrics").mockResolvedValue(WORD_LYRICS);
    const intervalSpy = vi.spyOn(window, "setInterval");
    const rafSpy = vi.spyOn(window, "requestAnimationFrame");

    renderLyrics();
    expect(intervalSpy).not.toHaveBeenCalled();
    expect(rafSpy).not.toHaveBeenCalled();
    await waitFor(() => expect(screen.getByText("world")).toBeInTheDocument());

    expect(rafSpy).not.toHaveBeenCalled();
  });

  it("renders line-level fallback without fabricating word spans", async () => {
    installPlayback(makeState({ positionMs: 12000, status: StatusPaused }));
    vi.spyOn(overtuneClient, "getLyrics").mockResolvedValue({
      trackId: TRACK.id,
      plainLyrics: "First\nMiddle\nLast",
      isSynced: true,
      source: "youtube-music-synced",
      available: true,
      lines: [
        { timeMs: 5000, endTimeMs: 10000, text: "First" },
        { timeMs: 10000, endTimeMs: 14000, text: "Middle" },
        { timeMs: 14000, endTimeMs: 18000, text: "Last" },
      ],
    });

    renderLyrics();
    await waitFor(() => expect(screen.getByText("Middle")).toBeInTheDocument());
    const active = screen.getByRole("button", { name: "Middle" });
    expect(active).toHaveAttribute("data-synced-mode", "line");
    expect(active).toHaveAttribute("data-line-progress", "50");
    expect(document.querySelectorAll(".karaoke-word")).toHaveLength(0);
  });

  it("scrolls smoothly once per active line change, not on position ticks", async () => {
    const playback = installPlayback(makeState({ positionMs: 500 }));
    vi.spyOn(overtuneClient, "getLyrics").mockResolvedValue({
      ...WORD_LYRICS,
      lines: [
        { timeMs: 1000, endTimeMs: 2000, text: "One" },
        { timeMs: 2000, endTimeMs: 3000, text: "Two" },
        { timeMs: 3000, endTimeMs: 4000, text: "Three" },
      ],
    });

    const { ui, rerender } = renderLyrics();
    await waitFor(() => expect(screen.getByText("One")).toBeInTheDocument());

    const viewport = screen.getByTestId("lyrics-viewport");
    const scrollTo = vi.fn();
    Object.defineProperty(viewport, "scrollTo", {
      value: scrollTo,
      configurable: true,
    });
    Object.defineProperty(viewport, "clientHeight", {
      value: 680,
      configurable: true,
    });
    Object.defineProperty(viewport, "scrollHeight", {
      value: 3000,
      configurable: true,
    });

    const lineButtons = document.querySelectorAll(".m-lyrics-line");
    lineButtons.forEach((button, index) => {
      Object.defineProperty(button, "offsetTop", {
        value: 200 + index * 400,
        configurable: true,
      });
      Object.defineProperty(button, "offsetHeight", {
        value: 40,
        configurable: true,
      });
    });

    // Same line: position updates must not scroll.
    playback.setState({ positionMs: 1500 });
    rerender(ui());
    await waitFor(() =>
      expect(screen.getByRole("button", { name: "One" })).toHaveAttribute(
        "data-status",
        "active"
      )
    );
    expect(scrollTo).not.toHaveBeenCalled();

    // Line changes -> single smooth centered scroll.
    playback.setState({ positionMs: 2500 });
    rerender(ui());
    await waitFor(() => expect(scrollTo).toHaveBeenCalledTimes(1));
    expect(scrollTo).toHaveBeenCalledWith({
      top: 200 + 400 - 340 + 20,
      behavior: "smooth",
    });

    // Another tick inside the same line must not scroll again.
    playback.setState({ positionMs: 2800 });
    rerender(ui());
    await waitFor(() =>
      expect(screen.getByRole("button", { name: "Two" })).toHaveAttribute(
        "data-line-progress",
        "80"
      )
    );
    expect(scrollTo).toHaveBeenCalledTimes(1);
  });

  it("uses instant scroll when prefers-reduced-motion is enabled", async () => {
    const originalMatchMedia = window.matchMedia;
    window.matchMedia = vi.fn().mockImplementation((query: string) => ({
      matches: query.includes("reduce"),
      media: query,
      onchange: null,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn(),
      dispatchEvent: vi.fn(),
    })) as unknown as typeof window.matchMedia;

    const playback = installPlayback(makeState({ positionMs: 1500 }));
    vi.spyOn(overtuneClient, "getLyrics").mockResolvedValue({
      ...WORD_LYRICS,
      lines: [
        { timeMs: 1000, endTimeMs: 2000, text: "One" },
        { timeMs: 2000, endTimeMs: 3000, text: "Two" },
      ],
    });

    const { ui, rerender } = renderLyrics();
    await waitFor(() => expect(screen.getByText("One")).toBeInTheDocument());
    expect(document.querySelector(".m-lyrics-shell")).toHaveAttribute(
      "data-reduced-motion",
      "true"
    );
    expect(screen.getByRole("button", { name: "One" })).toHaveClass(
      "m-lyrics-line-static"
    );

    const viewport = screen.getByTestId("lyrics-viewport");
    const scrollTo = vi.fn();
    Object.defineProperty(viewport, "scrollTo", { value: scrollTo, configurable: true });
    Object.defineProperty(viewport, "clientHeight", { value: 680, configurable: true });
    Object.defineProperty(viewport, "scrollHeight", { value: 3000, configurable: true });

    playback.setState({ positionMs: 2500 });
    rerender(ui());
    await waitFor(() => expect(scrollTo).toHaveBeenCalledTimes(1));
    expect(scrollTo).toHaveBeenCalledWith(
      expect.objectContaining({ behavior: "auto" })
    );

    window.matchMedia = originalMatchMedia;
  });

  it("fits exactly 17 visible lines when space allows and reduces only when constrained", async () => {
    installPlayback(makeState({ positionMs: 500 }));
    vi.spyOn(overtuneClient, "getLyrics").mockResolvedValue({
      ...WORD_LYRICS,
      lines: Array.from({ length: 40 }, (_, idx) => ({
        timeMs: idx * 1000,
        endTimeMs: (idx + 1) * 1000,
        text: `Line ${idx + 1}`,
      })),
    });

    renderLyrics();
    await waitFor(() => expect(screen.getByText("Line 1")).toBeInTheDocument());

    const viewport = screen.getByTestId("lyrics-viewport");
    const wrapper = viewport.parentElement as HTMLDivElement;
    Object.defineProperty(wrapper, "clientHeight", {
      value: 850,
      configurable: true,
    });
    window.dispatchEvent(new Event("resize"));

    await waitFor(() =>
      expect(viewport).toHaveAttribute("data-visible-lines", "17")
    );
    expect(viewport).toHaveAttribute("data-max-visible-lines", "17");
    expect(viewport.style.height).toBe("850px");
    const shell = document.querySelector(".m-lyrics-shell") as HTMLElement;
    expect(shell.style.getPropertyValue("--lyrics-line-slot")).toBe("50px");
    // Font stays smaller than the row slot so every line keeps breathing room.
    expect(shell.style.getPropertyValue("--lyrics-font-size")).toBe("41px");

    // Shorter windows keep full airy rows and generous type rather than
    // squeezing 17 crowded rows together.
    Object.defineProperty(wrapper, "clientHeight", {
      value: 600,
      configurable: true,
    });
    window.dispatchEvent(new Event("resize"));

    await waitFor(() =>
      expect(viewport).toHaveAttribute("data-visible-lines", "11")
    );
    expect(viewport).toHaveAttribute("data-max-visible-lines", "17");
    expect(viewport.style.height).toBe("600px");
    expect(shell.style.getPropertyValue("--lyrics-font-size")).toBe("44.7px");

    // Constrained height: odd whole rows stay centered without slicing an
    // edge row, while preserving line spacing and readable typography.
    Object.defineProperty(wrapper, "clientHeight", {
      value: 400,
      configurable: true,
    });
    window.dispatchEvent(new Event("resize"));

    await waitFor(() =>
      expect(viewport).toHaveAttribute("data-visible-lines", "7")
    );
    expect(viewport).toHaveAttribute("data-max-visible-lines", "17");
    expect(viewport.style.height).toBe("400px");
    expect(shell.style.getPropertyValue("--lyrics-line-slot")).toBe("57.142857142857146px");
    expect(shell.style.getPropertyValue("--lyrics-font-size")).toBe("46.9px");

    // Very wide/tall windows cap row rhythm and center the whole-row viewport.
    Object.defineProperty(wrapper, "clientHeight", {
      value: 1400,
      configurable: true,
    });
    window.dispatchEvent(new Event("resize"));

    await waitFor(() =>
      expect(viewport).toHaveAttribute("data-visible-lines", "17")
    );
    expect(viewport.style.height).toBe("1020px");
    expect(shell.style.getPropertyValue("--lyrics-line-slot")).toBe("60px");
    expect(shell.style.getPropertyValue("--lyrics-font-size")).toBe("49.2px");
  });

  it("resets scrolling and highlight state when switching tracks", async () => {
    const secondTrack: Track = { ...TRACK, id: "trk-second", title: "Next Song" };
    const playback = installPlayback(makeState({ positionMs: 2500 }));
    vi.spyOn(overtuneClient, "getLyrics").mockImplementation(async (trackId) => {
      if (trackId === secondTrack.id) {
        return {
          trackId,
          plainLyrics: "New line one\nNew line two",
          isSynced: true,
          source: "local-lrc",
          available: true,
          lines: [
            { timeMs: 1000, endTimeMs: 3000, text: "New line one" },
            { timeMs: 3000, endTimeMs: 6000, text: "New line two" },
          ],
        };
      }
      return {
        ...WORD_LYRICS,
        lines: [
          { timeMs: 1000, endTimeMs: 2000, text: "Old line one" },
          { timeMs: 2000, endTimeMs: 3000, text: "Old line two" },
        ],
      };
    });

    const { ui, rerender } = renderLyrics();
    await waitFor(() => expect(screen.getByText("Old line two")).toBeInTheDocument());
    expect(screen.getByRole("button", { name: "Old line two" })).toHaveAttribute(
      "data-status",
      "active"
    );

    // Simulate user browsing away from the active line before switching.
    const viewport = screen.getByTestId("lyrics-viewport");
    fireEvent.wheel(viewport);
    expect(screen.getByText("Sync to Active Line")).toBeInTheDocument();

    playback.setState({
      currentTrack: secondTrack,
      positionMs: 1200,
      queue: [secondTrack],
    });
    rerender(ui());

    await waitFor(() =>
      expect(screen.getByText("New line one")).toBeInTheDocument()
    );
    expect(screen.getByRole("button", { name: "New line one" })).toHaveAttribute(
      "data-status",
      "active"
    );
    expect(screen.getByRole("button", { name: "New line two" })).toHaveAttribute(
      "data-status",
      "upcoming"
    );
    expect(screen.queryByText("Sync to Active Line")).not.toBeInTheDocument();
    expect(viewport.scrollTop).toBe(0);
  });
});
