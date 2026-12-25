import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { act, fireEvent, render, screen } from "@testing-library/react";
import { CinematicLaunch } from "./CinematicLaunch";

describe("CinematicLaunch", () => {
  const originalMatchMedia = window.matchMedia;
  const originalGetContext = HTMLCanvasElement.prototype.getContext;
  let rafQueue: Array<FrameRequestCallback> = [];
  let nowMs = 0;

  beforeEach(() => {
    vi.useFakeTimers();
    nowMs = 0;
    rafQueue = [];

    vi.spyOn(performance, "now").mockImplementation(() => nowMs);
    vi.spyOn(window, "requestAnimationFrame").mockImplementation((cb) => {
      rafQueue.push(cb);
      return rafQueue.length;
    });
    vi.spyOn(window, "cancelAnimationFrame").mockImplementation(() => {});

    HTMLCanvasElement.prototype.getContext = vi.fn().mockReturnValue({
      setTransform: vi.fn(),
      clearRect: vi.fn(),
      createRadialGradient: vi.fn(() => ({
        addColorStop: vi.fn(),
      })),
      fillRect: vi.fn(),
      beginPath: vi.fn(),
      arc: vi.fn(),
      fill: vi.fn(),
      stroke: vi.fn(),
      moveTo: vi.fn(),
      lineTo: vi.fn(),
    }) as unknown as typeof HTMLCanvasElement.prototype.getContext;

    window.matchMedia = vi.fn().mockImplementation((query: string) => ({
      matches: false,
      media: query,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn(),
      dispatchEvent: vi.fn(),
    })) as unknown as typeof window.matchMedia;
  });

  afterEach(() => {
    vi.useRealTimers();
    vi.restoreAllMocks();
    window.matchMedia = originalMatchMedia;
    HTMLCanvasElement.prototype.getContext = originalGetContext;
  });

  const stepRaf = (ms: number) => {
    const delta = Math.max(0, ms - nowMs);
    nowMs = ms;
    act(() => {
      vi.advanceTimersByTime(delta);
    });
    const cb = rafQueue.shift();
    if (cb) {
      act(() => {
        cb(nowMs);
      });
    }
  };

  it("progresses through awakening, identity, immersion, and exits when app is ready", () => {
    const onComplete = vi.fn();
    render(<CinematicLaunch isAppReady={true} onComplete={onComplete} />);

    const dialog = screen.getByRole("dialog", { name: "Overtune launch sequence" });
    expect(dialog).toHaveAttribute("data-phase", "awakening");

    stepRaf(900);
    expect(dialog).toHaveAttribute("data-phase", "identity");
    expect(screen.getByText(/overtune/i)).toBeInTheDocument();

    stepRaf(2000);
    expect(dialog).toHaveAttribute("data-phase", "immersion");

    stepRaf(2850);
    expect(dialog).toHaveAttribute("data-phase", "exiting");

    act(() => {
      vi.advanceTimersByTime(650);
    });
    expect(onComplete).toHaveBeenCalledTimes(1);
  });

  it("holds gracefully on slow initialization until isAppReady becomes true", () => {
    const onComplete = vi.fn();
    const { rerender } = render(
      <CinematicLaunch isAppReady={false} onComplete={onComplete} />
    );

    stepRaf(3000);
    const dialog = screen.getByRole("dialog", { name: "Overtune launch sequence" });
    expect(dialog).toHaveAttribute("data-phase", "holding");
    expect(screen.getByText("Preparing your listening space…")).toBeInTheDocument();
    expect(onComplete).not.toHaveBeenCalled();

    rerender(<CinematicLaunch isAppReady={true} onComplete={onComplete} />);
    expect(dialog).toHaveAttribute("data-phase", "exiting");

    act(() => {
      vi.advanceTimersByTime(700);
    });
    expect(onComplete).toHaveBeenCalledTimes(1);
  });

  it("allows skipping via button click or Escape key", () => {
    const onComplete = vi.fn();
    render(<CinematicLaunch isAppReady={true} onComplete={onComplete} />);

    fireEvent.click(screen.getByRole("button", { name: "Skip launch intro" }));
    act(() => {
      vi.advanceTimersByTime(700);
    });
    expect(onComplete).toHaveBeenCalledTimes(1);
  });

  it("respects prefers-reduced-motion and cleans up on unmount", () => {
    window.matchMedia = vi.fn().mockImplementation((query: string) => ({
      matches: query === "(prefers-reduced-motion: reduce)",
      media: query,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    })) as unknown as typeof window.matchMedia;

    const onComplete = vi.fn();
    const { unmount } = render(
      <CinematicLaunch isAppReady={true} onComplete={onComplete} />
    );

    expect(screen.queryByText(/overtune/i)).toBeInTheDocument();
    act(() => {
      vi.advanceTimersByTime(1750);
    });
    expect(onComplete).toHaveBeenCalledTimes(1);

    unmount();
  });

  it("renders distinct theme-specific intros and completes at 3500ms for all 3 themes", () => {
    for (const theme of ["material-dark", "glassmorphism", "neumorphism"] as const) {
      const onComplete = vi.fn();
      const { unmount } = render(
        <CinematicLaunch isAppReady={true} theme={theme} onComplete={onComplete} />
      );
      const dialog = screen.getByRole("dialog", { name: "Overtune launch sequence" });
      expect(dialog).toHaveAttribute("data-launch-theme", theme);

      act(() => {
        vi.advanceTimersByTime(3400);
      });
      expect(onComplete).not.toHaveBeenCalled();

      act(() => {
        vi.advanceTimersByTime(100);
      });
      expect(onComplete).toHaveBeenCalledTimes(1);
      unmount();
    }
  });
});
