import { Disc3, ListPlus, Play } from "lucide-react";
import type {
  Album,
  Artist,
  Playlist,
  Track,
} from "../../services/overtuneClient";
import { highResArtwork, formatTrackDuration } from "../../utils/format";
import { TrackRow } from "../ui/TrackRow";
import { AlbumCard } from "../ui/AlbumCard";
import { ArtistCredits } from "../ui/ArtistCredits";
import { Status } from "../../../bindings/overtune/internal/playback/models";

interface SearchResultsViewProps {
  query: string;
  isLoading: boolean;
  isError: boolean;
  tracks: Track[];
  albums: Album[];
  artists: Artist[];
  playlists: Playlist[];
  savedAlbumIds?: Set<string>;
  continuation: string;
  currentTrackId?: string;
  playbackStatus: Status;
  onRetry: () => void;
  onLoadMore: () => void;
  onPlayTrack: (track: Track) => void;
  onAddToQueue: (track: Track) => void;
  onToggleLike: (track: Track) => void;
  onToggleSaveAlbum?: (album: Album) => void;
  onOpenArtist: (artistId: string) => void;
  onOpenAlbum: (albumId: string) => void;
  onOpenPlaylist: (playlistId: string) => void;
  onRefineQuery: (q: string) => void;
}

const REFINE_TERMS = ["Kiasmos", "Nils Frahm", "Ambient", "Late Night"];

