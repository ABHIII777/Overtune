import { useMemo, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { FolderPlus, Heart, Play, Shuffle } from "lucide-react";
import { overtuneClient, type Album, type Track } from "../services/overtuneClient";
import { usePlayback } from "../hooks/usePlayback";
import { useUIStore } from "../stores/uiStore";
import { highResArtwork } from "../utils/format";
import { AmbientHeroBackdrop } from "../components/ui/AmbientHeroBackdrop";
import {
  LibraryHeader,
  type LibrarySortDir,
  type LibrarySortField,
  type LibraryTab,
} from "../components/library/LibraryHeader";
import { LibraryPlaylistsView } from "../components/library/LibraryPlaylistsView";
import { LibraryAlbumsView } from "../components/library/LibraryAlbumsView";
import { LibraryArtistsView } from "../components/library/LibraryArtistsView";
import { LibrarySongsView } from "../components/library/LibrarySongsView";

interface LibraryPageProps {
  mode?: "all" | "liked" | "playlists" | "albums" | "artists" | "local";
}

const TITLES: Record<NonNullable<LibraryPageProps["mode"]>, string> = {
  all: "Library",
  liked: "Liked Songs",
  playlists: "Playlists",
  albums: "Albums",
  artists: "Artists",
  local: "Local Music",
};

const SUBTITLES: Record<NonNullable<LibraryPageProps["mode"]>, string> = {
  all: "Your personal music collection, persisted locally by Overtune.",
  liked: "Tracks you have hearted, in your preferred listening order.",
  playlists: "Custom collections crafted and stored in your library.",
  albums: "Full records saved to your personal collection.",
  artists: "Artists you follow across streaming and local music.",
  local: "Index MP3, FLAC, WAV, AAC, M4A, OGG, Opus, and ALAC folders into SQLite.",
};

function sortTracks(
  list: Track[],
  field: LibrarySortField,
  dir: LibrarySortDir
): Track[] {
  if (field === "default") return list;
  const copy = [...list];
  const mul = dir === "asc" ? 1 : -1;
  copy.sort((a, b) => {
    switch (field) {
      case "title":
        return a.title.localeCompare(b.title) * mul;
      case "artist":
        return a.artistName.localeCompare(b.artistName) * mul;
      case "album":
        return a.albumTitle.localeCompare(b.albumTitle) * mul;
      case "duration":
        return (a.durationMs - b.durationMs) * mul;
      default:
        return 0;
    }
  });
  return copy;
}

export function LibraryPage({ mode = "all" }: LibraryPageProps) {
  const { state, playTrackData, addTrackDataToQueue } = usePlayback();
  const navigate = useUIStore((s) => s.navigate);
  const queryClient = useQueryClient();

  const [activeTab, setActiveTab] = useState<LibraryTab>("all");
  const [filterQuery, setFilterQuery] = useState("");
  const [sortField, setSortField] = useState<LibrarySortField>("default");
  const [sortDir, setSortDir] = useState<LibrarySortDir>("asc");

  const [folderInput, setFolderInput] = useState("");
  const [scanMessage, setScanMessage] = useState<string | null>(null);

  const { data: localTracksRaw, isLoading: loadingLocal } = useQuery({
    queryKey: ["library", "local-tracks"],
    queryFn: () => overtuneClient.listLocalTracks(),
    enabled: mode === "local" || (mode === "all" && activeTab === "local"),
  });

  const { data: likedTracksRaw, isLoading: loadingLiked } = useQuery({
    queryKey: ["library", "liked"],
    queryFn: () => overtuneClient.listLikedTracks(),
    enabled: mode === "liked" || mode === "all",
  });

  const { data: allLibraryRaw, isLoading: loadingAll } = useQuery({
    queryKey: ["library", "all"],
    queryFn: () => overtuneClient.listAllLibraryTracks(),
    enabled: mode === "all",
  });

  const { data: userPlaylistsRaw, isLoading: loadingPlaylists } = useQuery({
    queryKey: ["library", "playlists"],
    queryFn: () => overtuneClient.listUserPlaylists(),
    enabled: mode === "playlists" || mode === "all",
  });

  const { data: savedAlbumsRaw, isLoading: loadingAlbums } = useQuery({
    queryKey: ["library", "albums"],
    queryFn: () => overtuneClient.listSavedAlbums(),
    enabled: mode === "albums" || mode === "all",
  });

  const { data: savedArtistsRaw, isLoading: loadingArtists } = useQuery({
    queryKey: ["library", "artists"],
    queryFn: () => overtuneClient.listSavedArtists(),
    enabled: mode === "artists" || mode === "all",
  });

  const allTracks = allLibraryRaw ?? [];
  const likedTracks = likedTracksRaw ?? [];
  const localTracks = localTracksRaw ?? [];
  const playlists = userPlaylistsRaw ?? [];
  const albums = savedAlbumsRaw ?? [];
  const artists = savedArtistsRaw ?? [];

  const q = filterQuery.trim().toLowerCase();

  const filteredPlaylists = useMemo(() => {
    if (!q) return playlists;
    return playlists.filter(
      (p) =>
        p.title.toLowerCase().includes(q) ||
        p.description.toLowerCase().includes(q)
    );
  }, [playlists, q]);

  const filteredAlbums = useMemo(() => {
    if (!q) return albums;
    return albums.filter(
      (a) =>
        a.title.toLowerCase().includes(q) ||
        a.artistName.toLowerCase().includes(q)
    );
  }, [albums, q]);

  const filteredArtists = useMemo(() => {
    if (!q) return artists;
    return artists.filter((a) => a.name.toLowerCase().includes(q));
  }, [artists, q]);

  const baseSongs =
    mode === "liked"
      ? likedTracks
      : mode === "local" || (mode === "all" && activeTab === "local")
        ? localTracks
        : allTracks;

  const filteredSongs = useMemo(() => {
    const matched = !q
      ? baseSongs
      : baseSongs.filter(
          (t) =>
            t.title.toLowerCase().includes(q) ||
            t.artistName.toLowerCase().includes(q) ||
            t.albumTitle.toLowerCase().includes(q)
        );
    return sortTracks(matched, sortField, sortDir);
  }, [baseSongs, q, sortField, sortDir]);

  const handleToggleLike = async (track: Track) => {
    await overtuneClient.toggleLikeTrack(track);
    await queryClient.invalidateQueries({ queryKey: ["library"] });
    await queryClient.invalidateQueries({ queryKey: ["catalog"] });
  };

  const handleReorderLiked = async (fromIndex: number, toIndex: number) => {
    if (fromIndex === toIndex) return;
    await overtuneClient.reorderLikedTracks(fromIndex, toIndex);
    await queryClient.invalidateQueries({ queryKey: ["library", "liked"] });
  };

  const handleShuffleList = (list: Track[]) => {
    if (list.length === 0) return;
    const shuffled = [...list];
    for (let i = shuffled.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1));
      [shuffled[i], shuffled[j]] = [shuffled[j], shuffled[i]];
    }
    void playTrackData(shuffled[0], shuffled);
  };

  const handleCreatePlaylist = async (title: string, description: string) => {
    await overtuneClient.createPlaylist(title, description);
    await queryClient.invalidateQueries({ queryKey: ["library", "playlists"] });
  };

  const handlePlayPlaylist = async (id: string, shuffle = false) => {
    const pl = await overtuneClient.getPlaylist(id);
    const tracks = pl.tracks ?? [];
    if (tracks.length === 0) {
      navigate("playlist", id);
      return;
    }
    if (shuffle) handleShuffleList(tracks);
    else void playTrackData(tracks[0], tracks);
  };

  const handleDeletePlaylist = async (id: string) => {
    await overtuneClient.deletePlaylist(id);
    await queryClient.invalidateQueries({ queryKey: ["library", "playlists"] });
  };

  const handlePlayAlbum = async (id: string, shuffle = false) => {
    const alb = await overtuneClient.getAlbum(id);
    const tracks = alb.tracks ?? [];
    if (tracks.length === 0) {
      navigate("album", id);
      return;
    }
    if (shuffle) handleShuffleList(tracks);
    else void playTrackData(tracks[0], tracks);
  };

  const handleQueueAlbum = async (id: string) => {
    const alb = await overtuneClient.getAlbum(id);
    for (const tr of alb.tracks ?? []) {
      await addTrackDataToQueue(tr);
    }
  };

  const handleToggleSaveAlbum = async (album: Album) => {
    await overtuneClient.toggleSaveAlbum(album);
    await queryClient.invalidateQueries({ queryKey: ["library", "albums"] });
    await queryClient.invalidateQueries({
      queryKey: ["library", "album-saved", album.id],
    });
  };

  const handleScanFolder = async (e: React.FormEvent) => {
    e.preventDefault();
    const target = folderInput.trim();
    if (!target) return;
    setScanMessage("Scanning...");
    try {
      const summary = await overtuneClient.scanLocalFolder(target);
      setScanMessage(
        `Scanned ${summary.scannedFiles} files (${summary.addedTracks} indexed).`
      );
      setFolderInput("");
      await queryClient.invalidateQueries({ queryKey: ["library"] });
    } catch (err) {
      setScanMessage(`Scan failed: ${String(err)}`);
    }
  };

  const handleBrowseFolder = async () => {
    setScanMessage("Opening folder picker...");
    try {
      const summary = await overtuneClient.selectAndScanLocalFolder();
      if (summary.scannedFiles > 0 || summary.addedTracks > 0) {
        setScanMessage(
          `Scanned ${summary.scannedFiles} files (${summary.addedTracks} indexed).`
        );
        await queryClient.invalidateQueries({ queryKey: ["library"] });
      } else {
        setScanMessage(null);
      }
    } catch (err) {
      setScanMessage(`Browse failed: ${String(err)}`);
    }
  };

  const effectiveView: LibraryTab =
    mode === "playlists"
      ? "playlists"
      : mode === "albums"
        ? "albums"
        : mode === "artists"
          ? "artists"
          : mode === "local"
            ? "local"
            : mode === "liked"
              ? "songs"
              : activeTab;

  const showSort = effectiveView === "songs" || effectiveView === "local" || effectiveView === "all";
  const canReorderLiked =
    mode === "liked" && q.length === 0 && sortField === "default";

  const likedHeroArtworks = useMemo(
    () =>
      likedTracks
        .map((t) => highResArtwork(t.artworkUrl))
        .filter((u, idx, arr) => Boolean(u) && arr.indexOf(u) === idx)
        .slice(0, 4),
    [likedTracks]
  );

  return (
    <div className="min-h-full w-full pb-28">
      {mode === "liked" && (
        <section className="relative overflow-hidden px-6 pt-6 pb-8 sm:px-10 lg:px-14">
          <AmbientHeroBackdrop artworkUrl={likedHeroArtworks[0]} />
          <div className="relative z-10 flex flex-col gap-7 sm:flex-row sm:items-end">
            <div className="h-44 w-44 shrink-0 overflow-hidden rounded-2xl bg-[#16110F] shadow-[0_24px_70px_-15px_rgba(0,0,0,0.85)] ring-1 ring-white/10 sm:h-52 sm:w-52">
              {likedHeroArtworks.length >= 4 ? (
                <div className="grid h-full w-full grid-cols-2 grid-rows-2">
                  {likedHeroArtworks.map((src, i) => (
                    <img
                      key={i}
                      src={src}
                      alt=""
                      className="h-full w-full object-cover"
                    />
                  ))}
                </div>
              ) : likedHeroArtworks[0] ? (
                <img
                  src={likedHeroArtworks[0]}
                  alt="Liked Songs"
                  className="h-full w-full object-contain bg-black"
                />
              ) : (
                <div className="flex h-full w-full items-center justify-center bg-gradient-to-br from-[#2A1C15] to-[#120F0E]">
                  <Heart className="h-14 w-14 fill-[#F0B994]/80 text-[#F0B994]" />
                </div>
              )}
            </div>

            <div className="min-w-0 flex-1 space-y-3">
              <p className="text-[10.5px] font-semibold uppercase tracking-[0.26em] text-[#F0B994]">
                Personal Collection
              </p>
              <h1 className="font-display text-4xl font-medium tracking-tight text-[#F5EDE7] sm:text-5xl">
                Liked Songs
              </h1>
              <p className="text-sm text-[#A39891]">
                {SUBTITLES.liked}{" "}
                <span className="font-mono-tech text-xs text-[#F5EDE7]/75">
                  · {likedTracks.length}{" "}
                  {likedTracks.length === 1 ? "track" : "tracks"}
                </span>
              </p>
              <div className="flex flex-wrap items-center gap-2.5 pt-1">
                <button
                  type="button"
                  disabled={filteredSongs.length === 0}
                  onClick={() => void playTrackData(filteredSongs[0], filteredSongs)}
                  className="inline-flex items-center gap-2 rounded-full bg-[#F0B994] px-5 py-2 text-xs font-semibold text-[#1A120D] transition hover:bg-[#F7C9A6] disabled:opacity-40"
                >
                  <Play className="h-3.5 w-3.5 fill-current" />
                  Play All
                </button>
                <button
                  type="button"
                  disabled={filteredSongs.length === 0}
                  onClick={() => handleShuffleList(filteredSongs)}
                  className="inline-flex items-center gap-1.5 rounded-full border border-white/[0.12] bg-white/[0.04] px-4 py-2 text-xs font-medium text-[#F5EDE7] transition hover:bg-white/[0.08] disabled:opacity-40"
                >
                  <Shuffle className="h-3.5 w-3.5" />
                  Shuffle
                </button>
              </div>
            </div>
          </div>
        </section>
      )}

      <div className="w-full space-y-8 px-6 pt-4 sm:px-10 lg:px-14">
        <LibraryHeader
          title={mode === "liked" ? "" : TITLES[mode]}
          subtitle={mode === "liked" ? "" : SUBTITLES[mode]}
          activeTab={activeTab}
          showTabs={mode === "all"}
          onSelectTab={setActiveTab}
          counts={{
            tracks: mode === "liked" ? likedTracks.length : allTracks.length,
            playlists: playlists.length,
            albums: albums.length,
            artists: artists.length,
          }}
          filterQuery={filterQuery}
          onFilterQueryChange={setFilterQuery}
          sortField={sortField}
          sortDir={sortDir}
          showSort={showSort}
          onSortFieldChange={setSortField}
          onToggleSortDir={() =>
            setSortDir((prev) => (prev === "asc" ? "desc" : "asc"))
          }
        />

      {effectiveView === "local" && (
        <div className="space-y-3">
          <form onSubmit={(e) => void handleScanFolder(e)} className="flex max-w-xl flex-wrap gap-2">
            <input
              type="text"
              value={folderInput}
              onChange={(e) => setFolderInput(e.target.value)}
              placeholder="/Users/you/Music"
              aria-label="Local music folder path"
              className="flex-1 rounded-full border border-white/[0.08] bg-[#120F0E] px-4 py-2 text-xs text-[#F5EDE7] placeholder-[#6F6661] outline-none focus:border-[#F0B994]/45"
            />
            <button
              type="button"
              onClick={() => void handleBrowseFolder()}
              className="rounded-full border border-white/10 bg-[#120F0E] px-4 py-2 text-xs font-medium text-[#A39891] transition hover:border-[#F0B994]/35 hover:text-[#F5EDE7]"
            >
              Browse
            </button>
            <button
              type="submit"
              className="inline-flex items-center gap-1.5 rounded-full bg-[#F0B994] px-4 py-2 text-xs font-semibold text-[#1A120D] transition hover:bg-[#F7C9A6]"
            >
              <FolderPlus className="h-3.5 w-3.5" />
              Scan Folder
            </button>
          </form>
          {scanMessage && (
            <p className="text-xs text-[#F0B994]">{scanMessage}</p>
          )}
        </div>
      )}

      {effectiveView === "playlists" && (
        <LibraryPlaylistsView
          playlists={filteredPlaylists}
          isLoading={loadingPlaylists}
          onCreatePlaylist={handleCreatePlaylist}
          onOpenPlaylist={(id) => navigate("playlist", id)}
          onPlayPlaylist={handlePlayPlaylist}
          onDeletePlaylist={handleDeletePlaylist}
        />
      )}

      {effectiveView === "albums" && (
        <LibraryAlbumsView
          albums={filteredAlbums}
          isLoading={loadingAlbums}
          onOpenAlbum={(id) => navigate("album", id)}
          onPlayAlbum={handlePlayAlbum}
          onQueueAlbum={handleQueueAlbum}
          onToggleSaveAlbum={handleToggleSaveAlbum}
          onExplore={() => navigate("search")}
        />
      )}

      {effectiveView === "artists" && (
        <LibraryArtistsView
          artists={filteredArtists}
          isLoading={loadingArtists}
          onOpenArtist={(id) => navigate("artist", id)}
          onExplore={() => navigate("search")}
        />
      )}

      {(effectiveView === "songs" || effectiveView === "local") && (
        <LibrarySongsView
          tracks={filteredSongs}
          isLoading={
            mode === "liked"
              ? loadingLiked
              : effectiveView === "local"
                ? loadingLocal
                : loadingAll
          }
          canReorder={canReorderLiked}
          hideTopActions={mode === "liked"}
          isLocalEmpty={effectiveView === "local"}
          emptyTitle={
            mode === "liked"
              ? "No liked tracks yet"
              : effectiveView === "local"
                ? "No local tracks indexed yet"
                : "No songs in your library"
          }
          emptySubtitle={
            mode === "liked"
              ? "Heart any track while listening to collect your favourites here."
              : effectiveView === "local"
                ? "Enter or browse a music folder above to index local audio files."
                : "Play, like, or scan local tracks to populate your library."
          }
          currentTrackId={state.currentTrack?.id}
          playbackStatus={state.status}
          onPlayTrack={(t, list) => void playTrackData(t, list)}
          onShuffleAll={handleShuffleList}
          onToggleLike={(t) => void handleToggleLike(t)}
          onAddToQueue={(t) => void addTrackDataToQueue(t)}
          onReorder={
            canReorderLiked
              ? (from, to) => void handleReorderLiked(from, to)
              : undefined
          }
          onDiscover={effectiveView !== "local" ? () => navigate("search") : undefined}
        />
      )}

      {effectiveView === "all" && (
        <div className="space-y-10">
          {/* Liked Songs Collection Highlight Card */}
          <section className="space-y-4">
            <h2 className="type-section-heading text-[#F5EDE7]">
              Collections
            </h2>
            <button
              type="button"
              onClick={() => navigate("liked")}
              className="group flex w-full max-w-md items-center gap-5 rounded-2xl border border-[#F0B994]/25 bg-gradient-to-r from-[#2A1C15]/80 via-[#16110F] to-[#120F0E] p-4 text-left transition hover:-translate-y-0.5 hover:border-[#F0B994]/50"
            >
              <div className="flex h-16 w-16 shrink-0 items-center justify-center rounded-xl bg-[#F0B994]/15 text-[#F0B994] ring-1 ring-[#F0B994]/25">
                <Heart className="h-7 w-7 fill-[#F0B994]/80" />
              </div>
              <div className="min-w-0 flex-1">
                <p className="font-display text-2xl font-medium text-[#F5EDE7] group-hover:text-[#F0B994]">
                  Liked Songs
                </p>
                <p className="font-mono-tech mt-0.5 text-xs text-[#A39891]">
                  {likedTracks.length}{" "}
                  {likedTracks.length === 1 ? "track" : "tracks"} saved
                </p>
              </div>
            </button>
          </section>

          {filteredPlaylists.length > 0 && (
            <section className="space-y-4">
              <div className="flex items-center justify-between">
                <h2 className="type-section-heading text-[#F5EDE7]">
                  Playlists
                </h2>
                <button
                  type="button"
                  onClick={() => setActiveTab("playlists")}
                  className="text-xs text-[#A39891] transition hover:text-[#F0B994]"
                >
                  See all
                </button>
              </div>
              <LibraryPlaylistsView
                playlists={filteredPlaylists.slice(0, 5)}
                isLoading={loadingPlaylists}
                onCreatePlaylist={handleCreatePlaylist}
                onOpenPlaylist={(id) => navigate("playlist", id)}
                onPlayPlaylist={handlePlayPlaylist}
                onDeletePlaylist={handleDeletePlaylist}
              />
            </section>
          )}

          {filteredAlbums.length > 0 && (
            <section className="space-y-4">
              <div className="flex items-center justify-between">
                <h2 className="type-section-heading text-[#F5EDE7]">
                  Saved Albums
                </h2>
                <button
                  type="button"
                  onClick={() => setActiveTab("albums")}
                  className="text-xs text-[#A39891] transition hover:text-[#F0B994]"
                >
                  See all
                </button>
              </div>
              <LibraryAlbumsView
                albums={filteredAlbums.slice(0, 5)}
                isLoading={loadingAlbums}
                onOpenAlbum={(id) => navigate("album", id)}
                onPlayAlbum={handlePlayAlbum}
                onQueueAlbum={handleQueueAlbum}
                onToggleSaveAlbum={handleToggleSaveAlbum}
                onExplore={() => navigate("search")}
              />
            </section>
          )}

          <section className="space-y-4">
            <div className="flex items-center justify-between">
              <h2 className="type-section-heading text-[#F5EDE7]">Songs</h2>
              {filteredSongs.length > 0 && (
                <button
                  type="button"
                  onClick={() => setActiveTab("songs")}
                  className="text-xs text-[#A39891] transition hover:text-[#F0B994]"
                >
                  See all
                </button>
              )}
            </div>
            <LibrarySongsView
              tracks={filteredSongs}
              isLoading={loadingAll}
              canReorder={false}
              emptyTitle="Your library is waiting"
              emptySubtitle="Play, like, or scan local music folders to build your personal collection."
              currentTrackId={state.currentTrack?.id}
              playbackStatus={state.status}
              onPlayTrack={(t, list) => void playTrackData(t, list)}
              onShuffleAll={handleShuffleList}
              onToggleLike={(t) => void handleToggleLike(t)}
              onAddToQueue={(t) => void addTrackDataToQueue(t)}
              onDiscover={() => navigate("search")}
            />
          </section>
        </div>
      )}
      </div>
    </div>
  );
}
