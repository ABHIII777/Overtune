import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type CSSProperties,
} from "react";
import { useQuery } from "@tanstack/react-query";
import { ArrowDownCircle } from "lucide-react";
import { usePlayback } from "../../../hooks/usePlayback";
import { overtuneClient } from "../../../services/overtuneClient";
import { LyricsHeader } from "./LyricsHeader";
import { LyricsLine } from "./LyricsLine";
import { LyricsEmptyState } from "./LyricsEmptyState";
import { Status } from "../../../../bindings/overtune/internal/playback/models";
import type { LyricLine } from "../../../../bindings/overtune/internal/lyrics/models";

export const LYRICS_VISIBLE_LINES = 17;
const MIN_LINE_SLOT_PX = 48;
const MAX_LINE_SLOT_PX = 60;
const LINE_FONT_SIZE_RATIO = 0.82;
const DEFAULT_LINE_SLOT_PX = 48;

interface LyricsLayout {
  /** Height of one lyric row (single-line height + vertical rhythm). */
  slotPx: number;
  /** Fixed lyrics viewport height. */
  viewportPx: number;
  /** How many lyric rows physically fit in this viewport (max 17). */
  visibleLines: number;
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

/**
 * Normalize provider lines without discarding timing information. Preserves
 * word timing when present and sorts entries defensively by their line start.
 */
function normalizeLines(rawLines: LyricLine[] | null | undefined): LyricLine[] {
  if (!Array.isArray(rawLines)) return [];
  const normalized: Array<{ line: LyricLine; index: number }> = [];
  rawLines.forEach((rawLine, index) => {
    if (!rawLine || typeof rawLine.text !== "string") return;
    const legacy = rawLine as LyricLine & {
      startMs?: number;
      endMs?: number;
    };
    const timeMs = Number.isFinite(rawLine.timeMs)
      ? rawLine.timeMs
      : Number.isFinite(legacy.startMs)
        ? (legacy.startMs as number)
        : NaN;
    if (!Number.isFinite(timeMs)) return;

    const endTimeMs =
      typeof rawLine.endTimeMs === "number" && Number.isFinite(rawLine.endTimeMs)
        ? rawLine.endTimeMs
        : typeof legacy.endMs === "number" && Number.isFinite(legacy.endMs)
          ? legacy.endMs
          : undefined;
    normalized.push({
      line: {
        ...rawLine,
        timeMs,
        ...(endTimeMs !== undefined ? { endTimeMs } : {}),
      },
      index,
    });
  });
  return normalized
    .sort((a, b) =>
      a.line.timeMs === b.line.timeMs
        ? a.index - b.index
        : a.line.timeMs - b.line.timeMs
    )
    .map(({ line }) => line);
}

function hasWordTiming(lines: LyricLine[]): boolean {
  return lines.some(
    (line) =>
      Array.isArray(line.words) &&
      line.words.length > 0 &&
      line.words.every((word) => Number.isFinite(word.timeMs))
  );
}

function usePrefersReducedMotion(): boolean {
  const [reducedMotion, setReducedMotion] = useState(() => {
    if (
      typeof window === "undefined" ||
      typeof window.matchMedia !== "function"
    ) {
      return false;
    }
    return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  });

  useEffect(() => {
    if (
      typeof window === "undefined" ||
      typeof window.matchMedia !== "function"
    ) {
      return;
    }
    const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
    const onChange = () => setReducedMotion(mq.matches);
    setReducedMotion(mq.matches);
    if (typeof mq.addEventListener === "function") {
      mq.addEventListener("change", onChange);
      return () => mq.removeEventListener("change", onChange);
    }
    // Safari < 14 fallback
    mq.addListener?.(onChange);
    return () => mq.removeListener?.(onChange);
  }, []);

  return reducedMotion;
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

  const reducedMotion = usePrefersReducedMotion();
  const [manualScroll, setManualScroll] = useState(false);
  const [layout, setLayout] = useState<LyricsLayout>({
    slotPx: DEFAULT_LINE_SLOT_PX,
    viewportPx: DEFAULT_LINE_SLOT_PX * LYRICS_VISIBLE_LINES,
    visibleLines: LYRICS_VISIBLE_LINES,
  });

  const measureRef = useRef<HTMLDivElement | null>(null);
  const viewportRef = useRef<HTMLDivElement | null>(null);
  const activeLineRef = useRef<HTMLButtonElement | null>(null);
  const lastScrollKeyRef = useRef("");
  const previousTrackIdRef = useRef<string | undefined>(undefined);
  const pendingInstantScrollRef = useRef(true);

  const isPlaying = state.status === Status.StatusPlaying;

  // Playback position is read directly from Overtune's playback clock (pushed
  // by the backend every 500ms). No independent animation/playback timer is
  // created here, so pause, buffering, seeks and track changes stay exact.
  const positionMs = state.positionMs;

  const lines = useMemo(() => normalizeLines(lyrics?.lines), [lyrics?.lines]);
  const isSynced = Boolean(lyrics?.isSynced && lines.length > 0);
  const hasWords = useMemo(() => hasWordTiming(lines), [lines]);
  const activeLineIdx = isSynced
    ? findActiveLineIndex(lines, positionMs)
    : -1;

  const trackDurationMs =
    state.durationMs > 0 ? state.durationMs : track?.durationMs || 0;

  // Measure only the available lyrics viewport area (not on playback ticks).
  const measureLayout = useCallback(() => {
    const el = measureRef.current;
    if (!el) return;
    const availablePx = el.clientHeight;
    if (!Number.isFinite(availablePx) || availablePx <= 0) return;

    const availableRaw = Math.floor((availablePx + 0.5) / MIN_LINE_SLOT_PX);
    const maxRows = Math.min(
      LYRICS_VISIBLE_LINES,
      Math.max(1, availableRaw)
    );
    // Keep an odd row count so the centered active row always has a whole
    // number of full rows above and below instead of slicing an edge row.
    const visibleLines = Math.max(1, maxRows % 2 === 0 ? maxRows - 1 : maxRows);
    const idealSlot = availablePx / visibleLines;
    const slotPx = Math.min(
      MAX_LINE_SLOT_PX,
      Math.max(MIN_LINE_SLOT_PX, idealSlot)
    );
    // Fill the measured area when rows can expand, otherwise cap at the
    // maximum row rhythm. Either way the viewport contains only whole rows.
    const viewportPx =
      slotPx >= idealSlot
        ? availablePx
        : Math.round(visibleLines * slotPx * 100) / 100;

    setLayout((previous) =>
      Math.abs(previous.slotPx - slotPx) < 0.05 &&
      Math.abs(previous.viewportPx - viewportPx) < 0.05 &&
      previous.visibleLines === visibleLines
        ? previous
        : { slotPx, viewportPx, visibleLines }
    );
  }, []);

  useEffect(() => {
    measureLayout();
    const el = measureRef.current;
    let observer: ResizeObserver | undefined;
    if (typeof ResizeObserver !== "undefined" && el) {
      observer = new ResizeObserver(measureLayout);
      observer.observe(el);
    }
    window.addEventListener("resize", measureLayout);
    return () => {
      observer?.disconnect();
      window.removeEventListener("resize", measureLayout);
    };
  }, [measureLayout, isSynced, Boolean(track?.id)]);

  // Track changes reset manual browsing, scroll position and animation state.
  // Auto-scroll runs only when the active line (or layout/track) changes, never
  // on every playback-position update.
  useEffect(() => {
    const trackChanged = previousTrackIdRef.current !== track?.id;
    if (trackChanged) {
      previousTrackIdRef.current = track?.id;
      lastScrollKeyRef.current = "";
      pendingInstantScrollRef.current = true;
      if (manualScroll) setManualScroll(false);
      if (viewportRef.current) viewportRef.current.scrollTop = 0;
    }

    if (!isSynced || manualScroll || activeLineIdx < 0) return;

    const scrollKey = `${track?.id ?? ""}:${activeLineIdx}:${layout.viewportPx}:${layout.slotPx}`;
    if (lastScrollKeyRef.current === scrollKey) return;
    lastScrollKeyRef.current = scrollKey;

    const viewport = viewportRef.current;
    const el = activeLineRef.current;
    if (!viewport || !el) return;

    const behavior: ScrollBehavior =
      reducedMotion || pendingInstantScrollRef.current ? "auto" : "smooth";
    pendingInstantScrollRef.current = false;

    const targetTop = Math.max(
      0,
      el.offsetTop - viewport.clientHeight / 2 + el.offsetHeight / 2
    );
    let clampedTop = targetTop;
    const maxScroll = viewport.scrollHeight - viewport.clientHeight;
    if (maxScroll > 0) {
      clampedTop = Math.min(clampedTop, maxScroll);
    }

    if (typeof viewport.scrollTo === "function") {
      viewport.scrollTo({ top: clampedTop, behavior });
    } else if (typeof el.scrollIntoView === "function") {
      el.scrollIntoView({ behavior, block: "center" });
    } else {
      viewport.scrollTop = clampedTop;
    }
  }, [
    activeLineIdx,
    isSynced,
    layout.slotPx,
    layout.viewportPx,
    manualScroll,
    reducedMotion,
    track?.id,
  ]);

  const handleSeek = useCallback(
    (ms: number) => {
      lastScrollKeyRef.current = "";
      setManualScroll(false);
      void seek(ms);
    },
    [seek]
  );

  const handleResumeSync = useCallback(() => {
    lastScrollKeyRef.current = "";
    setManualScroll(false);
  }, []);

  const handleManualScroll = useCallback(() => {
    setManualScroll((current) => (current ? current : true));
  }, []);

  if (!track) return null;

  // Editorial lyrics size leaves breathing room inside each row: the line box
  // tracks the row slot (~1.22x the font size) so adjacent lines never collide.
  const fontSizePx =
    Math.round(
      Math.min(
        58,
        Math.max(30, layout.slotPx * LINE_FONT_SIZE_RATIO)
      ) * 10
    ) / 10;
  const shellStyle = {
    "--lyrics-line-slot": `${layout.slotPx}px`,
    "--lyrics-font-size": `${fontSizePx}px`,
  } as CSSProperties;

  return (
    <div
      className="m-lyrics-shell relative mx-auto flex h-full min-h-0 w-full max-w-5xl flex-col overflow-hidden px-5 pt-2 pb-[100px] sm:px-10"
      style={shellStyle}
      data-reduced-motion={reducedMotion ? "true" : "false"}
    >
      <div className="shrink-0">
        <LyricsHeader
          track={track}
          isPlaying={isPlaying}
          isSynced={isSynced}
          hasLyrics={Boolean(lyrics?.available)}
          syncMode={hasWords ? "word" : "line"}
        />
      </div>

      <div
        ref={measureRef}
        className="relative mt-2 flex min-h-0 flex-1 items-center justify-center"
      >
        {isLoading ? (
          <div className="h-full w-full overflow-y-auto">
            <LyricsEmptyState loading />
          </div>
        ) : isError ? (
          <div className="h-full w-full overflow-y-auto">
            <LyricsEmptyState
              error={error instanceof Error ? error.message : String(error)}
            />
          </div>
        ) : !lyrics?.available ? (
          <div className="h-full w-full overflow-y-auto">
            <LyricsEmptyState />
          </div>
        ) : isSynced ? (
          <div
            ref={viewportRef}
            data-testid="lyrics-viewport"
            data-max-visible-lines={LYRICS_VISIBLE_LINES}
            data-visible-lines={layout.visibleLines}
            data-synced-mode={hasWords ? "word" : "line"}
            data-manual-scroll={manualScroll ? "true" : "false"}
            onWheel={handleManualScroll}
            onTouchStart={handleManualScroll}
            style={{ height: `${layout.viewportPx}px` }}
            className="m-lyrics-viewport relative w-full max-h-full overflow-x-hidden overflow-y-auto pr-1"
          >
            <div
              className="m-lyrics-track w-full"
              style={{
                paddingTop: `${layout.viewportPx / 2}px`,
                paddingBottom: `${layout.viewportPx / 2}px`,
              }}
            >
              {lines.map((line, idx) => {
                const status =
                  idx === activeLineIdx
                    ? "active"
                    : idx < activeLineIdx
                      ? "past"
                      : "upcoming";
                const nextLine = lines[idx + 1];
                const resolvedEnd =
                  typeof line.endTimeMs === "number" &&
                  line.endTimeMs > line.timeMs
                    ? line.endTimeMs
                    : nextLine && nextLine.timeMs > line.timeMs
                      ? nextLine.timeMs
                      : idx === lines.length - 1 &&
                          trackDurationMs > line.timeMs
                        ? trackDurationMs
                        : undefined;
                return (
                  <LyricsLine
                    key={`${line.timeMs}-${idx}`}
                    ref={status === "active" ? activeLineRef : undefined}
                    text={line.text}
                    timeMs={line.timeMs}
                    endTimeMs={resolvedEnd}
                    words={line.words ?? undefined}
                    status={status}
                    positionMs={status === "active" ? positionMs : undefined}
                    reducedMotion={reducedMotion}
                    onSeek={handleSeek}
                  />
                );
              })}
            </div>
          </div>
        ) : (
          <div className="m-lyrics-static h-full w-full overflow-y-auto px-4 py-7 sm:px-6">
            <div className="mx-auto max-w-4xl whitespace-pre-wrap font-display text-[clamp(1.55rem,2.4vw,2.15rem)] leading-[1.55] tracking-[-0.005em] text-[#F2E7DC]/[0.84]">
              {lyrics.plainLyrics}
            </div>
          </div>
        )}
      </div>

      {isSynced && manualScroll && (
        <button
          type="button"
          onClick={handleResumeSync}
          className="absolute bottom-[112px] left-1/2 z-20 inline-flex -translate-x-1/2 items-center gap-2 rounded-full border border-[#F0B994]/35 bg-[#151110]/90 px-4 py-2 text-xs font-medium text-[#F0B994] shadow-xl backdrop-blur-md transition hover:bg-[#1E1714] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#F0B994]"
        >
          <ArrowDownCircle className="h-4 w-4 text-[#F0B994]" />
          Sync to Active Line
        </button>
      )}
    </div>
  );
}
