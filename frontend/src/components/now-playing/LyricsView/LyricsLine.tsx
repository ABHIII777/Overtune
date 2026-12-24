import { forwardRef, memo } from "react";
import type { LyricWord } from "../../../../bindings/overtune/internal/lyrics/models";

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
  if (Number.isNaN(value)) return 0;
  return Math.max(0, Math.min(1, value));
}

export const LyricsLine = memo(
  forwardRef<HTMLButtonElement, LyricsLineProps>(function LyricsLine(
    { text, timeMs, endTimeMs, words, status, positionMs, reducedMotion = false, onSeek },
    ref
  ) {
    const isActive = status === "active";
    const isPast = status === "past";
    const hasWordTiming = Boolean(words && words.length > 0);

    const baseTransition = reducedMotion
      ? ""
      : "transition-all duration-500 ease-[cubic-bezier(0.22,1,0.36,1)]";

    const lineDurationMs =
      endTimeMs && endTimeMs > timeMs ? endTimeMs - timeMs : 4000;
    const lineProgress = isActive
      ? clampProgress(((positionMs ?? timeMs) - timeMs) / lineDurationMs)
      : isPast
        ? 1
        : 0;
    const linePct = Math.round(lineProgress * 100);

    return (
      <button
        ref={ref}
        type="button"
        onClick={() => onSeek(timeMs)}
        data-status={status}
        data-synced-mode={hasWordTiming ? "word" : "line"}
        data-line-progress={isActive ? linePct : undefined}
        className={`group relative block w-full origin-left rounded-xl px-4 py-2.5 text-left text-2xl font-medium tracking-tight focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#F0B994] sm:text-[32px] sm:leading-[1.28] ${baseTransition} ${
          isActive
            ? reducedMotion
              ? "translate-x-1 opacity-100"
              : "translate-x-1.5 scale-[1.03] opacity-100"
            : isPast
              ? "translate-x-0 scale-100 opacity-35 hover:opacity-65"
              : "translate-x-0 scale-100 opacity-60 hover:opacity-85"
        }`}
      >
        <span
          aria-hidden="true"
          className={`pointer-events-none absolute left-0 top-1/2 w-[3px] -translate-y-1/2 rounded-full bg-[#F0B994] ${
            reducedMotion ? "" : "transition-all duration-500 ease-out"
          } ${
            isActive
              ? "h-7 opacity-100 shadow-[0_0_14px_rgba(240,185,148,0.65)]"
              : "h-2 opacity-0"
          }`}
        />
        {hasWordTiming && words ? (
          <span className="inline-flex flex-wrap gap-x-[0.28em] gap-y-0.5">
            {words.map((w, idx) => {
              const wordEnd =
                w.endTimeMs && w.endTimeMs > w.timeMs
                  ? w.endTimeMs
                  : endTimeMs && endTimeMs > w.timeMs
                    ? endTimeMs
                    : w.timeMs + 450;
              const pos = positionMs ?? 0;
              const isSung = isPast || (isActive && pos >= wordEnd);
              const isCurrentWord =
                isActive && pos >= w.timeMs && pos < wordEnd;
              const wordDuration = Math.max(1, wordEnd - w.timeMs);
              const wordProgress = isCurrentWord
                ? clampProgress((pos - w.timeMs) / wordDuration)
                : isSung
                  ? 1
                  : 0;
              const wordPct = Math.round(wordProgress * 100);

              return (
                <span
                  key={`${w.timeMs}-${idx}`}
                  data-word-state={
                    isCurrentWord ? "active" : isSung ? "sung" : "upcoming"
                  }
                  style={
                    isCurrentWord && !reducedMotion
                      ? {
                          backgroundImage: `linear-gradient(90deg, #F0B994 0%, #F0B994 ${wordPct}%, rgba(245, 237, 231, 0.45) ${Math.min(100, wordPct + 14)}%)`,
                          WebkitBackgroundClip: "text",
                          backgroundClip: "text",
                          color: "transparent",
                        }
                      : undefined
                  }
                  className={`inline-block ${
                    reducedMotion
                      ? ""
                      : "transition-transform duration-200 ease-out"
                  } ${
                    isCurrentWord
                      ? reducedMotion
                        ? "text-[#F0B994]"
                        : "-translate-y-[1px] scale-[1.04] drop-shadow-[0_0_18px_rgba(240,185,148,0.55)]"
                      : isSung
                        ? "text-[#F5EDE7]"
                        : "text-[#F5EDE7]/35"
                  }`}
                >
                  {w.text}
                </span>
              );
            })}
          </span>
        ) : (
          <span
            style={
              isActive && !reducedMotion
                ? {
                    backgroundImage: `linear-gradient(90deg, #F5EDE7 0%, #F0B994 ${linePct}%, rgba(245, 237, 231, 0.48) ${Math.min(100, linePct + 16)}%)`,
                    WebkitBackgroundClip: "text",
                    backgroundClip: "text",
                    color: "transparent",
                  }
                : undefined
            }
            className={
              isActive
                ? "drop-shadow-[0_0_24px_rgba(240,185,148,0.34)]" +
                  (reducedMotion ? " text-[#F0B994]" : "")
                : isPast
                  ? "text-[#A39891]"
                  : "text-[#F5EDE7]/85"
            }
          >
            {text || "♪"}
          </span>
        )}
      </button>
    );
  })
);
