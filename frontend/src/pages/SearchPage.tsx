import { useState, useEffect } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Search as SearchIcon, X } from "lucide-react";
import { overtuneClient, type Track } from "../services/overtuneClient";
import { highResArtwork } from "../utils/format";
import { useUIStore } from "../stores/uiStore";
import { usePlayback } from "../hooks/usePlayback";
import { TrackRow } from "../components/ui/TrackRow";
import { AlbumCard } from "../components/ui/AlbumCard";
import { Status } from "../../bindings/overtune/internal/playback/models";

export function SearchPage() {
  const searchQuery = useUIStore((s) => s.searchQuery);
  const setSearchQuery = useUIStore((s) => s.setSearchQuery);
  const navigate = useUIStore((s) => s.navigate);
  const { state, playTrackData, addTrackDataToQueue } = usePlayback();
  const queryClient = useQueryClient();
  const [extraTracks, setExtraTracks] = useState<Track[]>([]);
  const [continuation, setContinuation] = useState("");
  const [debouncedQuery, setDebouncedQuery] = useState(searchQuery);

  useEffect(() => {
    const trimmed = searchQuery.trim();
    if (!trimmed) {
      setDebouncedQuery("");
      return;
    }
    const timer = window.setTimeout(() => {
      setDebouncedQuery(trimmed);
    }, 300);
    return () => window.clearTimeout(timer);
  }, [searchQuery]);

  const {
    data: results,
    isLoading,
    isError,
    error,
    refetch,
  } = useQuery({
    queryKey: ["catalog", "search", debouncedQuery],
    queryFn: () => overtuneClient.search(debouncedQuery),
    enabled: debouncedQuery.length >= 2,
    retry: 1,
  });

  const { data: liveSuggestions } = useQuery({
    queryKey: ["catalog", "suggestions", debouncedQuery],
    queryFn: () => overtuneClient.searchSuggestions(debouncedQuery),
    enabled: debouncedQuery.length >= 2,
    retry: false,
  });

  useEffect(() => {
    setExtraTracks([]);
    setContinuation(results?.continuation ?? "");
  }, [results, debouncedQuery]);

  const handleLoadMore = async () => {
    if (!continuation) return;
    const more = await overtuneClient.searchMore(searchQuery, continuation);
    setExtraTracks((prev) => [...prev, ...(more.tracks ?? [])]);
    setContinuation(more.continuation ?? "");
  };

  const handleToggleLike = async (track: Track) => {
    await overtuneClient.toggleLikeTrack(track);
    await queryClient.invalidateQueries({ queryKey: ["catalog"] });
    await queryClient.invalidateQueries({ queryKey: ["library"] });
  };

  const tracks = [...(results?.tracks ?? []), ...extraTracks];
  const albums = results?.albums ?? [];
  const artists = results?.artists ?? [];
  const suggestions = ["Kiasmos", "Nils Frahm", "Bicep", "Khruangbin"];

  return (
    <div className="space-y-8 p-6 pb-10">
      <div className="space-y-3">
        <div className="relative max-w-xl">
          <SearchIcon className="pointer-events-none absolute top-1/2 left-3.5 h-4 w-4 -translate-y-1/2 text-zinc-500" />
          <input
            type="search"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                const q = searchQuery.trim();
                if (q.length >= 2) {
                  setDebouncedQuery(q);
                }
              }
            }}
            placeholder="Search tracks, albums, artists..."
            aria-label="Search catalog"
            className="w-full rounded-xl border border-white/10 bg-white/[0.04] py-2.5 pr-10 pl-10 text-sm text-white placeholder-zinc-500 outline-none transition focus:border-sky-500/50 focus:bg-white/[0.06]"
          />
          {searchQuery && (
            <button
              type="button"
              onClick={() => setSearchQuery("")}
              aria-label="Clear search"
              className="absolute top-1/2 right-3 -translate-y-1/2 rounded p-0.5 text-zinc-500 hover:text-zinc-200"
            >
              <X className="h-4 w-4" />
            </button>
          )}
        </div>
        {liveSuggestions && liveSuggestions.length > 0 && (
          <div className="flex flex-wrap items-center gap-2">
            {liveSuggestions.map((term) => (
              <button
                key={term}
                type="button"
                onClick={() => setSearchQuery(term)}
                className="rounded-full border border-white/10 bg-white/[0.03] px-2.5 py-0.5 text-xs text-zinc-300 transition hover:bg-white/[0.08]"
              >
                {term}
              </button>
            ))}
          </div>
        )}
        {!searchQuery && (
          <div className="flex flex-wrap items-center gap-2">
            <span className="text-xs text-zinc-500">Suggestions:</span>
            {suggestions.map((term) => (
              <button
                key={term}
                type="button"
                onClick={() => setSearchQuery(term)}
                className="rounded-full border border-white/10 bg-white/[0.03] px-2.5 py-0.5 text-xs text-zinc-300 transition hover:bg-white/[0.08]"
              >
                {term}
              </button>
            ))}
          </div>
        )}
      </div>

      {isLoading ? (
        <p className="text-sm text-zinc-500">Searching catalog...</p>
      ) : isError ? (
        <div className="rounded-xl border border-rose-500/25 bg-rose-500/10 p-6 text-center">
          <p className="text-sm font-medium text-rose-200">
            Search timed out or failed
          </p>
          <p className="mt-1 text-xs text-rose-300/80">
            {error instanceof Error ? error.message : String(error)}
          </p>
          <button
            type="button"
            onClick={() => void refetch()}
            className="mt-3 rounded-lg bg-white px-4 py-1.5 text-xs font-medium text-zinc-950 transition hover:bg-zinc-200"
          >
            Retry Search
          </button>
        </div>
      ) : debouncedQuery.length < 2 ? (
        <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-8 text-center">
          <p className="text-sm font-medium text-zinc-300">
            Type at least 2 characters to search
          </p>
          <p className="mt-1 text-xs text-zinc-500">
            Try searching for Kiasmos, Nils Frahm, Bicep, or Khruangbin.
          </p>
        </div>
      ) : tracks.length === 0 && albums.length === 0 && artists.length === 0 ? (
        <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-8 text-center">
          <p className="text-sm font-medium text-zinc-300">
            No results for "{searchQuery}"
          </p>
          <p className="mt-1 text-xs text-zinc-500">
            Try searching for Kiasmos, Nils Frahm, Bicep, or Khruangbin.
          </p>
        </div>
      ) : (
        <>
          {tracks.length > 0 && (
            <section>
              <h2 className="mb-3 text-base font-semibold text-zinc-100">Tracks</h2>
              <div className="space-y-1">
                {tracks.map((track) => (
                  <TrackRow
                    key={track.id}
                    track={track}
                    isCurrent={state.currentTrack?.id === track.id}
                    isPlaying={state.status === Status.StatusPlaying}
                    onPlay={(t) => void playTrackData(t, tracks)}
                    onToggleLike={() => void handleToggleLike(track)}
                    onAddToQueue={() => void addTrackDataToQueue(track)}
                  />
                ))}
              </div>
              {continuation && (
                <div className="mt-4">
                  <button
                    type="button"
                    onClick={() => void handleLoadMore()}
                    className="rounded-lg border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-zinc-200 transition hover:bg-white/[0.08]"
                  >
                    Load More Results
                  </button>
                </div>
              )}
            </section>
          )}

          {albums.length > 0 && (
            <section>
              <h2 className="mb-4 text-base font-semibold text-zinc-100">Albums</h2>
              <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
                {albums.map((album) => (
                  <AlbumCard
                    key={album.id}
                    title={album.title}
                    subtitle={`${album.artistName} · ${album.releaseYear}`}
                    artworkUrl={album.artworkUrl}
                    onOpen={() => navigate("album", album.id)}
                  />
                ))}
              </div>
              {continuation && (
                <div className="mt-4">
                  <button
                    type="button"
                    onClick={() => void handleLoadMore()}
                    className="rounded-lg border border-white/10 bg-white/[0.04] px-4 py-2 text-xs font-medium text-zinc-200 transition hover:bg-white/[0.08]"
                  >
                    Load More Results
                  </button>
                </div>
              )}
            </section>
          )}

          {artists.length > 0 && (
            <section>
              <h2 className="mb-4 text-base font-semibold text-zinc-100">Artists</h2>
              <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
                {artists.map((artist) => (
                  <button
                    key={artist.id}
                    type="button"
                    onClick={() => navigate("artist", artist.id)}
                    className="rounded-xl border border-white/[0.06] bg-[#141720]/80 p-4 text-left transition hover:border-white/15 hover:bg-[#191d28]"
                  >
                    <img
                      src={highResArtwork(artist.imageUrl)}
                      alt={artist.name}
                      className="mb-3 h-16 w-16 rounded-full bg-black object-contain"
                    />
                    <p className="text-sm font-medium text-zinc-100">{artist.name}</p>
                    <p className="text-xs text-zinc-500">{artist.subscribers}</p>
                  </button>
                ))}
              </div>
            </section>
          )}
        </>
      )}
    </div>
  );
}
