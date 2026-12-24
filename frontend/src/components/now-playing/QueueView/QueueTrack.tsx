import { useState } from "react";
import { ArrowDown, ArrowUp, GripVertical, Sparkles, ThumbsDown, X } from "lucide-react";
import type { Track } from "../../../services/overtuneClient";
import { formatTrackDuration, highResArtwork } from "../../../utils/format";
import { ArtistCredits } from "../../ui/ArtistCredits";

interface QueueTrackProps {
  track: Track;
  displayIndex: number;
  realIndex: number;
  isFirst: boolean;
  isLast: boolean;
  isRecommended?: boolean;
  recommendReason?: string;
  onPlay: (realIndex: number) => void;
  onMove: (fromRealIndex: number, toRealIndex: number) => void;
  onRemove: (realIndex: number) => void;
  onDismissRecommendation?: (realIndex: number) => void;
}

export function QueueTrack({
  track,
  displayIndex,
  realIndex,
  isFirst,
  isLast,
  isRecommended,
  recommendReason,
  onPlay,
  onMove,
  onRemove,
  onDismissRecommendation,
}: QueueTrackProps) {
  const [dragOver, setDragOver] = useState(false);

  return (
    <div
      draggable
      onDragStart={(e) => {
        e.dataTransfer.effectAllowed = "move";
        e.dataTransfer.setData("text/plain", String(realIndex));
      }}
      onDragOver={(e) => {
        e.preventDefault();
        setDragOver(true);
      }}
      onDragLeave={() => setDragOver(false)}
      onDrop={(e) => {
        e.preventDefault();
        setDragOver(false);
        const fromReal = Number(e.dataTransfer.getData("text/plain"));
        if (!Number.isNaN(fromReal) && fromReal !== realIndex) {
          onMove(fromReal, realIndex);
        }
      }}
      className={`group flex items-center gap-3 rounded-lg px-3 py-2 transition-colors ${
        dragOver ? "bg-sky-500/15 ring-1 ring-sky-400/60" : "hover:bg-white/[0.05]"
      }`}
    >
      <span
        title="Drag to reorder"
        className="cursor-grab text-zinc-600 opacity-0 transition group-hover:opacity-100 active:cursor-grabbing"
      >
        <GripVertical className="h-4 w-4" />
      </span>

      <span className="w-5 text-center text-xs tabular-nums text-zinc-500">
        {displayIndex + 1}
      </span>

      <img
        src={highResArtwork(track.artworkUrl)}
        alt={track.albumTitle}
        className="h-9 w-9 shrink-0 rounded-md object-contain bg-black"
      />

      <button
        type="button"
        onClick={() => onPlay(realIndex)}
        className="min-w-0 flex-1 text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#E9B995]"
      >
        <div className="flex items-center gap-2">
          <p className="truncate text-sm font-medium text-[#F2E9DF] group-hover:text-white">
            {track.title}
          </p>
          {isRecommended && (
            <span
              title={recommendReason || "Recommended by Overtune Smart Queue"}
              className="inline-flex shrink-0 items-center gap-1 rounded-full border border-[#E9B995]/25 bg-[#E9B995]/10 px-1.5 py-0.5 text-[10px] font-medium text-[#E9B995]"
            >
              <Sparkles className="h-2.5 w-2.5" />
              Recommended
            </span>
          )}
        </div>
        <p className="font-artist truncate text-xs text-[#92908D]">
          <ArtistCredits
            artists={track.artists}
            fallbackName={track.artistName}
            fallbackId={track.artistId}
          />
        </p>
      </button>

      <span className="font-mono-tech text-xs text-zinc-500">
        {formatTrackDuration(track.durationMs)}
      </span>

      <div className="flex items-center gap-0.5">
        <button
          type="button"
          disabled={isFirst}
          onClick={() => onMove(realIndex, realIndex - 1)}
          aria-label={`Move ${track.title} up`}
          className="rounded p-1 text-zinc-500 opacity-0 transition hover:bg-white/10 hover:text-zinc-200 group-hover:opacity-100 disabled:opacity-20 focus-visible:opacity-100"
        >
          <ArrowUp className="h-3.5 w-3.5" />
        </button>
        <button
          type="button"
          disabled={isLast}
          onClick={() => onMove(realIndex, realIndex + 1)}
          aria-label={`Move ${track.title} down`}
          className="rounded p-1 text-zinc-500 opacity-0 transition hover:bg-white/10 hover:text-zinc-200 group-hover:opacity-100 disabled:opacity-20 focus-visible:opacity-100"
        >
          <ArrowDown className="h-3.5 w-3.5" />
        </button>
        {onDismissRecommendation && (
          <button
            type="button"
            onClick={() => onDismissRecommendation(realIndex)}
            title="Dismiss recommendation"
            aria-label={`Dismiss recommendation ${track.title}`}
            className="rounded p-1 text-zinc-500 opacity-0 transition hover:bg-white/10 hover:text-amber-300 group-hover:opacity-100 focus-visible:opacity-100"
          >
            <ThumbsDown className="h-3.5 w-3.5" />
          </button>
        )}
        <button
          type="button"
          onClick={() => onRemove(realIndex)}
          aria-label={`Remove ${track.title} from queue`}
          className="rounded p-1 text-zinc-500 opacity-0 transition hover:bg-white/10 hover:text-rose-300 group-hover:opacity-100 focus-visible:opacity-100"
        >
          <X className="h-4 w-4" />
        </button>
      </div>
    </div>
  );
}
