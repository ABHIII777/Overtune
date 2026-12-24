import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, Bookmark, Check, Pencil, Play, Trash2 } from "lucide-react";
import { overtuneClient, type Album, type Playlist, type Track } from "../services/overtuneClient";
import { highResArtwork } from "../utils/format";
import { useUIStore } from "../stores/uiStore";
import { usePlayback } from "../hooks/usePlayback";
import { TrackRow } from "../components/ui/TrackRow";
import { ArtistCredits } from "../components/ui/ArtistCredits";
import { Status } from "../../bindings/overtune/internal/playback/models";

interface CollectionPageProps {
  kind: "album" | "playlist";
  id: string;
}

export function CollectionPage({ kind, id }: CollectionPageProps) {
  const navigate = useUIStore((s) => s.navigate);
  const { state, playTrackData, addTrackDataToQueue } = usePlayback();
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [editTitle, setEditTitle] = useState("");
  const [editDesc, setEditDesc] = useState("");

  const { data, isLoading } = useQuery<Album | Playlist>({
    queryKey: ["catalog", kind, id],
    queryFn: async (): Promise<Album | Playlist> =>
      kind === "album" ? overtuneClient.getAlbum(id) : overtuneClient.getPlaylist(id),
  });

  const { data: userPlaylistsRaw } = useQuery({
    queryKey: ["library", "playlists"],
    queryFn: () => overtuneClient.listUserPlaylists(),
    enabled: kind === "playlist",
  });
  const { data: albumSaved = false } = useQuery({
    queryKey: ["library", "album-saved", id],
    queryFn: () => overtuneClient.isAlbumSaved(id),
    enabled: kind === "album",
  });
  const isUserPlaylist =
    kind === "playlist" &&
    (id.startsWith("pl-") || (userPlaylistsRaw ?? []).some((p) => p.id === id));

  const handleToggleSaveAlbum = async () => {
    if (kind !== "album" || !data) return;
    await overtuneClient.toggleSaveAlbum(data as Album);
    await queryClient.invalidateQueries({ queryKey: ["library", "album-saved", id] });
    await queryClient.invalidateQueries({ queryKey: ["library", "albums"] });
  };

  const handleToggleLike = async (track: Track) => {
    await overtuneClient.toggleLikeTrack(track);
    await queryClient.invalidateQueries({ queryKey: ["catalog"] });
    await queryClient.invalidateQueries({ queryKey: ["library"] });
  };

  const handleReorderTrack = async (fromIndex: number, toIndex: number) => {
    if (!isUserPlaylist || fromIndex === toIndex) return;
    await overtuneClient.reorderPlaylistTracks(id, fromIndex, toIndex);
    await queryClient.invalidateQueries({ queryKey: ["catalog", "playlist", id] });
    await queryClient.invalidateQueries({ queryKey: ["library", "playlists"] });
  };

  const handleRemoveTrack = async (position: number) => {
    if (!isUserPlaylist) return;
    await overtuneClient.removeTrackFromPlaylist(id, position);
    await queryClient.invalidateQueries({ queryKey: ["catalog", "playlist", id] });
    await queryClient.invalidateQueries({ queryKey: ["library", "playlists"] });
  };

  const handleSaveEdit = async (e: React.FormEvent) => {
    e.preventDefault();
    const title = editTitle.trim();
    if (!title) return;
    await overtuneClient.renamePlaylist(id, title, editDesc.trim());
    setEditing(false);
    await queryClient.invalidateQueries({ queryKey: ["catalog", "playlist", id] });
    await queryClient.invalidateQueries({ queryKey: ["library", "playlists"] });
  };

  const handleDeletePlaylist = async () => {
    if (!isUserPlaylist) return;
    await overtuneClient.deletePlaylist(id);
    await queryClient.invalidateQueries({ queryKey: ["library", "playlists"] });
    navigate("playlists");
  };

  if (isLoading || !data) {
    return <div className="p-6 text-sm text-zinc-500">Loading {kind}...</div>;
  }

  const tracks = data.tracks ?? [];
  const subtitle =
    "artistName" in data
      ? `${data.artistName} · ${data.releaseYear}`
      : data.description;

  return (
    <div className="space-y-8 p-6 pb-10">
      <button
        type="button"
        onClick={() => navigate(isUserPlaylist ? "playlists" : "home")}
        className="inline-flex items-center gap-1.5 text-xs font-medium text-zinc-400 transition hover:text-white"
      >
        <ArrowLeft className="h-3.5 w-3.5" />
        {isUserPlaylist ? "Back to Playlists" : "Back to Home"}
      </button>

      <div className="flex flex-col gap-6 sm:flex-row sm:items-end">
        <img
          src={highResArtwork(data.artworkUrl)}
          alt={data.title}
          className="h-44 w-44 shrink-0 rounded-xl bg-black object-contain shadow-2xl ring-1 ring-white/10"
        />
        <div className="space-y-3">
          <p className="text-xs font-semibold uppercase tracking-widest text-sky-400">
            {kind}
          </p>
          {editing ? (
            <form onSubmit={handleSaveEdit} className="space-y-2">
              <input
                type="text"
                value={editTitle}
                onChange={(e) => setEditTitle(e.target.value)}
                className="w-full max-w-md rounded-lg border border-white/15 bg-white/[0.05] px-3 py-1.5 text-xl font-semibold text-white outline-none focus:border-sky-500/50"
              />
              <input
                type="text"
                value={editDesc}
                onChange={(e) => setEditDesc(e.target.value)}
                placeholder="Description..."
                className="w-full max-w-md rounded-lg border border-white/10 bg-white/[0.04] px-3 py-1.5 text-xs text-zinc-200 outline-none focus:border-sky-500/50"
              />
              <div className="flex gap-2">
                <button
                  type="submit"
                  className="inline-flex items-center gap-1 rounded-lg bg-white px-3 py-1.5 text-xs font-medium text-zinc-950"
                >
                  <Check className="h-3.5 w-3.5" />
                  Save
                </button>
                <button
                  type="button"
                  onClick={() => setEditing(false)}
                  className="rounded-lg border border-white/10 px-3 py-1.5 text-xs text-zinc-300 hover:bg-white/5"
                >
                  Cancel
                </button>
              </div>
            </form>
          ) : (
            <>
              <h1 className="text-3xl font-semibold tracking-tight text-white">
                {data.title}
              </h1>
              {"artistName" in data ? (
                <p className="max-w-xl text-sm text-zinc-400">
                  <ArtistCredits
                    artists={data.artists}
                    fallbackName={data.artistName}
                    fallbackId={data.artistId}
                    artistClassName="font-artist text-zinc-200"
                  />
                  {data.releaseYear ? ` · ${data.releaseYear}` : ""}
                </p>
              ) : (
                <p className="max-w-xl text-sm text-zinc-400">{subtitle}</p>
              )}
            </>
          )}

          <div className="flex flex-wrap items-center gap-2 pt-1">
            <button
              type="button"
              disabled={tracks.length === 0}
              onClick={() => {
                if (tracks.length > 0) {
                  void playTrackData(tracks[0], tracks);
                }
              }}
              className="inline-flex items-center gap-2 rounded-full bg-white px-5 py-2 text-sm font-medium text-zinc-950 transition hover:scale-[1.02] active:scale-[0.98] disabled:opacity-40"
            >
              <Play className="h-4 w-4 fill-zinc-950" />
              Play All
            </button>

            {kind === "album" && (
              <button
                type="button"
                onClick={() => void handleToggleSaveAlbum()}
                className={`inline-flex items-center gap-1.5 rounded-full border px-4 py-2 text-xs font-medium transition ${
                  albumSaved
                    ? "border-sky-500/40 bg-sky-500/15 text-sky-300"
                    : "border-white/15 bg-white/[0.04] text-zinc-200 hover:bg-white/10"
                }`}
              >
                <Bookmark className={`h-3.5 w-3.5 ${albumSaved ? "fill-sky-300" : ""}`} />
                {albumSaved ? "Saved" : "Save Album"}
              </button>
            )}

            {isUserPlaylist && !editing && (
              <>
                <button
                  type="button"
                  onClick={() => {
                    setEditTitle(data.title);
                    setEditDesc(subtitle);
                    setEditing(true);
                  }}
                  className="inline-flex items-center gap-1.5 rounded-full border border-white/15 bg-white/[0.04] px-4 py-2 text-xs font-medium text-zinc-200 transition hover:bg-white/10"
                >
                  <Pencil className="h-3.5 w-3.5" />
                  Edit
                </button>
                <button
                  type="button"
                  onClick={() => void handleDeletePlaylist()}
                  className="inline-flex items-center gap-1.5 rounded-full border border-rose-500/30 bg-rose-500/10 px-4 py-2 text-xs font-medium text-rose-300 transition hover:bg-rose-500/20"
                >
                  <Trash2 className="h-3.5 w-3.5" />
                  Delete
                </button>
              </>
            )}
          </div>
        </div>
      </div>

      {tracks.length === 0 ? (
        <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-8 text-center text-sm text-zinc-500">
          {isUserPlaylist
            ? "This playlist is empty. Click the Add to Playlist icon on any track to add songs here."
            : "No tracks available."}
        </div>
      ) : (
        <div className="space-y-1">
          {tracks.map((track, idx) => (
            <TrackRow
              key={`${track.id}-${idx}`}
              track={track}
              index={idx}
              totalCount={tracks.length}
              isCurrent={state.currentTrack?.id === track.id}
              isPlaying={state.status === Status.StatusPlaying}
              canReorder={isUserPlaylist}
              onPlay={(t) => void playTrackData(t, tracks)}
              onToggleLike={() => void handleToggleLike(track)}
              onAddToQueue={() => void addTrackDataToQueue(track)}
              onMoveUp={
                isUserPlaylist && idx > 0
                  ? () => void handleReorderTrack(idx, idx - 1)
                  : undefined
              }
              onMoveDown={
                isUserPlaylist && idx < tracks.length - 1
                  ? () => void handleReorderTrack(idx, idx + 1)
                  : undefined
              }
              onRemove={
                isUserPlaylist
                  ? () => void handleRemoveTrack(idx)
                  : undefined
              }
              onDragReorder={
                isUserPlaylist
                  ? (from, to) => void handleReorderTrack(from, to)
                  : undefined
              }
            />
          ))}
        </div>
      )}
    </div>
  );
}