export function SearchResultsView({
  query,
  isLoading,
  isError,
  tracks,
  albums,
  artists,
  playlists,
  savedAlbumIds,
  continuation,
  currentTrackId,
  playbackStatus,
  onRetry,
  onLoadMore,
  onPlayTrack,
  onAddToQueue,
  onToggleLike,
  onToggleSaveAlbum,
  onOpenArtist,
  onOpenAlbum,
  onOpenPlaylist,
  onRefineQuery,
}: SearchResultsViewProps) {
  if (isLoading) {
    return (
      <div aria-label="Loading search results" className="space-y-8">
        <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
          <div className="h-52 animate-pulse rounded-2xl bg-[#120F0E] lg:col-span-5" />
          <div className="space-y-2.5 lg:col-span-7">
            {Array.from({ length: 4 }).map((_, i) => (
              <div
                key={i}
                className="h-12 animate-pulse rounded-xl bg-[#120F0E]"
              />
            ))}
          </div>
        </div>
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-4 lg:grid-cols-5">
          {Array.from({ length: 5 }).map((_, i) => (
            <div
              key={i}
              className="aspect-square animate-pulse rounded-xl bg-[#120F0E]"
            />
          ))}
        </div>
      </div>
    );
  }

  if (isError) {
    return (
      <div className="rounded-2xl border border-rose-500/20 bg-[#120F0E] p-8 text-center">
        <p className="font-editorial text-xl text-[#F5EDE7]">
          Unable to reach the catalog right now
        </p>
        <p className="mt-1.5 text-xs text-[#A39891]">
          Check your connection or try the search again.
        </p>
        <button
          type="button"
          onClick={onRetry}
          className="mt-4 rounded-full bg-[#F0B994] px-5 py-2 text-xs font-semibold text-[#1A120D] transition hover:bg-[#F7C9A6]"
        >
          Retry Search
        </button>
      </div>
    );
  }

  const hasAny =
    tracks.length > 0 ||
    albums.length > 0 ||
    artists.length > 0 ||
    playlists.length > 0;

  if (!hasAny) {
    return (
      <div className="rounded-2xl border border-white/[0.06] bg-[#120F0E] p-10 text-center">
        <p className="font-editorial text-2xl text-[#F5EDE7]">
          No matches this time.
        </p>
        <p className="mt-1.5 text-sm text-[#A39891]">
          Nothing matched "{query}". Try a different artist, song, or mood.
        </p>
        <div className="mt-5 flex flex-wrap items-center justify-center gap-2">
          {REFINE_TERMS.map((term) => (
            <button
              key={term}
              type="button"
              onClick={() => onRefineQuery(term)}
              className="rounded-full border border-white/[0.08] bg-[#16110F] px-3.5 py-1.5 text-xs font-medium text-[#A39891] transition hover:border-[#F0B994]/40 hover:text-[#F5EDE7]"
            >
              {term}
            </button>
          ))}
        </div>
      </div>
    );
  }

  // Pick a genuine Top Result without forcing one when metadata is sparse.
  const qLower = query.trim().toLowerCase();
  const matchedArtist = artists.find(
    (a) => a.name.toLowerCase() === qLower || a.name.toLowerCase().includes(qLower)
  );
  const topArtist = matchedArtist ?? (artists.length > 0 && tracks.length === 0 ? artists[0] : undefined);
  const topTrack = !topArtist ? tracks[0] : undefined;

  return (
    <div className="space-y-10">
      {/* Top Result + Songs */}
      {(topArtist || topTrack || tracks.length > 0) && (
        <div className="grid grid-cols-1 gap-8 lg:grid-cols-12">
          {(topArtist || topTrack) && (
            <section aria-label="Top result" className="lg:col-span-5">
              <h2 className="type-section-heading mb-3.5 text-[#F5EDE7]">
                Top result
              </h2>

              {topArtist ? (
                <div
                  role="button"
                  tabIndex={0}
                  onClick={() => onOpenArtist(topArtist.id)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" || e.key === " ") {
                      e.preventDefault();
                      onOpenArtist(topArtist.id);
                    }
                  }}
                  className="group flex cursor-pointer flex-col justify-between rounded-2xl border border-white/[0.07] bg-[#120F0E] p-5 transition hover:border-[#F0B994]/35 hover:bg-[#16110F]"
                >
                  <div className="flex items-center gap-4">
                    <div className="h-24 w-24 shrink-0 overflow-hidden rounded-full bg-black ring-1 ring-white/10">
                      {topArtist.imageUrl ? (
                        <img
                          src={highResArtwork(topArtist.imageUrl)}
                          alt={topArtist.name}
                          className="h-full w-full object-contain transition-transform duration-500 group-hover:scale-[1.03]"
                        />
                      ) : (
                        <div className="flex h-full w-full items-center justify-center text-[#6F6661]">
                          <Disc3 className="h-8 w-8" />
                        </div>
                      )}
                    </div>
                    <div className="min-w-0">
                      <p className="type-eyebrow text-[#F0B994]">Artist</p>
                      <p className="font-editorial font-artist mt-1 truncate text-3xl text-[#F5EDE7]">
                        {topArtist.name}
                      </p>
                      {topArtist.subscribers && (
                        <p className="mt-1 text-xs text-[#A39891]">
                          {topArtist.subscribers}
                        </p>
                      )}
                    </div>
                  </div>
                </div>
              ) : topTrack ? (
                <div className="group rounded-2xl border border-white/[0.07] bg-[#120F0E] p-5 transition hover:border-[#F0B994]/35 hover:bg-[#16110F]">
                  <div className="flex items-center gap-4">
                    <div className="h-24 w-24 shrink-0 overflow-hidden rounded-xl bg-black ring-1 ring-white/10">
                      {topTrack.artworkUrl ? (
                        <img
                          src={highResArtwork(topTrack.artworkUrl)}
                          alt={topTrack.albumTitle || topTrack.title}
                          className="h-full w-full object-contain transition-transform duration-500 group-hover:scale-[1.03]"
                        />
                      ) : (
                        <div className="flex h-full w-full items-center justify-center text-[#6F6661]">
                          <Disc3 className="h-8 w-8" />
                        </div>
                      )}
                    </div>
                    <div className="min-w-0 flex-1">
                      <p className="type-eyebrow text-[#F0B994]">Song</p>
                      <p className="font-editorial mt-1 truncate text-2xl font-medium text-[#F5EDE7]">
                        {topTrack.title}
                      </p>
                      <div className="font-artist mt-0.5 flex items-center gap-2 text-sm text-[#A39891]">
                        <ArtistCredits
                          artists={topTrack.artists}
                          fallbackName={topTrack.artistName}
                          fallbackId={topTrack.artistId}
                        />
                        {topTrack.durationMs > 0 && (
                          <span className="font-mono-tech text-xs text-[#6F6661]">
                            {formatTrackDuration(topTrack.durationMs)}
                          </span>
                        )}
                      </div>
                    </div>
                  </div>

                  <div className="mt-4 flex items-center gap-2.5">
                    <button
                      type="button"
                      onClick={() => onPlayTrack(topTrack)}
                      className="inline-flex items-center gap-2 rounded-full bg-[#F0B994] px-4 py-1.5 text-xs font-semibold text-[#1A120D] transition hover:bg-[#F7C9A6]"
                    >
                      <Play className="h-3.5 w-3.5 fill-current" />
                      Play
                    </button>
                    <button
                      type="button"
                      onClick={() => onAddToQueue(topTrack)}
                      className="inline-flex items-center gap-1.5 rounded-full border border-white/10 bg-white/[0.03] px-3.5 py-1.5 text-xs font-medium text-[#A39891] transition hover:text-[#F5EDE7]"
                    >
                      <ListPlus className="h-3.5 w-3.5" />
                      Add to Queue
                    </button>
                  </div>
                </div>
              ) : null}
            </section>
          )}

          {tracks.length > 0 && (
            <section
              aria-label="Songs"
              className={topArtist || topTrack ? "lg:col-span-7" : "lg:col-span-12"}
            >
              <h2 className="type-section-heading mb-3.5 text-[#F5EDE7]">
                Songs
              </h2>
              <div className="space-y-1">
                {tracks.map((track) => (
                  <TrackRow
                    key={track.id}
                    track={track}
                    isCurrent={currentTrackId === track.id}
                    isPlaying={playbackStatus === Status.StatusPlaying}
                    onPlay={onPlayTrack}
                    onToggleLike={() => onToggleLike(track)}
                    onAddToQueue={() => onAddToQueue(track)}
                  />
                ))}
              </div>
              {continuation && (
                <div className="mt-4">
                  <button
                    type="button"
                    onClick={onLoadMore}
                    className="rounded-full border border-white/10 bg-[#120F0E] px-4 py-2 text-xs font-medium text-[#A39891] transition hover:border-[#F0B994]/35 hover:text-[#F5EDE7]"
                  >
                    Load More Results
                  </button>
                </div>
              )}
            </section>
          )}
        </div>
      )}

      {/* Artists */}
      {artists.length > 0 && (
        <section aria-label="Artists">
          <h2 className="type-section-heading mb-4 text-[#F5EDE7]">Artists</h2>
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-4 lg:grid-cols-5">
            {artists.map((artist) => (
              <button
                key={artist.id}
                type="button"
                onClick={() => onOpenArtist(artist.id)}
                className="group flex flex-col items-center rounded-2xl border border-white/[0.06] bg-[#120F0E] p-4 text-center transition hover:-translate-y-0.5 hover:border-[#F0B994]/35 hover:bg-[#16110F]"
              >
                <div className="mb-3 h-20 w-20 overflow-hidden rounded-full bg-black ring-1 ring-white/10">
                  {artist.imageUrl ? (
                    <img
                      src={highResArtwork(artist.imageUrl)}
                      alt={artist.name}
                      loading="lazy"
                      className="h-full w-full object-contain transition-transform duration-300 group-hover:scale-[1.03]"
                    />
                  ) : (
                    <div className="flex h-full w-full items-center justify-center text-[#6F6661]">
                      <Disc3 className="h-7 w-7" />
                    </div>
                  )}
                </div>
                <p className="font-artist w-full truncate text-sm font-medium text-[#F5EDE7] group-hover:text-[#F0B994]">
                  {artist.name}
                </p>
                {artist.subscribers && (
                  <p className="mt-0.5 w-full truncate text-xs text-[#A39891]">
                    {artist.subscribers}
                  </p>
                )}
              </button>
            ))}
          </div>
        </section>
      )}

      {/* Albums */}
      {albums.length > 0 && (
        <section aria-label="Albums">
          <h2 className="type-section-heading mb-4 text-[#F5EDE7]">Albums</h2>
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
            {albums.map((album) => {
              const metaSuffix = [
                album.releaseYear ? String(album.releaseYear) : "",
                album.trackCount > 0 ? `${album.trackCount} tracks` : "Album",
              ]
                .filter(Boolean)
                .join(" · ");
              return (
                <AlbumCard
                  key={album.id}
                  title={album.title}
                  subtitle={
                    album.artistName
                      ? `${album.artistName}${metaSuffix ? ` · ${metaSuffix}` : ""}`
                      : metaSuffix
                  }
                  subtitleNode={
                    <>
                      <ArtistCredits
                        artists={album.artists}
                        fallbackName={album.artistName}
                        fallbackId={album.artistId}
                        artistClassName="font-artist"
                      />
                      {metaSuffix ? ` · ${metaSuffix}` : ""}
                    </>
                  }
                  artworkUrl={album.artworkUrl}
                  isSaved={savedAlbumIds?.has(album.id) ?? false}
                  onToggleSave={
                    onToggleSaveAlbum
                      ? () => onToggleSaveAlbum(album)
                      : undefined
                  }
                  onOpen={() => onOpenAlbum(album.id)}
                />
              );
            })}
          </div>
        </section>
      )}

      {/* Playlists */}
      {playlists.length > 0 && (
        <section aria-label="Playlists">
          <h2 className="type-section-heading mb-4 text-[#F5EDE7]">
            Playlists
          </h2>
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
            {playlists.map((playlist) => (
              <AlbumCard
                key={playlist.id}
                title={playlist.title}
                subtitle={
                  playlist.trackCount > 0
                    ? `${playlist.trackCount} tracks`
                    : playlist.description || "Playlist"
                }
                artworkUrl={playlist.artworkUrl}
                onOpen={() => onOpenPlaylist(playlist.id)}
              />
            ))}
          </div>
        </section>
      )}
    </div>
  );
}
