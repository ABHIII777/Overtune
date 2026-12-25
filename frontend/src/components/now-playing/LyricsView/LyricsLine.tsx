import { forwardRef, memo, type CSSProperties, type ReactNode } from "react";
import type { LyricWord } from "../../../../bindings/overtune/internal/lyrics/models";

type WordState = "sung" | "active" | "upcoming";

interface LyricsLineProps {
  text: string;
  timeMs: number;
  endTimeMs?: number;
  words?: LyricWord[] | null;
  status: "past" | "active" | "upcoming";
  /** Only passed for the active line so past/upcoming lines avoid tick rerenders. */
  positionMs?: number;
  reducedMotion?: boolean;
  onSeek: (timeMs: number) => void;
}

function clampProgress(value: number): number {
  if (!Number.isFinite(value)) return 0;
  return Math.max(0, Math.min(1, value));
}

function hasValidWordTiming(words: LyricWord[] | null | undefined): words is LyricWord[] {
  return (
    Array.isArray(words) &&
    words.length > 0 &&
    words.every(
      (word) =>
        word &&
        typeof word.text === "string" &&
        Number.isFinite(word.timeMs)
    )
  );
}

/**
 * Resolve the display end of a word without inventing timestamps:
 * an explicit end is preferred, otherwise the next word's real start or the
 * line's known end (next line start / track duration) is used as a bound.
 */
function resolveWordEnd(
  word: LyricWord,
  index: number,
  words: LyricWord[],
  lineEndMs: number | undefined
): number | undefined {
  if (
    typeof word.endTimeMs === "number" &&
    Number.isFinite(word.endTimeMs) &&
    word.endTimeMs > word.timeMs
  ) {
    return word.endTimeMs;
  }
  const nextWord = words[index + 1];
  if (nextWord && nextWord.timeMs > word.timeMs) {
    return nextWord.timeMs;
  }
  if (lineEndMs !== undefined && lineEndMs > word.timeMs) {
    return lineEndMs;
  }
  return undefined;
}

function findActiveWordIndex(words: LyricWord[], positionMs: number): number {
  let lo = 0;
  let hi = words.length - 1;
  let best = -1;
  while (lo <= hi) {
    const mid = (lo + hi) >> 1;
    if (words[mid].timeMs <= positionMs) {
      best = mid;
      lo = mid + 1;
    } else {
      hi = mid - 1;
    }
  }
  return best;
}

interface KaraokeWordProps {
  text: string;
  state: WordState;
  /** 0..1 within the word's actual timed window (only used while active). */
  progress: number;
}

const KaraokeWord = memo(function KaraokeWord({
  text,
  state,
  progress,
}: KaraokeWordProps) {
  const pct = state === "active" ? Math.round(clampProgress(progress) * 100) : undefined;
  const style =
    state === "active"
      ? ({
          "--karaoke-progress": `${clampProgress(progress) * 100}%`,
        } as CSSProperties)
      : undefined;

  return (
    <span
      className="karaoke-word inline-block"
      data-word-state={state}
      data-word-progress={pct}
      data-text={text}
      style={style}
    >
      {text}
    </span>
  );
});

export const LyricsLine = memo(
  forwardRef<HTMLButtonElement, LyricsLineProps>(function LyricsLine(
    {
      text,
      timeMs,
      endTimeMs,
      words,
      status,
      positionMs,
      reducedMotion = false,
      onSeek,
    },
    ref
  ) {
    const isActive = status === "active";
    const isPast = status === "past";
    const hasWordTiming = hasValidWordTiming(words);
    const lineEndMs =
      endTimeMs !== undefined && endTimeMs > timeMs ? endTimeMs : undefined;
    const position = isActive ? positionMs ?? timeMs : 0;

    const lineProgress = lineEndMs
      ? isActive
        ? clampProgress((position - timeMs) / (lineEndMs - timeMs))
        : isPast
          ? 1
          : 0
      : isPast
        ? 1
        : 0;
    const linePct = Math.round(lineProgress * 100);
    const canShowLineProgress = Boolean(lineEndMs);

    let wordNodes: ReactNode = null;
    if (hasWordTiming) {
      const activeWordIndex = isActive
        ? findActiveWordIndex(words, position)
        : -1;

      wordNodes = (
        <span className="flex flex-wrap items-baseline gap-x-[0.24em]">
          {words.map((word, index) => {
            const start = word.timeMs;
            const end = resolveWordEnd(word, index, words, lineEndMs);

            let state: WordState;
            let progress = 0;

            if (isPast) {
              state = "sung";
            } else if (!isActive || position < start) {
              state = "upcoming";
            } else if (end !== undefined && position >= end) {
              state = "sung";
            } else if (index === activeWordIndex) {
              state = "active";
              progress =
                end !== undefined ? (position - start) / (end - start) : 1;
            } else {
              state = "sung";
            }

            return (
              <KaraokeWord
                key={`${word.timeMs}-${index}`}
                text={word.text}
                state={state}
                progress={progress}
              />
            );
          })}
        </span>
      );
    }

    return (
      <button
        ref={ref}
        type="button"
        onClick={() => onSeek(timeMs)}
        aria-label={text || "♪"}
        aria-current={isActive ? "true" : undefined}
        data-status={status}
        data-synced-mode={hasWordTiming ? "word" : "line"}
        data-line-progress={
          isActive && canShowLineProgress ? linePct : undefined
        }
        data-time-ms={timeMs}
        className={`m-lyrics-line group relative block w-full text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#F0B994] ${
          reducedMotion ? "m-lyrics-line-static" : ""
        }`}
      >
        {wordNodes ?? (
          <span className="m-lyrics-line-text">{text || "♪"}</span>
        )}

        {isActive && canShowLineProgress && !hasWordTiming && (
          <span
            aria-hidden="true"
            className="m-lyrics-progress-track pointer-events-none absolute bottom-0 left-6 h-[2px] w-[min(11rem,calc(100%-3rem))] overflow-hidden rounded-full bg-white/[0.08]"
          >
            <span
              className="m-lyrics-progress-fill block h-full rounded-full bg-gradient-to-r from-[#E9B995] to-[#FFE0C4]"
              style={{ width: `${linePct}%` }}
            />
          </span>
        )}
      </button>
    );
  })
);
