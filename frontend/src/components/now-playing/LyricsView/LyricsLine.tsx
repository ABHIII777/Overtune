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
      : "transition-all duration-500 ease-out";

    return (
      <button
        ref={ref}
        type="button"
        onClick={() => onSeek(timeMs)}
        data-status={status}
        data-synced-mode={hasWordTiming ? "word" : "line"}
        className={`block w-full rounded-xl px-3 py-2 text-left text-2xl font-medium tracking-tight focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#F0B994] sm:text-[32px] sm:leading-[1.28] ${baseTransition} ${
          isActive
            ? "translate-x-1 opacity-100"
            : isPast
              ? "opacity-40 hover:opacity-70"
              : "opacity-65 hover:opacity-90"
        }`}
      >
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

              return (
                <span
                  key={`${w.timeMs}-${idx}`}
                  data-word-state={
                    isCurrentWord ? "active" : isSung ? "sung" : "upcoming"
                  }
                  className={`${
                    reducedMotion ? "" : "transition-colors duration-200"
                  } ${
                    isCurrentWord
                      ? "text-[#F0B994] drop-shadow-[0_0_16px_rgba(240,185,148,0.45)]"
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
                ? "text-[#F0B994] drop-shadow-[0_0_20px_rgba(240,185,148,0.28)]"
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
