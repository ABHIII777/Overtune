import type { Track } from "../../../services/overtuneClient";
import { useUIStore } from "../../../stores/uiStore";

interface TrackInformationProps {
  track: Track;
}

export function TrackInformation({ track }: TrackInformationProps) {
  const navigate = useUIStore((s) => s.navigate);

  return (
    <div className="min-w-0 space-y-2 text-center lg:text-left">
      <p className="text-[10px] font-semibold uppercase tracking-[0.24em] text-[#E9B995]">
        Now Playing
      </p>
      <div className="flex items-center justify-center gap-2 lg:justify-start">
        <h1 className="font-display truncate text-3xl font-normal tracking-tight text-[#F2E9DF] sm:text-4xl">
          {track.title}
        </h1>
      </div>

      <div className="flex flex-wrap items-center justify-center gap-x-2 gap-y-1 text-sm text-[#92908D] lg:justify-start">
        {track.artistId ? (
          <button
            type="button"
            onClick={() => navigate("artist", track.artistId)}
            className="font-artist truncate text-base font-normal text-[#F2E9DF]/85 transition hover:text-[#E9B995] hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#E9B995]"
          >
            {track.artistName}
          </button>
        ) : (
          <span className="font-artist truncate text-base font-normal text-[#F2E9DF]/85">
            {track.artistName}
          </span>
        )}

        {track.albumTitle && (
          <>
            <span aria-hidden="true" className="text-[#686664]">
              ·
            </span>
            {track.albumId ? (
              <button
                type="button"
                onClick={() => navigate("album", track.albumId)}
                className="truncate text-[#92908D] transition hover:text-[#F2E9DF] hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#E9B995]"
              >
                {track.albumTitle}
              </button>
            ) : (
              <span className="truncate text-[#92908D]">{track.albumTitle}</span>
            )}
          </>
        )}
      </div>
    </div>
  );
}
