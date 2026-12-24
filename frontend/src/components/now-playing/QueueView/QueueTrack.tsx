import { useState } from "react";
import { ArrowDown, ArrowUp, GripVertical, Play, Sparkles, ThumbsDown, X } from "lucide-react";
import type { Track } from "../../../services/overtuneClient";
import { formatTrackDuration, highResArtwork } from "../../../utils/format";
import { ArtistCredits } from "../../ui/ArtistCredits";

interface QueueTrackProps {
  track: Track;
  displayIndex: number;
  realIndex: number;
  isFirst: boolean;
  isLast: boolean;
  isNext?: boolean;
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
  isNext = false,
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
      className={`group flex items-center gap-4 rounded-xl px-4 py-3 transition-colors ${
        dragOver
          ? "bg-[#F0B994]/15 ring-1 ring-[#F0B994]/60"
          : "hover:bg-white/[0.04]"
      }`}
    >
      <span
        title="Drag to reorder"
        className="cursor-grab text-[#6F6661] opacity-0 transition group-hover:opacity-100 active:cursor-grabbing"
      >
        <GripVertical className="h-4 w-4" />
      </span>

      <span
        className={`font-mono-tech w-6 shrink-0 text-center text-xs ${
          isNext ? "font-semibold text-[#F0B994]" : "text-[#6F6661]"
        }`}
      >
        {String(displayIndex + 1).padStart(2, "0")}
      </span>

      <button
        type="button"
        onClick={() => onPlay(realIndex)}
        aria-label={`Play ${track.title}`}
        className="group/art relative h-14 w-14 shrink-0 overflow-hidden rounded-lg bg-black/90 ring-1 ring-white/10"
      >
        <img
          src={highResArtwork(track.artworkUrl)}
          alt={track.albumTitle || track.title}
          className="h-full w-full object-contain"
        />
        <span className="absolute inset-0 flex items-center justify-center bg-black/55 opacity-0 transition group-hover/art:opacity-100 group-hover:opacity-100">
          <Play className="ml-0.5 h-4 w-4 fill-[#F5EDE7] text-[#F5EDE7]" />
        </span>
      </button>

      <div className="min-w-0 flex-1 space-y-0.5">
        <div className="flex items-center gap-2.5">
          <button
            type="button"
            onClick={() => onPlay(realIndex)}
            className="min-w-0 truncate text-left text-[15.5px] font-medium text-[#F5EDE7] transition hover:text-[#F0B994] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#F0B994]"
          >
            {track.title}
          </button>
          {isNext && (
            <span className="shrink-0 rounded-full border border-[#F0B994]/35 bg-[#F0B994]/12 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wider text-[#F0B994]">
              Next
            </span>
          )}
          {isRecommended && (
            <span
              title={recommendReason || "Recommended by Overtune Smart Queue"}
              className="inline-flex shrink-0 items-center gap-1 rounded-full border border-[#F0B994]/25 bg-[#F0B994]/10 px-2 py-0.5 text-[10px] font-medium text-[#F0B994]"
            >
              <Sparkles className="h-2.5 w-2.5" />
              Recommended
            </span>
          )}
        </div>
        <div className="truncate text-sm text-[#A39891]">
          <ArtistCredits
            artists={track.artists}
            fallbackName={track.artistName}
            fallbackId={track.artistId}
            artistClassName="font-artist text-[#F5EDE7]/80"
          />
          {track.albumTitle ? (
            <span className="text-[#6F6661]"> · {track.albumTitle}</span>
          ) : null}
        </div>
      </div>

      <span className="font-mono-tech shrink-0 text-xs text-[#A39891]">
        {formatTrackDuration(track.durationMs)}
      </span>

      <div className="flex shrink-0 items-center gap-0.5">
        <button
          type="button"
          disabled={isFirst}
          onClick={() => onMove(realIndex, realIndex - 1)}
          aria-label={`Move ${track.title} up`}
          className="rounded-md p-1.5 text-[#A39891] opacity-0 transition hover:bg-white/10 hover:text-[#F5EDE7] group-hover:opacity-100 disabled:opacity-20 focus-visible:opacity-100"
        >
          <ArrowUp className="h-3.5 w-3.5" />
        </button>
        <button
          type="button"
          disabled={isLast}
          onClick={() => onMove(realIndex, realIndex + 1)}
          aria-label={`Move ${track.title} down`}
          className="rounded-md p-1.5 text-[#A39891] opacity-0 transition hover:bg-white/10 hover:text-[#F5EDE7] group-hover:opacity-100 disabled:opacity-20 focus-visible:opacity-100"
        >
          <ArrowDown className="h-3.5 w-3.5" />
        </button>
        {onDismissRecommendation && (
          <button
            type="button"
            onClick={() => onDismissRecommendation(realIndex)}
            title="Dismiss recommendation"
            aria-label={`Dismiss recommendation ${track.title}`}
            className="rounded-md p-1.5 text-[#A39891] opacity-0 transition hover:bg-white/10 hover:text-[#F0B994] group-hover:opacity-100 focus-visible:opacity-100"
          >
            <ThumbsDown className="h-3.5 w-3.5" />
          </button>
        )}
        <button
          type="button"
          onClick={() => onRemove(realIndex)}
          aria-label={`Remove ${track.title} from queue`}
          className="rounded-md p-1.5 text-[#A39891] opacity-0 transition hover:bg-white/10 hover:text-rose-300 group-hover:opacity-100 focus-visible:opacity-100"
        >
          <X className="h-4 w-4" />
        </button>
      </div>
    </div>
  );
}
