import { Heart, Pause, Play, Plus } from "lucide-react";
import type { Track } from "../../services/overtuneClient";
import { formatDuration } from "../../utils/format";

interface TrackRowProps {
  track: Track;
  index?: number;
  isCurrent?: boolean;
  isPlaying?: boolean;
  onPlay: (track: Track) => void;
  onToggleLike: (trackId: string) => void;
  onAddToQueue?: (trackId: string) => void;
}

export function TrackRow({
  track,
  index,
  isCurrent = false,
  isPlaying = false,
  onPlay,
  onToggleLike,
  onAddToQueue,
}: TrackRowProps) {
  return (
    <div
      className={`group flex items-center gap-3 rounded-lg px-3 py-2 transition-colors ${
        isCurrent
          ? "bg-white/[0.08] text-white"
          : "hover:bg-white/[0.04] text-zinc-200"
      }`}
    >
      <button
        type="button"
        onClick={() => onPlay(track)}
        aria-label={`Play ${track.title}`}
        className="relative flex h-10 w-10 shrink-0 items-center justify-center overflow-hidden rounded-md bg-zinc-900"
      >
        <img
          src={track.artworkUrl}
          alt={track.albumTitle}
          className="h-full w-full object-cover"
        />
        <span
          className={`absolute inset-0 flex items-center justify-center bg-black/55 transition-opacity ${
            isCurrent ? "opacity-100" : "opacity-0 group-hover:opacity-100"
          }`}
        >
          {isCurrent && isPlaying ? (
            <Pause className="h-4 w-4 fill-white text-white" />
          ) : (
            <Play className="h-4 w-4 fill-white text-white ml-0.5" />
          )}
        </span>
      </button>

      {typeof index === "number" && (
        <span className="w-5 text-center text-xs tabular-nums text-zinc-500">
          {index + 1}
        </span>
      )}

      <div className="min-w-0 flex-1">
        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={() => onPlay(track)}
            className={`truncate text-left text-sm font-medium ${
              isCurrent ? "text-sky-400" : "text-zinc-100"
            }`}
          >
            {track.title}
          </button>
          {track.bpm ? (
            <span className="hidden rounded bg-white/[0.05] px-1.5 py-0.5 text-[10px] tabular-nums text-zinc-400 sm:inline-block">
              {track.bpm} BPM
            </span>
          ) : null}
        </div>
        <p className="truncate text-xs text-zinc-400">
          {track.artistName} · {track.albumTitle}
        </p>
      </div>

      <div className="flex items-center gap-1.5">
        {onAddToQueue && (
          <button
            type="button"
            onClick={() => onAddToQueue(track.id)}
            aria-label={`Add ${track.title} to queue`}
            title="Add to queue"
            className="rounded-md p-1.5 text-zinc-500 opacity-0 transition hover:bg-white/10 hover:text-zinc-200 group-hover:opacity-100"
          >
            <Plus className="h-4 w-4" />
          </button>
        )}
        <button
          type="button"
          onClick={() => onToggleLike(track.id)}
          aria-label={track.isLiked ? `Unlike ${track.title}` : `Like ${track.title}`}
          className={`rounded-md p-1.5 transition hover:bg-white/10 ${
            track.isLiked
              ? "text-rose-400 opacity-100"
              : "text-zinc-500 opacity-0 group-hover:opacity-100 hover:text-zinc-200"
          }`}
        >
          <Heart className={`h-4 w-4 ${track.isLiked ? "fill-rose-400" : ""}`} />
        </button>
        <span className="w-11 text-right text-xs tabular-nums text-zinc-500">
          {formatDuration(track.durationMs)}
        </span>
      </div>
    </div>
  );
}
