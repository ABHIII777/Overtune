import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { FileMusic, FolderPlus } from "lucide-react";
import { overtuneClient } from "../services/overtuneClient";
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
  const { state, playTrack, addToQueue } = usePlayback();
  const navigate = useUIStore((s) => s.navigate);
  const queryClient = useQueryClient();

  const { data, isLoading } = useQuery({
    queryKey: ["catalog", "search", ""],
    queryFn: () => overtuneClient.search(""),
  });

  const handleToggleLike = async (trackId: string) => {
    await overtuneClient.toggleLike(trackId);
    await queryClient.invalidateQueries({ queryKey: ["catalog"] });
  };

  const allTracks = data?.tracks ?? [];
  const albums = data?.albums ?? [];
  const playlists = data?.playlists ?? [];
  const artists = data?.artists ?? [];

  const [folderInput, setFolderInput] = useState("");
  const [scanMessage, setScanMessage] = useState<string | null>(null);

  const { data: localTracksRaw } = useQuery({
    queryKey: ["library", "local-tracks"],
    queryFn: () => overtuneClient.listLocalTracks(),
    enabled: mode === "local",
  });
  const localTracks = localTracksRaw ?? [];

  const handleScanFolder = async (e: React.FormEvent) => {
    e.preventDefault();
    const target = folderInput.trim();
    if (!target) return;
    setScanMessage("Scanning...");
    try {
      const summary = await overtuneClient.scanLocalFolder(target);
      setScanMessage(`Scanned ${summary.scannedFiles} files (${summary.addedTracks} indexed).`);
      setFolderInput("");
      await queryClient.invalidateQueries({ queryKey: ["library", "local-tracks"] });
    } catch (err) {
      setScanMessage(`Scan failed: ${String(err)}`);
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
                onPlay={(t) =>
                  void playTrack(
                    t.id,
                    localTracks.map((item) => item.id),
                  )
                }
                onToggleLike={handleToggleLike}
                onAddToQueue={(id) => void addToQueue(id)}
              />
            ))}
          </div>
        )}
      </div>
    );
  }

  return (
    <div className="space-y-6 p-6 pb-10">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">{TITLES[mode]}</h1>
        <p className="mt-1 text-xs text-zinc-500">
          Persistent SQLite library arrives in Phase 5
        </p>
      </div>

      {isLoading ? (
        <p className="text-sm text-zinc-500">Loading...</p>
      ) : mode === "albums" ? (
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
      ) : mode === "playlists" ? (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {playlists.map((playlist) => (
            <AlbumCard
              key={playlist.id}
              title={playlist.title}
              subtitle={playlist.description}
              artworkUrl={playlist.artworkUrl}
              onOpen={() => navigate("playlist", playlist.id)}
            />
          ))}
        </div>
      ) : mode === "artists" ? (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
          {artists.map((artist) => (
            <button
              key={artist.id}
              type="button"
              onClick={() => navigate("artist", artist.id)}
              className="rounded-xl border border-white/[0.06] bg-[#141720]/80 p-4 text-left transition hover:border-white/15 hover:bg-[#191d28]"
            >
              <img
                src={artist.imageUrl}
                alt={artist.name}
                className="mb-3 h-16 w-16 rounded-full object-cover"
              />
              <p className="text-sm font-medium text-zinc-100">{artist.name}</p>
              <p className="text-xs text-zinc-500">{artist.subscribers}</p>
            </button>
          ))}
        </div>
      ) : (
        (() => {
          const tracks = mode === "liked" ? allTracks.filter((t) => t.isLiked) : allTracks;
          if (tracks.length === 0) {
            return (
              <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-8 text-center text-sm text-zinc-500">
                No liked tracks yet. Click the heart icon on any track to add it here.
              </div>
            );
          }
          return (
            <div className="space-y-1">
              {tracks.map((track, idx) => (
                <TrackRow
                  key={track.id}
                  track={track}
                  index={idx}
                  isCurrent={state.currentTrack?.id === track.id}
                  isPlaying={state.status === Status.StatusPlaying}
                  onPlay={(t) =>
                    void playTrack(
                      t.id,
                      tracks.map((item) => item.id),
                    )
                  }
                  onToggleLike={handleToggleLike}
                  onAddToQueue={(id) => void addToQueue(id)}
                />
              ))}
            </div>
          );
        })()
      )}
    </div>
  );
}
