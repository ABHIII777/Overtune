import { useEffect, useMemo, useRef, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { ArrowDownCircle } from "lucide-react";
import { usePlayback } from "../../../hooks/usePlayback";
import { overtuneClient } from "../../../services/overtuneClient";
import { LyricsHeader } from "./LyricsHeader";
import { LyricsLine } from "./LyricsLine";
import { LyricsEmptyState } from "./LyricsEmptyState";
import { Status } from "../../../../bindings/overtune/internal/playback/models";
import type { LyricLine } from "../../../../bindings/overtune/internal/lyrics/models";

/** Maximum milliseconds to interpolate ahead of the last backend tick. */
const MAX_CLOCK_INTERPOLATION_MS = 650;

/**
 * Interpolates playback position at 60fps between backend 500ms ticks while
 * playing, freezing immediately on pause/buffering and snapping on seek/track change.
 */
function useSmoothPlaybackPosition(
  positionMs: number,
  isPlaying: boolean,
  buffering: boolean,
  trackId: string | undefined,
  reducedMotion: boolean
): number {
  const [livePosMs, setLivePosMs] = useState(positionMs);
  const anchorRef = useRef({
    basePosMs: positionMs,
    anchorTimeMs: typeof performance !== "undefined" ? performance.now() : 0,
    trackId,
  });

  useEffect(() => {
    anchorRef.current = {
      basePosMs: positionMs,
      anchorTimeMs: typeof performance !== "undefined" ? performance.now() : 0,
      trackId,
    };
    setLivePosMs(positionMs);
  }, [positionMs, trackId, isPlaying, buffering]);

  useEffect(() => {
    if (!isPlaying || buffering || reducedMotion) {
      return;
    }
    let rafId = 0;
    const tick = () => {
      const { basePosMs, anchorTimeMs } = anchorRef.current;
      const elapsed = Math.max(0, performance.now() - anchorTimeMs);
      const interpolated = basePosMs + Math.min(elapsed, MAX_CLOCK_INTERPOLATION_MS);
      setLivePosMs(interpolated);
      rafId = requestAnimationFrame(tick);
    };
    rafId = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(rafId);
  }, [isPlaying, buffering, reducedMotion, positionMs, trackId]);

  return isPlaying && !buffering && !reducedMotion ? livePosMs : positionMs;
}

/** Binary search for the active lyric line index at positionMs. */
export function findActiveLineIndex(
  lines: LyricLine[],
  positionMs: number
): number {
  if (lines.length === 0) return -1;
  let lo = 0;
  let hi = lines.length - 1;
  let best = 0;
  while (lo <= hi) {
    const mid = (lo + hi) >> 1;
    if (lines[mid].timeMs <= positionMs) {
      best = mid;
      lo = mid + 1;
    } else {
      hi = mid - 1;
    }
  }
  return best;
}

export function LyricsView() {
  const { state, seek } = usePlayback();
  const track = state.currentTrack;

  const {
    data: lyrics,
    isLoading,
    isError,
    error,
  } = useQuery({
    queryKey: ["lyrics", track?.id],
    queryFn: () => overtuneClient.getLyrics(track!.id),
    enabled: Boolean(track?.id),
  });

  const [manualScroll, setManualScroll] = useState(false);
  const [reducedMotion, setReducedMotion] = useState(() => {
    if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
      return false;
    }
    return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  });

  const activeLineRef = useRef<HTMLButtonElement | null>(null);
  const containerRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
      return;
    }
    const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
    const onChange = () => setReducedMotion(mq.matches);
    mq.addEventListener?.("change", onChange);
    return () => mq.removeEventListener?.("change", onChange);
  }, []);

  const isPlaying = state.status === Status.StatusPlaying;
  const livePositionMs = useSmoothPlaybackPosition(
    state.positionMs,
    isPlaying,
    state.buffering,
    track?.id,
    reducedMotion
  );

  const lines = useMemo(() => lyrics?.lines ?? [], [lyrics?.lines]);
  const isSynced = Boolean(lyrics?.isSynced && lines.length > 0);
  const activeLineIdx = isSynced
    ? findActiveLineIndex(lines, livePositionMs)
    : -1;

  // Reset manual scroll pause when track changes.
  useEffect(() => {
    setManualScroll(false);
  }, [track?.id]);

  // Auto-scroll to the active synchronized lyric line unless user is manually browsing.
  useEffect(() => {
    if (!isSynced || manualScroll || activeLineIdx < 0) return;
    const el = activeLineRef.current;
    if (el && typeof el.scrollIntoView === "function") {
      el.scrollIntoView({
        behavior: reducedMotion ? "auto" : "smooth",
        block: "center",
      });
    }
  }, [activeLineIdx, isSynced, manualScroll, reducedMotion]);

  if (!track) return null;

  return (
    <div
      ref={containerRef}
      onWheel={() => {
        if (isSynced && !manualScroll) setManualScroll(true);
      }}
      onTouchStart={() => {
        if (isSynced && !manualScroll) setManualScroll(true);
      }}
      className="relative mx-auto flex min-h-full w-full max-w-4xl flex-col px-6 py-6 pb-28 sm:px-10"
    >
      <LyricsHeader
        track={track}
        isPlaying={isPlaying}
        isSynced={isSynced}
        hasLyrics={Boolean(lyrics?.available)}
      />

      {isLoading ? (
        <LyricsEmptyState loading />
      ) : isError ? (
        <LyricsEmptyState
          error={error instanceof Error ? error.message : String(error)}
        />
      ) : !lyrics?.available ? (
        <LyricsEmptyState />
      ) : isSynced ? (
        <div className="space-y-4 py-10">
          {lines.map((line, idx) => {
            const status =
              idx === activeLineIdx
                ? "active"
                : idx < activeLineIdx
                  ? "past"
                  : "upcoming";
            return (
              <LyricsLine
                key={`${line.timeMs}-${idx}`}
                ref={status === "active" ? activeLineRef : undefined}
                text={line.text}
                timeMs={line.timeMs}
                endTimeMs={
                  line.endTimeMs && line.endTimeMs > line.timeMs
                    ? line.endTimeMs
                    : idx === lines.length - 1 && state.durationMs > line.timeMs
                      ? state.durationMs
                      : undefined
                }
                words={line.words ?? undefined}
                status={status}
                positionMs={status === "active" ? livePositionMs : undefined}
                reducedMotion={reducedMotion}
                onSeek={(ms) => {
                  setManualScroll(false);
                  void seek(ms);
                }}
              />
            );
          })}
        </div>
      ) : (
        <div className="py-8">
          <pre className="whitespace-pre-wrap font-sans text-xl leading-[1.75] text-[#F5EDE7]/85">
            {lyrics.plainLyrics}
          </pre>
        </div>
      )}

      {isSynced && manualScroll && (
        <div className="sticky bottom-8 mt-auto flex justify-center pt-4">
          <button
            type="button"
            onClick={() => {
              setManualScroll(false);
              activeLineRef.current?.scrollIntoView({
                behavior: reducedMotion ? "auto" : "smooth",
                block: "center",
              });
            }}
            className="inline-flex items-center gap-2 rounded-full border border-[#F0B994]/35 bg-[#151110]/90 px-4 py-2 text-xs font-medium text-[#F0B994] shadow-xl backdrop-blur-md transition hover:bg-[#1E1714] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#F0B994]"
          >
            <ArrowDownCircle className="h-4 w-4 text-[#F0B994]" />
            Sync to Active Line
          </button>
        </div>
      )}
    </div>
  );
}
