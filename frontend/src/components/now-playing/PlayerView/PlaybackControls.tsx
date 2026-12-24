import {
  Pause,
  Play,
  Repeat,
  Repeat1,
  Shuffle,
  SkipBack,
  SkipForward,
  Volume2,
  VolumeX,
} from "lucide-react";
import { RepeatMode } from "../../../../bindings/overtune/internal/playback/models";

interface PlaybackControlsProps {
  isPlaying: boolean;
  shuffle: boolean;
  repeat: RepeatMode;
  volume: number;
  isMuted: boolean;
  onTogglePlayPause: () => void;
  onPrevious: () => void;
  onNext: () => void;
  onToggleShuffle: () => void;
  onCycleRepeat: () => void;
  onSetVolume: (v: number) => void;
  onToggleMute: () => void;
}

export function PlaybackControls({
  isPlaying,
  shuffle,
  repeat,
  volume,
  isMuted,
  onTogglePlayPause,
  onPrevious,
  onNext,
  onToggleShuffle,
  onCycleRepeat,
  onSetVolume,
  onToggleMute,
}: PlaybackControlsProps) {
  const effectiveVol = isMuted ? 0 : volume;

  return (
    <div className="w-full space-y-5">
      {/* Primary Transport */}
      <div className="flex items-center justify-center gap-5 lg:justify-start">
        <button
          type="button"
          onClick={onToggleShuffle}
          aria-label="Toggle shuffle"
          aria-pressed={shuffle}
          className={`rounded-full p-2 transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#E9B995] ${
            shuffle
              ? "bg-[#E9B995]/15 text-[#E9B995]"
              : "text-[#92908D] hover:bg-white/[0.06] hover:text-[#F2E9DF]"
          }`}
        >
          <Shuffle className="h-4 w-4" />
        </button>

        <button
          type="button"
          onClick={onPrevious}
          aria-label="Previous track"
          className="rounded-full p-2.5 text-[#F2E9DF]/85 transition hover:bg-white/[0.06] hover:text-[#F2E9DF] active:scale-95 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#E9B995]"
        >
          <SkipBack className="h-5 w-5 fill-current" />
        </button>

        <button
          type="button"
          onClick={onTogglePlayPause}
          aria-label={isPlaying ? "Pause" : "Play"}
          className="flex h-14 w-14 items-center justify-center rounded-full bg-[#F0B994] text-[#1A120D] shadow-[0_12px_32px_rgba(240,185,148,0.28)] transition hover:scale-105 hover:bg-[#F7C9A6] active:scale-95 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#F0B994] focus-visible:ring-offset-2 focus-visible:ring-offset-[#0B0908]"
        >
          {isPlaying ? (
            <Pause className="h-6 w-6 fill-[#1A120D]" />
          ) : (
            <Play className="ml-0.5 h-6 w-6 fill-[#1A120D]" />
          )}
        </button>

        <button
          type="button"
          onClick={onNext}
          aria-label="Next track"
          className="rounded-full p-2.5 text-[#F2E9DF]/85 transition hover:bg-white/[0.06] hover:text-[#F2E9DF] active:scale-95 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#E9B995]"
        >
          <SkipForward className="h-5 w-5 fill-current" />
        </button>

        <button
          type="button"
          onClick={onCycleRepeat}
          aria-label="Cycle repeat mode"
          className={`rounded-full p-2 transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#E9B995] ${
            repeat !== RepeatMode.RepeatOff
              ? "bg-[#E9B995]/15 text-[#E9B995]"
              : "text-[#92908D] hover:bg-white/[0.06] hover:text-[#F2E9DF]"
          }`}
        >
          {repeat === RepeatMode.RepeatOne ? (
            <Repeat1 className="h-4 w-4" />
          ) : (
            <Repeat className="h-4 w-4" />
          )}
        </button>
      </div>

      {/* Volume */}
      <div className="flex items-center gap-3">
        <button
          type="button"
          onClick={onToggleMute}
          aria-label={isMuted ? "Unmute" : "Mute"}
          className="rounded-md p-1 text-[#A39891] transition hover:text-[#F5EDE7] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#F0B994]"
        >
          {isMuted || volume === 0 ? (
            <VolumeX className="h-4 w-4" />
          ) : (
            <Volume2 className="h-4 w-4" />
          )}
        </button>
        <input
          type="range"
          aria-label="Player volume"
          min={0}
          max={1}
          step={0.01}
          value={effectiveVol}
          onChange={(e) => onSetVolume(Number(e.target.value))}
          style={{
            background: `linear-gradient(to right, #F0B994 ${effectiveVol * 100}%, rgba(245, 237, 231, 0.14) ${effectiveVol * 100}%)`,
          }}
          className="overtune-range h-1.5 flex-1 cursor-pointer appearance-none rounded-full transition-all focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#F0B994]"
        />
      </div>
    </div>
  );
}
