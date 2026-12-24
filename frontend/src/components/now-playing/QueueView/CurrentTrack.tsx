import { Pause, Play } from "lucide-react";
import type { Track } from "../../../services/overtuneClient";
import { useUIStore } from "../../../stores/uiStore";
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
  const navigate = useUIStore((s) => s.navigate);

  return (
    <div className="flex items-center gap-5 rounded-2xl border border-[#F0B994]/25 bg-white/[0.04] px-5 py-4 backdrop-blur-md">
      <button
        type="button"
        onClick={onTogglePlayPause}
        aria-label={isPlaying ? "Pause current track" : "Play current track"}
        className="group relative h-16 w-16 shrink-0 overflow-hidden rounded-xl bg-black/90 shadow-lg ring-1 ring-white/10"
      >
        <img
          src={highResArtwork(track.artworkUrl)}
          alt={track.albumTitle || track.title}
          className="h-full w-full object-contain"
        />
        <span className="absolute inset-0 flex items-center justify-center bg-black/50 opacity-0 transition group-hover:opacity-100">
          {isPlaying ? (
            <Pause className="h-5 w-5 fill-[#F5EDE7] text-[#F5EDE7]" />
          ) : (
            <Play className="ml-0.5 h-5 w-5 fill-[#F5EDE7] text-[#F5EDE7]" />
          )}
        </span>
      </button>

      <div className="min-w-0 flex-1 space-y-1">
        <p className="truncate text-lg font-semibold text-[#F5EDE7]">
          {track.title}
        </p>
        <div className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-sm text-[#A39891]">
          <ArtistCredits
            artists={track.artists}
            fallbackName={track.artistName}
            fallbackId={track.artistId}
            artistClassName="font-artist text-base text-[#F5EDE7]/85"
          />
          {track.albumTitle && (
            <>
              <span aria-hidden="true" className="text-[#6F6661]">
                ·
              </span>
              {track.albumId ? (
                <button
                  type="button"
                  onClick={() => navigate("album", track.albumId)}
                  className="max-w-full truncate text-[#A39891] transition hover:text-[#F5EDE7] hover:underline"
                >
                  {track.albumTitle}
                </button>
              ) : (
                <span className="max-w-full truncate text-[#A39891]">
                  {track.albumTitle}
                </span>
              )}
            </>
          )}
        </div>
      </div>

      <div className="flex shrink-0 items-center gap-4">
        <span className="inline-flex items-center gap-1.5 rounded-full border border-[#F0B994]/30 bg-[#F0B994]/15 px-3 py-1 text-xs font-medium text-[#F0B994]">
          {isPlaying && (
            <span
              aria-hidden="true"
              className="h-1.5 w-1.5 rounded-full bg-[#F0B994]"
            />
          )}
          {isBuffering ? "Buffering" : isPlaying ? "Playing" : "Paused"}
        </span>
        <span className="font-mono-tech text-xs text-[#A39891]">
          {formatTrackDuration(track.durationMs)}
        </span>
      </div>
    </div>
  );
}
