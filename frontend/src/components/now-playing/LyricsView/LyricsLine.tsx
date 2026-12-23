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
        className={`block w-full rounded-lg px-2 py-1 text-left text-2xl font-medium tracking-tight transition-all duration-300 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#E9B995] sm:text-[28px] sm:leading-snug ${
          isActive
            ? "scale-[1.01] text-[#E9B995]"
            : isPast
              ? "text-[#686664] hover:text-[#92908D]"
              : "text-[#92908D] hover:text-[#F2E9DF]"
        }`}
      >
        {text || "♪"}
      </button>
    );
  }
);
