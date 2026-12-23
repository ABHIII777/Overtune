import type { Track } from "../../../services/overtuneClient";
import { useUIStore } from "../../../stores/uiStore";

interface TrackInformationProps {
  track: Track;
}

export function TrackInformation({ track }: TrackInformationProps) {
  const navigate = useUIStore((s) => s.navigate);

  return (
    <div className="min-w-0 space-y-1.5 text-center lg:text-left">
      <div className="flex items-center justify-center gap-2 lg:justify-start">
        <h1 className="truncate text-2xl font-semibold tracking-tight text-white sm:text-3xl">
          {track.title}
        </h1>
      </div>

      <div className="flex flex-wrap items-center justify-center gap-x-2 gap-y-1 text-sm text-zinc-400 lg:justify-start">
        {track.artistId ? (
          <button
            type="button"
            onClick={() => navigate("artist", track.artistId)}
            className="truncate font-medium text-zinc-200 transition hover:text-white hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-400"
          >
            {track.artistName}
          </button>
        ) : (
          <span className="truncate font-medium text-zinc-200">{track.artistName}</span>
        )}

        {track.albumTitle && (
          <>
            <span aria-hidden="true" className="text-zinc-600">
              ·
            </span>
            {track.albumId ? (
              <button
                type="button"
                onClick={() => navigate("album", track.albumId)}
                className="truncate text-zinc-400 transition hover:text-zinc-200 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-400"
              >
                {track.albumTitle}
              </button>
            ) : (
              <span className="truncate text-zinc-400">{track.albumTitle}</span>
            )}
          </>
        )}
      </div>
    </div>
  );
}
