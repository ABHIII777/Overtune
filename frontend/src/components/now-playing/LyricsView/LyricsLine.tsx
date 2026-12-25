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
        className={`group relative block w-full origin-left rounded-xl px-4 py-1.5 text-left text-[26px] leading-[1.24] font-semibold tracking-tight focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#F0B994] sm:text-[34px] lg:text-[38px] lg:leading-[1.22] ${baseTransition} ${
          isActive
            ? reducedMotion
              ? "translate-x-1 opacity-100"
              : "translate-x-1.5 scale-[1.03] opacity-100"
            : isPast
              ? "translate-x-0 scale-100 opacity-35 hover:opacity-65"
              : "translate-x-0 scale-100 opacity-55 hover:opacity-85"
        }`}
      >
        <span
          aria-hidden="true"
          className={`pointer-events-none absolute left-0 top-1/2 w-[3px] -translate-y-1/2 rounded-full bg-[#F0B994] ${
            reducedMotion ? "" : "transition-all duration-500 ease-out"
          } ${
            isActive
              ? "h-8 opacity-100 shadow-[0_0_16px_rgba(240,185,148,0.7)]"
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

              if (isCurrentWord && !reducedMotion) {
                return (
                  <span
                    key={`${w.timeMs}-${idx}`}
                    data-word-state="active"
                    data-word-progress={wordPct}
                    className="relative inline-block -translate-y-[1px] scale-[1.04] transition-transform duration-150 ease-out"
                  >
                    <span className="text-[#F5EDE7]/35">{w.text}</span>
                    <span
                      aria-hidden="true"
                      style={{ width: `${wordPct}%` }}
                      className="pointer-events-none absolute inset-y-0 left-0 overflow-hidden whitespace-nowrap text-[#F0B994] drop-shadow-[0_0_18px_rgba(240,185,148,0.7)]"
                    >
                      {w.text}
                    </span>
                  </span>
                );
              }

              return (
                <span
                  key={`${w.timeMs}-${idx}`}
                  data-word-state={
                    isCurrentWord ? "active" : isSung ? "sung" : "upcoming"
                  }
                  className={`inline-block ${
                    reducedMotion
                      ? ""
                      : "transition-colors duration-200 ease-out"
                  } ${
                    isCurrentWord
                      ? "text-[#F0B994]"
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
            className={
              isActive
                ? "text-[#F5EDE7] drop-shadow-[0_0_24px_rgba(240,185,148,0.38)]"
                : isPast
                  ? "text-[#A39891]"
                  : "text-[#F5EDE7]/80"
            }
          >
            {text || "♪"}
          </span>
        )}
      </button>
    );
  })
);
