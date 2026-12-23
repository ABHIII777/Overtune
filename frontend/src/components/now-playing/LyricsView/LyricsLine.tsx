import { forwardRef } from "react";

interface LyricsLineProps {
  text: string;
  timeMs: number;
  status: "past" | "active" | "upcoming";
  onSeek: (timeMs: number) => void;
}

export const LyricsLine = forwardRef<HTMLButtonElement, LyricsLineProps>(
  function LyricsLine({ text, timeMs, status, onSeek }, ref) {
    const isActive = status === "active";
    const isPast = status === "past";

    return (
      <button
        ref={ref}
        type="button"
        onClick={() => onSeek(timeMs)}
        className={`block w-full rounded-lg px-2 py-1 text-left text-2xl font-semibold tracking-tight transition-all duration-300 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-400 sm:text-[28px] sm:leading-snug ${
          isActive
            ? "scale-[1.01] text-white"
            : isPast
              ? "text-zinc-500/75 hover:text-zinc-300"
              : "text-zinc-400 hover:text-zinc-200"
        }`}
      >
        {text || "♪"}
      </button>
    );
  }
);
