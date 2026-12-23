import { Pause, Play } from "lucide-react";
import type { Track } from "../../../services/overtuneClient";
import { formatDuration, highResArtwork } from "../../../utils/format";

interface CurrentTrackProps {
  track: Track;
  isPlaying: boolean;
  isBuffering: boolean;
  onTogglePlayPause: () => void;
}

export function CurrentTrack({
  track,
  isPlaying,
  isBuffering,
  onTogglePlayPause,
}: CurrentTrackProps) {
  return (
    <div className="flex items-center gap-3.5 rounded-xl border border-white/10 bg-white/[0.06] px-3.5 py-2.5 backdrop-blur-md">
      <button
        type="button"
        onClick={onTogglePlayPause}
        aria-label={isPlaying ? "Pause current track" : "Play current track"}
        className="group relative h-11 w-11 shrink-0 overflow-hidden rounded-lg bg-zinc-900 ring-1 ring-white/10"
      >
        <img
          src={highResArtwork(track.artworkUrl)}
          alt={track.albumTitle}
          className="h-full w-full object-cover"
        />
        <span className="absolute inset-0 flex items-center justify-center bg-black/50 opacity-0 transition group-hover:opacity-100">
          {isPlaying ? (
            <Pause className="h-4 w-4 fill-white text-white" />
          ) : (
            <Play className="ml-0.5 h-4 w-4 fill-white text-white" />
          )}
        </span>
      </button>

      <div className="min-w-0 flex-1">
        <p className="truncate text-sm font-semibold text-white">{track.title}</p>
        <p className="truncate text-xs text-zinc-400">
          {track.artistName}
          {track.albumTitle ? ` · ${track.albumTitle}` : ""}
        </p>
      </div>

      <div className="flex items-center gap-3">
        <span className="rounded-full bg-sky-500/15 px-2.5 py-0.5 text-[11px] font-medium text-sky-300">
          {isBuffering ? "Buffering" : isPlaying ? "Playing" : "Paused"}
        </span>
        <span className="text-xs tabular-nums text-zinc-400">
          {formatDuration(track.durationMs)}
        </span>
      </div>
    </div>
  );
}
