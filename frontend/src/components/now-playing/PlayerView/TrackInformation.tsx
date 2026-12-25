import type { Track } from "../../../services/overtuneClient";
import { useUIStore } from "../../../stores/uiStore";
import { ArtistCredits } from "../../ui/ArtistCredits";

interface TrackInformationProps {
  track: Track;
}

export function TrackInformation({ track }: TrackInformationProps) {
  const navigate = useUIStore((s) => s.navigate);

  return (
    <div className="min-w-0 space-y-2.5 text-center lg:text-left">
      <p className="text-[10.5px] font-semibold uppercase tracking-[0.26em] text-[#F0B994]">
        Now Playing
      </p>
      <div className="flex items-start justify-center lg:justify-start">
        <h1 className="font-display line-clamp-3 text-3xl leading-[1.08] font-medium tracking-tight text-[#F5EDE7] sm:text-4xl lg:text-[42px]">
          {track.title}
        </h1>
      </div>

      <div className="flex min-w-0 items-center justify-center gap-x-2 overflow-hidden text-sm text-[#A39891] lg:justify-start">
        <span className="min-w-0 truncate">
          <ArtistCredits
            artists={track.artists}
            fallbackName={track.artistName}
            fallbackId={track.artistId}
            stopPropagation={false}
            artistClassName="font-artist text-lg font-normal text-[#F5EDE7]/90"
          />
        </span>

        {track.albumTitle && (
          <>
            <span aria-hidden="true" className="shrink-0 text-[#6F6661]">
              ·
            </span>
            {track.albumId ? (
              <button
                type="button"
                onClick={() => navigate("album", track.albumId)}
                className="min-w-0 truncate text-[#A39891] transition hover:text-[#F5EDE7] hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#F0B994]"
              >
                {track.albumTitle}
              </button>
            ) : (
              <span className="min-w-0 truncate text-[#A39891]">{track.albumTitle}</span>
            )}
          </>
        )}
      </div>
    </div>
  );
}
