import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { FileMusic, FolderPlus, Plus } from "lucide-react";
import { overtuneClient, type Track } from "../services/overtuneClient";
import { highResArtwork } from "../utils/format";
import { usePlayback } from "../hooks/usePlayback";
import { useUIStore } from "../stores/uiStore";
import { TrackRow } from "../components/ui/TrackRow";
import { AlbumCard } from "../components/ui/AlbumCard";
import { Status } from "../../bindings/overtune/internal/playback/models";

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

export function LibraryPage({ mode = "all" }: LibraryPageProps) {
  const { state, playTrackData, addTrackDataToQueue } = usePlayback();
  const navigate = useUIStore((s) => s.navigate);
  const queryClient = useQueryClient();
  const [folderInput, setFolderInput] = useState("");
  const [scanMessage, setScanMessage] = useState<string | null>(null);
  const [playlistTitle, setPlaylistTitle] = useState("");

  const { data: localTracksRaw } = useQuery({
    queryKey: ["library", "local-tracks"],
    queryFn: () => overtuneClient.listLocalTracks(),
    enabled: mode === "local",
  });
  const localTracks = localTracksRaw ?? [];

  const { data: likedTracksRaw, isLoading: loadingLiked } = useQuery({
    queryKey: ["library", "liked"],
    queryFn: () => overtuneClient.listLikedTracks(),
    enabled: mode === "liked",
  });

  const { data: allLibraryRaw, isLoading: loadingAll } = useQuery({
    queryKey: ["library", "all"],
    queryFn: () => overtuneClient.listAllLibraryTracks(),
    enabled: mode === "all",
  });

  const { data: userPlaylistsRaw, isLoading: loadingPlaylists } = useQuery({
    queryKey: ["library", "playlists"],
    queryFn: () => overtuneClient.listUserPlaylists(),
    enabled: mode === "playlists",
  });

  const { data: savedAlbumsRaw, isLoading: loadingAlbums } = useQuery({
    queryKey: ["library", "albums"],
    queryFn: () => overtuneClient.listSavedAlbums(),
    enabled: mode === "albums",
  });

  const { data: savedArtistsRaw, isLoading: loadingArtists } = useQuery({
    queryKey: ["library", "artists"],
    queryFn: () => overtuneClient.listSavedArtists(),
    enabled: mode === "artists",
  });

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

  const handleScanFolder = async (e: React.FormEvent) => {
    e.preventDefault();
    const target = folderInput.trim();
    if (!target) return;
    setScanMessage("Scanning...");
    try {
      const summary = await overtuneClient.scanLocalFolder(target);
      setScanMessage(`Scanned ${summary.scannedFiles} files (${summary.addedTracks} indexed).`);
      setFolderInput("");
      await queryClient.invalidateQueries({ queryKey: ["library"] });
    } catch (err) {
      setScanMessage(`Scan failed: ${String(err)}`);
    }
  };

  const handleCreatePlaylist = async (e: React.FormEvent) => {
    e.preventDefault();
    const title = playlistTitle.trim();
    if (!title) return;
    await overtuneClient.createPlaylist(title, "User playlist");
    setPlaylistTitle("");
    await queryClient.invalidateQueries({ queryKey: ["library", "playlists"] });
  };

  const handleBrowseFolder = async () => {
    setScanMessage("Opening folder picker...");
    try {
      const summary = await overtuneClient.selectAndScanLocalFolder();
      if (summary.scannedFiles > 0 || summary.addedTracks > 0) {
        setScanMessage(`Scanned ${summary.scannedFiles} files (${summary.addedTracks} indexed).`);
        await queryClient.invalidateQueries({ queryKey: ["library"] });
      } else {
        setScanMessage(null);
      }
    } catch (err) {
      setScanMessage(`Browse failed: ${String(err)}`);
    }
  };

  if (mode === "local") {
    return (
      <div className="space-y-6 p-6 pb-10">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Local Music</h1>
          <p className="mt-1 text-xs text-zinc-500">
            Index MP3, FLAC, WAV, AAC, M4A, OGG, Opus, and ALAC folders into SQLite.
          </p>
        </div>

        <form onSubmit={handleScanFolder} className="flex max-w-xl gap-2">
          <input
            type="text"
            value={folderInput}
            onChange={(e) => setFolderInput(e.target.value)}
            placeholder="/Users/you/Music"
            aria-label="Local music folder path"
            className="flex-1 rounded-lg border border-white/10 bg-white/[0.04] px-3 py-2 text-sm text-white placeholder-zinc-500 outline-none focus:border-sky-500/50"
          />
          <button
            type="button"
            onClick={() => void handleBrowseFolder()}
            className="inline-flex items-center gap-1.5 rounded-lg border border-white/15 bg-white/[0.05] px-3.5 py-2 text-xs font-medium text-zinc-200 transition hover:bg-white/10"
          >
            Browse
          </button>
          <button
            type="submit"
            className="inline-flex items-center gap-1.5 rounded-lg bg-white px-4 py-2 text-xs font-medium text-zinc-950 transition hover:bg-zinc-200"
          >
            <FolderPlus className="h-3.5 w-3.5" />
            Scan Folder
          </button>
        </form>

        {scanMessage && <p className="text-xs text-sky-400">{scanMessage}</p>}

        {localTracks.length === 0 ? (
          <div className="flex flex-col items-center justify-center rounded-2xl border border-dashed border-white/10 bg-white/[0.02] p-12 text-center">
            <FileMusic className="h-10 w-10 text-zinc-600" />
            <p className="mt-3 text-sm font-medium text-zinc-200">
              No local tracks indexed yet
            </p>
            <p className="mt-1 max-w-md text-xs text-zinc-500">
              Enter a folder path above to scan and play local audio files via FFmpeg + Core Audio.
            </p>
          </div>
        ) : (
          <div className="space-y-1">
            {localTracks.map((track, idx) => (
              <TrackRow
                key={track.id}
                track={track}
                index={idx}
                isCurrent={state.currentTrack?.id === track.id}
                isPlaying={state.status === Status.StatusPlaying}
                onPlay={(t) => void playTrackData(t, localTracks)}
                onToggleLike={() => void handleToggleLike(track)}
                onAddToQueue={() => void addTrackDataToQueue(track)}
              />
            ))}
          </div>
        )}
      </div>
    );
  }

  if (mode === "playlists") {
    const playlists = userPlaylistsRaw ?? [];
    return (
      <div className="space-y-6 p-6 pb-10">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Playlists</h1>
          <p className="mt-1 text-xs text-zinc-500">Persisted in SQLite</p>
        </div>

        <form onSubmit={handleCreatePlaylist} className="flex max-w-md gap-2">
          <input
            type="text"
            value={playlistTitle}
            onChange={(e) => setPlaylistTitle(e.target.value)}
            placeholder="New playlist name..."
            aria-label="New playlist name"
            className="flex-1 rounded-lg border border-white/10 bg-white/[0.04] px-3 py-2 text-sm text-white placeholder-zinc-500 outline-none focus:border-sky-500/50"
          />
          <button
            type="submit"
            className="inline-flex items-center gap-1.5 rounded-lg bg-white px-4 py-2 text-xs font-medium text-zinc-950 transition hover:bg-zinc-200"
          >
            <Plus className="h-3.5 w-3.5" />
            Create
          </button>
        </form>

        {loadingPlaylists ? (
          <p className="text-sm text-zinc-500">Loading playlists...</p>
        ) : playlists.length === 0 ? (
          <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-8 text-center text-sm text-zinc-500">
            No playlists yet. Create one above.
          </div>
        ) : (
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {playlists.map((playlist) => (
              <AlbumCard
                key={playlist.id}
                title={playlist.title}
                subtitle={`${playlist.trackCount} tracks`}
                artworkUrl={playlist.artworkUrl}
                onOpen={() => navigate("playlist", playlist.id)}
              />
            ))}
          </div>
        )}
      </div>
    );
  }

  if (mode === "albums") {
    const albums = savedAlbumsRaw ?? [];
    return (
      <div className="space-y-6 p-6 pb-10">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Saved Albums</h1>
          <p className="mt-1 text-xs text-zinc-500">Persisted in SQLite</p>
        </div>
        {loadingAlbums ? (
          <p className="text-sm text-zinc-500">Loading albums...</p>
        ) : albums.length === 0 ? (
          <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-8 text-center text-sm text-zinc-500">
            No saved albums yet. Open an album and click Save Album.
          </div>
        ) : (
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
            {albums.map((album) => (
              <AlbumCard
                key={album.id}
                title={album.title}
                subtitle={`${album.artistName}${album.releaseYear ? ` · ${album.releaseYear}` : ""}`}
                artworkUrl={album.artworkUrl}
                onOpen={() => navigate("album", album.id)}
              />
            ))}
          </div>
        )}
      </div>
    );
  }

  if (mode === "artists") {
    const artists = savedArtistsRaw ?? [];
    return (
      <div className="space-y-6 p-6 pb-10">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Followed Artists</h1>
          <p className="mt-1 text-xs text-zinc-500">Persisted in SQLite</p>
        </div>
        {loadingArtists ? (
          <p className="text-sm text-zinc-500">Loading artists...</p>
        ) : artists.length === 0 ? (
          <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-8 text-center text-sm text-zinc-500">
            No followed artists yet. Open an artist page and click Follow.
          </div>
        ) : (
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
            {artists.map((artist) => (
              <button
                key={artist.id}
                type="button"
                onClick={() => navigate("artist", artist.id)}
                className="group flex flex-col items-center rounded-xl border border-white/[0.06] bg-white/[0.02] p-4 text-center transition hover:bg-white/[0.05]"
              >
                <img
                  src={highResArtwork(artist.imageUrl)}
                  alt={artist.name}
                  className="h-24 w-24 rounded-full bg-black object-contain ring-1 ring-white/10 transition-transform group-hover:scale-105"
                />
                <p className="mt-3 w-full truncate text-sm font-medium text-zinc-100">
                  {artist.name}
                </p>
                {artist.subscribers && (
                  <p className="mt-0.5 truncate text-xs text-zinc-500">
                    {artist.subscribers}
                  </p>
                )}
              </button>
            ))}
          </div>
        )}
      </div>
    );
  }

  const tracks = mode === "liked" ? (likedTracksRaw ?? []) : (allLibraryRaw ?? []);
  const isLoading = mode === "liked" ? loadingLiked : loadingAll;

  return (
    <div className="space-y-6 p-6 pb-10">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">{TITLES[mode]}</h1>
        <p className="mt-1 text-xs text-zinc-500">Persisted in SQLite</p>
      </div>

      {isLoading ? (
        <p className="text-sm text-zinc-500">Loading...</p>
      ) : tracks.length === 0 ? (
        <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-8 text-center text-sm text-zinc-500">
          {mode === "liked"
            ? "No liked tracks yet. Click the heart icon on any track to add it here."
            : "Your library is empty. Play, like, or scan local tracks to populate it."}
        </div>
      ) : (
        <div className="space-y-1">
          {tracks.map((track, idx) => (
            <TrackRow
              key={track.id}
              track={track}
              index={idx}
              totalCount={tracks.length}
              isCurrent={state.currentTrack?.id === track.id}
              isPlaying={state.status === Status.StatusPlaying}
              canReorder={mode === "liked"}
              onPlay={(t) => void playTrackData(t, tracks)}
              onToggleLike={() => void handleToggleLike(track)}
              onAddToQueue={() => void addTrackDataToQueue(track)}
              onMoveUp={
                mode === "liked" && idx > 0
                  ? () => void handleReorderLiked(idx, idx - 1)
                  : undefined
              }
              onMoveDown={
                mode === "liked" && idx < tracks.length - 1
                  ? () => void handleReorderLiked(idx, idx + 1)
                  : undefined
              }
              onDragReorder={
                mode === "liked"
                  ? (from, to) => void handleReorderLiked(from, to)
                  : undefined
              }
            />
          ))}
        </div>
      )}
    </div>
  );
}
