import { Disc3 } from "lucide-react";
import type { Artist } from "../../services/overtuneClient";
import { highResArtwork } from "../../utils/format";

interface LibraryArtistsViewProps {
  artists: Artist[];
  isLoading: boolean;
  onOpenArtist: (id: string) => void;
  onExplore: () => void;
}

export function LibraryArtistsView({
  artists,
  isLoading,
  onOpenArtist,
  onExplore,
}: LibraryArtistsViewProps) {
  if (isLoading) {
    return (
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5">
        {Array.from({ length: 5 }).map((_, i) => (
          <div
            key={i}
            className="h-44 animate-pulse rounded-2xl bg-[#120F0E]"
          />
        ))}
      </div>
    );
  }

  if (artists.length === 0) {
    return (
      <div className="rounded-2xl border border-white/[0.06] bg-[#120F0E] p-10 text-center">
        <p className="font-editorial text-xl text-[#F5EDE7]">
          No followed artists yet
        </p>
        <p className="mt-1 text-xs text-[#A39891]">
          Follow artists from Search or any track to build your artist roster.
        </p>
        <button
          type="button"
          onClick={onExplore}
          className="mt-4 rounded-full bg-[#F0B994] px-4 py-1.5 text-xs font-semibold text-[#1A120D] transition hover:bg-[#F7C9A6]"
        >
          Discover Artists
        </button>
      </div>
    );
  }

  return (
    <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
      {artists.map((artist) => {
        const art = highResArtwork(artist.imageUrl);
        return (
          <button
            key={artist.id}
            type="button"
            onClick={() => onOpenArtist(artist.id)}
            className="group flex flex-col items-center rounded-2xl border border-white/[0.06] bg-[#120F0E] p-5 text-center transition hover:-translate-y-0.5 hover:border-[#F0B994]/35 hover:bg-[#16110F]"
          >
            <div className="h-28 w-28 overflow-hidden rounded-full bg-black ring-1 ring-white/10">
              {art ? (
                <img
                  src={art}
                  alt={artist.name}
                  loading="lazy"
                  className="h-full w-full object-contain transition-transform duration-300 group-hover:scale-[1.03]"
                />
              ) : (
                <div className="flex h-full w-full items-center justify-center text-[#6F6661]">
                  <Disc3 className="h-8 w-8" />
                </div>
              )}
            </div>
            <p className="font-artist mt-3.5 w-full truncate text-base font-medium text-[#F5EDE7] group-hover:text-[#F0B994]">
              {artist.name}
            </p>
            {artist.subscribers && (
              <p className="mt-0.5 w-full truncate text-xs text-[#A39891]">
                {artist.subscribers}
              </p>
            )}
          </button>
        );
      })}
    </div>
  );
}
