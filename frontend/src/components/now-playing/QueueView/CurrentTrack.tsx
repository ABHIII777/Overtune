import { Pause, Play } from "lucide-react";
import type { Track } from "../../../services/overtuneClient";
import { formatTrackDuration, highResArtwork } from "../../../utils/format";
import { ArtistCredits } from "../../ui/ArtistCredits";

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
    <div className="flex items-center gap-3.5 rounded-xl border border-[#E9B995]/20 bg-[#171717] px-3.5 py-2.5">
      <button
        type="button"
        onClick={onTogglePlayPause}
        aria-label={isPlaying ? "Pause current track" : "Play current track"}
        className="group relative h-11 w-11 shrink-0 overflow-hidden rounded-lg bg-black ring-1 ring-white/10"
      >
        <img
          src={highResArtwork(track.artworkUrl)}
          alt={track.albumTitle}
          className="h-full w-full object-contain"
        />
        <span className="absolute inset-0 flex items-center justify-center bg-black/50 opacity-0 transition group-hover:opacity-100">
          {isPlaying ? (
            <Pause className="h-4 w-4 fill-[#F2E9DF] text-[#F2E9DF]" />
          ) : (
            <Play className="ml-0.5 h-4 w-4 fill-[#F2E9DF] text-[#F2E9DF]" />
          )}
        </span>
      </button>

      <div className="min-w-0 flex-1">
        <p className="truncate text-sm font-semibold text-[#F2E9DF]">{track.title}</p>
        <p className="font-artist truncate text-xs text-[#92908D]">
          <ArtistCredits
            artists={track.artists}
            fallbackName={track.artistName}
            fallbackId={track.artistId}
          />
          {track.albumTitle ? ` · ${track.albumTitle}` : ""}
        </p>
      </div>

      <div className="flex items-center gap-3">
        <span className="rounded-full bg-[#E9B995]/15 px-2.5 py-0.5 text-[11px] font-medium text-[#E9B995]">
          {isBuffering ? "Buffering" : isPlaying ? "Playing" : "Paused"}
        </span>
        <span className="font-mono-tech text-xs text-[#92908D]">
          {formatTrackDuration(track.durationMs)}
        </span>
      </div>
    </div>
  );
}
