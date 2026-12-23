import { useEffect, useRef, useState } from "react";
import { formatDuration } from "../../../utils/format";

interface ProgressBarProps {
  positionMs: number;
  durationMs: number;
  isPlaying: boolean;
  isBuffering: boolean;
  trackId: string;
  onSeek: (ms: number) => void;
}

export function ProgressBar({
  positionMs,
  durationMs,
  isPlaying,
  isBuffering,
  trackId,
  onSeek,
}: ProgressBarProps) {
  const [displayPosMs, setDisplayPosMs] = useState(positionMs || 0);
  const scrubbingRef = useRef(false);

  useEffect(() => {
    if (!scrubbingRef.current) {
      setDisplayPosMs(positionMs || 0);
    }
  }, [positionMs, trackId, isPlaying, isBuffering]);

  useEffect(() => {
    if (!isPlaying || isBuffering) return;
    const basePos = positionMs || 0;
    const startedAt = Date.now();
    const id = window.setInterval(() => {
      if (scrubbingRef.current) return;
      const elapsed = Math.min(Date.now() - startedAt, 750);
      const next = basePos + elapsed;
      setDisplayPosMs(durationMs > 0 ? Math.min(next, durationMs) : next);
    }, 200);
    return () => window.clearInterval(id);
  }, [isPlaying, isBuffering, trackId, positionMs, durationMs]);

  const elapsedMs = durationMs > 0 ? Math.min(displayPosMs, durationMs) : displayPosMs;
  const sliderVal = durationMs > 0 ? elapsedMs : 0;
  const pct =
    durationMs > 0 ? Math.min(100, Math.max(0, (elapsedMs / durationMs) * 100)) : 0;

  return (
    <div className="w-full space-y-1.5">
      <div className="relative flex items-center">
        <input
          type="range"
          aria-label="Seek track position"
          min={0}
          max={durationMs || 100}
          value={sliderVal}
          disabled={durationMs === 0}
          onPointerDown={() => {
            scrubbingRef.current = true;
          }}
          onPointerUp={() => {
            scrubbingRef.current = false;
          }}
          onBlur={() => {
            scrubbingRef.current = false;
          }}
          onChange={(e) => {
            const next = Number(e.target.value);
            setDisplayPosMs(next);
            onSeek(next);
          }}
          style={{
            background: `linear-gradient(to right, rgb(255 255 255 / 0.92) ${pct}%, rgba(255, 255, 255, 0.16) ${pct}%)`,
          }}
          className="overtune-range h-1.5 w-full cursor-pointer appearance-none rounded-full transition-all focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-400 disabled:cursor-default disabled:opacity-40"
        />
      </div>

      <div className="flex items-center justify-between text-[11px] font-medium tabular-nums text-zinc-400">
        <span>{formatDuration(elapsedMs)}</span>
        <span className="text-zinc-500">
          {isBuffering
            ? "Buffering..."
            : durationMs > 0
              ? `-${formatDuration(Math.max(0, durationMs - elapsedMs))}`
              : "--:--"}
        </span>
      </div>
    </div>
  );
}
