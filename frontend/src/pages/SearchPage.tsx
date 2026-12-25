import { useEffect, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { overtuneClient, type Album, type Track } from "../services/overtuneClient";
import { useUIStore } from "../stores/uiStore";
import { usePlayback } from "../hooks/usePlayback";
import { SearchHero } from "../components/search/SearchHero";
import { DiscoverySections } from "../components/search/DiscoverySections";
import { LiveSuggestionsPanel } from "../components/search/LiveSuggestionsPanel";
import { SearchResultsView } from "../components/search/SearchResultsView";

export function SearchPage() {
  const searchQuery = useUIStore((s) => s.searchQuery);
  const setSearchQuery = useUIStore((s) => s.setSearchQuery);
  const recentSearches = useUIStore((s) => s.recentSearches);
  const addRecentSearch = useUIStore((s) => s.addRecentSearch);
  const removeRecentSearch = useUIStore((s) => s.removeRecentSearch);
  const clearRecentSearches = useUIStore((s) => s.clearRecentSearches);
  const navigate = useUIStore((s) => s.navigate);

  const { state, playTrackData, addTrackDataToQueue } = usePlayback();
  const queryClient = useQueryClient();

  useEffect(() => {
    console.debug("[overtune:search] SearchPage mounted");
    return () => {
      console.debug("[overtune:search] SearchPage unmounted");
    };
  }, []);

  const [extraTracks, setExtraTracks] = useState<Track[]>([]);
  const [continuation, setContinuation] = useState("");
  const [debouncedQuery, setDebouncedQuery] = useState(searchQuery.trim());
  const [activeSuggestionIdx, setActiveSuggestionIdx] = useState(-1);

  useEffect(() => {
    const trimmed = searchQuery.trim();
    setActiveSuggestionIdx(-1);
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
    refetch,
  } = useQuery({
    queryKey: ["catalog", "search", debouncedQuery],
    queryFn: () => overtuneClient.search(debouncedQuery),
    enabled: debouncedQuery.length >= 2,
    retry: 1,
  });

  const { data: liveSuggestions = [] } = useQuery({
    queryKey: ["catalog", "suggestions", debouncedQuery],
    queryFn: () => overtuneClient.searchSuggestions(debouncedQuery),
    enabled: debouncedQuery.length >= 2,
    retry: false,
  });

  const { data: homeFeed } = useQuery({
    queryKey: ["catalog", "home"],
    queryFn: () => overtuneClient.getHome(),
  });

  const { data: savedAlbums = [] } = useQuery({
    queryKey: ["library", "albums"],
    queryFn: () => overtuneClient.listSavedAlbums(),
  });
  const savedAlbumIds = new Set<string>((savedAlbums ?? []).map((a) => a.id));

  useEffect(() => {
    setExtraTracks([]);
    setContinuation(results?.continuation ?? "");
  }, [results, debouncedQuery]);

  const tracks = [...(results?.tracks ?? []), ...extraTracks];
  const albums = results?.albums ?? [];
  const artists = results?.artists ?? [];
  const playlists = results?.playlists ?? [];

  // Record successful search query with best available artwork into recent history.
  useEffect(() => {
    if (!debouncedQuery || debouncedQuery.length < 2 || !results) return;
    const topArt =
      artists[0]?.imageUrl ||
      tracks[0]?.artworkUrl ||
      albums[0]?.artworkUrl ||
      playlists[0]?.artworkUrl ||
      "";
    const subtitle =
      artists[0]?.name || tracks[0]?.artistName || albums[0]?.artistName || "";
    addRecentSearch({
      query: debouncedQuery,
      artworkUrl: topArt,
      subtitle,
      kind: artists[0] ? "artist" : tracks[0] ? "track" : "query",
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [debouncedQuery, results]);

  const handleSubmitQuery = (term: string) => {
    const trimmed = term.trim();
    if (!trimmed) return;
    setSearchQuery(trimmed);
    setDebouncedQuery(trimmed);
    setActiveSuggestionIdx(-1);
  };

  const handleClear = () => {
    setSearchQuery("");
    setDebouncedQuery("");
    setExtraTracks([]);
    setContinuation("");
    setActiveSuggestionIdx(-1);
  };

  const handleLoadMore = async () => {
    if (!continuation) return;
    const more = await overtuneClient.searchMore(debouncedQuery, continuation);
    setExtraTracks((prev) => [...prev, ...(more.tracks ?? [])]);
    setContinuation(more.continuation ?? "");
  };

  const handleToggleLike = async (track: Track) => {
    await overtuneClient.toggleLikeTrack(track);
    await queryClient.invalidateQueries({ queryKey: ["catalog"] });
    await queryClient.invalidateQueries({ queryKey: ["library"] });
  };

  const handleToggleSaveAlbum = async (album: Album) => {
    await overtuneClient.toggleSaveAlbum(album);
    await queryClient.invalidateQueries({ queryKey: ["library", "albums"] });
    await queryClient.invalidateQueries({
      queryKey: ["library", "album-saved", album.id],
    });
  };

  const isSearching = searchQuery.trim().length >= 2;
  const suggestionsList = liveSuggestions ?? [];

  const handleInputKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (suggestionsList.length === 0) return;
    if (e.key === "ArrowDown") {
      e.preventDefault();
      setActiveSuggestionIdx((prev) =>
        prev < suggestionsList.length - 1 ? prev + 1 : 0
      );
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      setActiveSuggestionIdx((prev) =>
        prev > 0 ? prev - 1 : suggestionsList.length - 1
      );
    } else if (e.key === "Enter" && activeSuggestionIdx >= 0) {
      e.preventDefault();
      handleSubmitQuery(suggestionsList[activeSuggestionIdx]);
    }
  };

  return (
    <div className="mx-auto w-full max-w-[1360px] space-y-8 px-6 pt-3 pb-28 sm:px-10">
      <SearchHero
        query={searchQuery}
        isCompact={isSearching}
        onQueryChange={setSearchQuery}
        onSubmit={handleSubmitQuery}
        onClear={handleClear}
        onKeyDown={handleInputKeyDown}
      />

      {isSearching ? (
        <div className="space-y-6">
          <LiveSuggestionsPanel
            suggestions={suggestionsList}
            activeIndex={activeSuggestionIdx}
            onSelect={handleSubmitQuery}
          />

          {debouncedQuery.length >= 2 && (
            <SearchResultsView
              query={debouncedQuery}
              isLoading={isLoading}
              isError={isError}
              tracks={tracks}
              albums={albums}
              artists={artists}
              playlists={playlists}
              savedAlbumIds={savedAlbumIds}
              continuation={continuation}
              currentTrackId={state.currentTrack?.id}
              playbackStatus={state.status}
              onRetry={() => void refetch()}
              onLoadMore={() => void handleLoadMore()}
              onPlayTrack={(t) => {
                console.debug("[overtune:search] search result clicked", {
                  trackId: t.id,
                  title: t.title,
                  query: debouncedQuery,
                  currentTrackId: state.currentTrack?.id ?? null,
                  playbackStatus: state.status,
                });
                void overtuneClient
                  .recordSearchSelection(
                    debouncedQuery,
                    t.id,
                    "track",
                    t.artistId,
                    t.artistName,
                    t.albumId,
                    t.albumTitle
                  )
                  .catch((err) => {
                    console.warn("[overtune:search] recordSearchSelection failed", err);
                  });
                void playTrackData(t, [t]).catch((err) => {
                  console.error("[overtune:search] playTrackData failed", {
                    trackId: t.id,
                    err,
                  });
                });
              }}
              onAddToQueue={(t) => void addTrackDataToQueue(t)}
              onToggleLike={(t) => void handleToggleLike(t)}
              onToggleSaveAlbum={(a) => void handleToggleSaveAlbum(a)}
              onOpenArtist={(id) => {
                const ar = artists.find((a) => a.id === id);
                void overtuneClient.recordSearchSelection(
                  debouncedQuery,
                  id,
                  "artist",
                  id,
                  ar?.name ?? "",
                  "",
                  ""
                );
                navigate("artist", id);
              }}
              onOpenAlbum={(id) => {
                const al = albums.find((a) => a.id === id);
                void overtuneClient.recordSearchSelection(
                  debouncedQuery,
                  id,
                  "album",
                  al?.artistId ?? "",
                  al?.artistName ?? "",
                  id,
                  al?.title ?? ""
                );
                navigate("album", id);
              }}
              onOpenPlaylist={(id) => navigate("playlist", id)}
              onRefineQuery={handleSubmitQuery}
            />
          )}
        </div>
      ) : (
        <DiscoverySections
          recentSearches={recentSearches}
          moodPlaylists={homeFeed?.moodPlaylists ?? []}
          onSelectQuery={handleSubmitQuery}
          onOpenPlaylist={(id) => navigate("playlist", id)}
          onRemoveRecent={removeRecentSearch}
          onClearRecent={clearRecentSearches}
        />
      )}
    </div>
  );
}
