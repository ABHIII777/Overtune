import { Check, Disc3, ListPlus, Play, Shuffle } from "lucide-react";
import type { Album } from "../../services/overtuneClient";
import { highResArtwork } from "../../utils/format";
import { ArtistCredits } from "../ui/ArtistCredits";

interface LibraryAlbumsViewProps {
  albums: Album[];
  isLoading: boolean;
  onOpenAlbum: (id: string) => void;
  onPlayAlbum: (id: string, shuffle?: boolean) => Promise<void>;
  onQueueAlbum: (id: string) => Promise<void>;
  onToggleSaveAlbum?: (album: Album) => Promise<void>;
  onExplore: () => void;
}

export function LibraryAlbumsView({
  albums,
  isLoading,
  onOpenAlbum,
  onPlayAlbum,
  onQueueAlbum,
  onToggleSaveAlbum,
  onExplore,
}: LibraryAlbumsViewProps) {
  if (isLoading) {
    return (
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
        {Array.from({ length: 4 }).map((_, i) => (
          <div
            key={i}
            className="aspect-square animate-pulse rounded-xl bg-[#120F0E]"
          />
        ))}
      </div>
    );
  }

  if (albums.length === 0) {
    return (
      <div className="rounded-2xl border border-white/[0.06] bg-[#120F0E] p-10 text-center">
        <p className="font-editorial text-xl text-[#F5EDE7]">
          No saved albums yet
        </p>
        <p className="mt-1 text-xs text-[#A39891]">
          Open any album and save it to keep it in your collection.
        </p>
        <button
          type="button"
          onClick={onExplore}
          className="mt-4 rounded-full bg-[#F0B994] px-4 py-1.5 text-xs font-semibold text-[#1A120D] transition hover:bg-[#F7C9A6]"
        >
          Discover Albums
        </button>
      </div>
    );
  }

  return (
    <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
      {albums.map((album) => {
        const art = highResArtwork(album.artworkUrl);
        return (
          <div
            key={album.id}
            className="group flex flex-col rounded-2xl border border-white/[0.06] bg-[#120F0E] p-3.5 transition duration-300 hover:-translate-y-0.5 hover:border-[#F0B994]/35 hover:bg-[#16110F]"
          >
            <div className="relative aspect-square w-full overflow-hidden rounded-lg bg-black">
              <button
                type="button"
                onClick={() => onOpenAlbum(album.id)}
                className="block h-full w-full"
              >
                {art ? (
                  <img
                    src={art}
                    alt={album.title}
                    loading="lazy"
                    className="h-full w-full object-contain transition-transform duration-300 group-hover:scale-[1.03]"
                  />
                ) : (
                  <div className="flex h-full w-full items-center justify-center text-[#6F6661]">
                    <Disc3 className="h-10 w-10" />
                  </div>
                )}
              </button>

              <div className="absolute right-2 bottom-2 flex items-center gap-1.5 opacity-0 transition group-hover:opacity-100">
                <button
                  type="button"
                  onClick={() => void onQueueAlbum(album.id)}
                  aria-label={`Queue ${album.title}`}
                  title="Add album to queue"
                  className="flex h-8 w-8 items-center justify-center rounded-full border border-white/15 bg-black/80 text-[#F5EDE7] backdrop-blur transition hover:scale-105"
                >
                  <ListPlus className="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  onClick={() => void onPlayAlbum(album.id, true)}
                  aria-label={`Shuffle ${album.title}`}
                  title="Shuffle album"
                  className="flex h-8 w-8 items-center justify-center rounded-full border border-white/15 bg-black/80 text-[#F5EDE7] backdrop-blur transition hover:scale-105"
                >
                  <Shuffle className="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  onClick={() => void onPlayAlbum(album.id, false)}
                  aria-label={`Play ${album.title}`}
                  title="Play album"
                  className="flex h-8 w-8 items-center justify-center rounded-full bg-[#F0B994] text-[#1A120D] shadow-lg transition hover:scale-105 hover:bg-[#F7C9A6]"
                >
                  <Play className="ml-0.5 h-3.5 w-3.5 fill-current" />
                </button>
              </div>
            </div>

            <button
              type="button"
              onClick={() => onOpenAlbum(album.id)}
              className="mt-3 text-left"
            >
              <p className="truncate text-sm font-semibold text-[#F5EDE7] group-hover:text-[#F0B994]">
                {album.title}
              </p>
            </button>
            <div className="mt-0.5 flex items-center gap-1.5 text-xs text-[#A39891]">
              <ArtistCredits
                artists={album.artists}
                fallbackName={album.artistName}
                fallbackId={album.artistId}
                artistClassName="font-artist"
              />
              {album.releaseYear > 0 && (
                <span className="font-mono-tech shrink-0 text-[11px] text-[#6F6661]">
                  · {album.releaseYear}
                </span>
              )}
            </div>
            {onToggleSaveAlbum && (
              <button
                type="button"
                onClick={(e) => {
                  e.stopPropagation();
                  void onToggleSaveAlbum(album);
                }}
                aria-label={`Remove ${album.title} from Library`}
                className="mt-2.5 inline-flex w-fit items-center gap-1 rounded-full border border-[#F0B994]/40 bg-[#F0B994]/12 px-2.5 py-0.5 text-[11px] font-medium text-[#F0B994] transition hover:bg-[#F0B994]/20"
              >
                <Check className="h-3 w-3" />
                Saved
              </button>
            )}
          </div>
        );
      })}
    </div>
  );
}
