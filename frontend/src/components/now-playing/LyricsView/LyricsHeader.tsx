import type { Track } from "../../../services/overtuneClient";
import { AlbumArtwork } from "../PlayerView/AlbumArtwork";
import { ArtistCredits } from "../../ui/ArtistCredits";

interface LyricsHeaderProps {
  track: Track;
  isPlaying: boolean;
  isSynced: boolean;
  hasLyrics: boolean;
  syncMode?: "word" | "line";
}

export function LyricsHeader({
  track,
  isPlaying,
  isSynced,
  hasLyrics,
  syncMode = "line",
}: LyricsHeaderProps) {
  return (
    <div className="flex items-center justify-between gap-4 border-b border-white/[0.08] pb-3">
      <div className="flex min-w-0 items-center gap-3.5">
        <AlbumArtwork
          artworkUrl={track.artworkUrl}
          title={track.title}
          albumTitle={track.albumTitle}
          isPlaying={isPlaying}
          size="sm"
        />
        <div className="min-w-0">
          <h2 className="font-display truncate text-lg font-normal text-[#F2E9DF]">
            {track.title}
          </h2>
          <p className="font-artist truncate text-xs text-[#92908D]">
            <ArtistCredits
              artists={track.artists}
              fallbackName={track.artistName}
              fallbackId={track.artistId}
            />
            {track.albumTitle ? ` · ${track.albumTitle}` : ""}
          </p>
        </div>
      </div>

      {hasLyrics && (
        <span
          data-sync-mode={isSynced ? syncMode : "none"}
          className={`shrink-0 rounded-full border px-2.5 py-1 text-[11px] font-medium ${
            isSynced
              ? "border-[#E9B995]/30 bg-[#E9B995]/10 text-[#E9B995]"
              : "border-white/10 bg-[#171717] text-[#92908D]"
          }`}
        >
          {isSynced ? "Synchronized" : "Plain Lyrics"}
        </span>
      )}
    </div>
  );
}
