import type { Track } from "../../../services/overtuneClient";
import { AlbumArtwork } from "../PlayerView/AlbumArtwork";

interface LyricsHeaderProps {
  track: Track;
  isPlaying: boolean;
  isSynced: boolean;
  hasLyrics: boolean;
}

export function LyricsHeader({
  track,
  isPlaying,
  isSynced,
  hasLyrics,
}: LyricsHeaderProps) {
  return (
    <div className="flex items-center justify-between gap-4 border-b border-white/[0.08] pb-4">
      <div className="flex min-w-0 items-center gap-3.5">
        <AlbumArtwork
          artworkUrl={track.artworkUrl}
          title={track.title}
          albumTitle={track.albumTitle}
          isPlaying={isPlaying}
          size="sm"
        />
        <div className="min-w-0">
          <h2 className="truncate text-base font-semibold text-white">
            {track.title}
          </h2>
          <p className="truncate text-xs text-zinc-400">
            {track.artistName}
            {track.albumTitle ? ` · ${track.albumTitle}` : ""}
          </p>
        </div>
      </div>

      {hasLyrics && (
        <span
          className={`shrink-0 rounded-full border px-2.5 py-1 text-[11px] font-medium ${
            isSynced
              ? "border-sky-500/30 bg-sky-500/10 text-sky-300"
              : "border-white/10 bg-white/[0.04] text-zinc-400"
          }`}
        >
          {isSynced ? "Synchronized" : "Plain Lyrics"}
        </span>
      )}
    </div>
  );
}
