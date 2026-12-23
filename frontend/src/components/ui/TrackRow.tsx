import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ArrowDown,
  ArrowUp,
  Check,
  GripVertical,
  Heart,
  ListPlus,
  Pause,
  Play,
  Plus,
  X,
} from "lucide-react";
import { overtuneClient, type Track } from "../../services/overtuneClient";
import { formatDuration, highResArtwork } from "../../utils/format";
import { openArtistPage } from "../../utils/artistNav";

interface TrackRowProps {
  track: Track;
  index?: number;
  totalCount?: number;
  isCurrent?: boolean;
  isPlaying?: boolean;
  canReorder?: boolean;
  onPlay: (track: Track) => void;
  onToggleLike: (trackId: string) => void;
  onAddToQueue?: (trackId: string) => void;
  onMoveUp?: () => void;
  onMoveDown?: () => void;
  onRemove?: () => void;
  onDragReorder?: (fromIndex: number, toIndex: number) => void;
}

export function TrackRow({
  track,
  index,
  totalCount,
  isCurrent = false,
  isPlaying = false,
  canReorder = false,
  onPlay,
  onToggleLike,
  onAddToQueue,
  onMoveUp,
  onMoveDown,
  onRemove,
  onDragReorder,
}: TrackRowProps) {
  const [menuOpen, setMenuOpen] = useState(false);
  const [newPlaylistName, setNewPlaylistName] = useState("");
  const [addedToId, setAddedToId] = useState<string | null>(null);
  const [dragOver, setDragOver] = useState(false);
  const queryClient = useQueryClient();

  const { data: playlistsRaw } = useQuery({
    queryKey: ["library", "playlists"],
    queryFn: () => overtuneClient.listUserPlaylists(),
    enabled: menuOpen,
  });
  const playlists = playlistsRaw ?? [];

  const handleAddToPlaylist = async (playlistId: string) => {
    await overtuneClient.addTrackToPlaylist(playlistId, track);
    setAddedToId(playlistId);
    await queryClient.invalidateQueries({ queryKey: ["library", "playlists"] });
    await queryClient.invalidateQueries({ queryKey: ["catalog", "playlist", playlistId] });
    setTimeout(() => {
      setAddedToId(null);
      setMenuOpen(false);
    }, 500);
  };

  const handleCreateAndAdd = async (e: React.FormEvent) => {
    e.preventDefault();
    const title = newPlaylistName.trim();
    if (!title) return;
    const created = await overtuneClient.createPlaylist(title, "User playlist");
    setNewPlaylistName("");
    await handleAddToPlaylist(created.id);
  };

  const isDraggable = canReorder && typeof index === "number" && Boolean(onDragReorder);

  return (
    <div
      draggable={isDraggable}
      onDragStart={(e) => {
        if (!isDraggable || typeof index !== "number") return;
        e.dataTransfer.effectAllowed = "move";
        e.dataTransfer.setData("text/plain", String(index));
      }}
      onDragOver={(e) => {
        if (!isDraggable) return;
        e.preventDefault();
        setDragOver(true);
      }}
      onDragLeave={() => setDragOver(false)}
      onDrop={(e) => {
        if (!isDraggable || typeof index !== "number" || !onDragReorder) return;
        e.preventDefault();
        setDragOver(false);
        const from = Number(e.dataTransfer.getData("text/plain"));
        if (!Number.isNaN(from) && from !== index) {
          onDragReorder(from, index);
        }
      }}
      className={`group relative flex items-center gap-3 rounded-lg px-3 py-2 transition-colors ${
        dragOver ? "ring-1 ring-sky-400/70 bg-sky-500/10" : ""
      } ${
        isCurrent
          ? "bg-white/[0.08] text-white"
          : "hover:bg-white/[0.04] text-zinc-200"
      }`}
    >
      {isDraggable && (
        <span
          title="Drag to reorder"
          className="cursor-grab text-zinc-600 opacity-0 transition group-hover:opacity-100 active:cursor-grabbing"
        >
          <GripVertical className="h-4 w-4" />
        </span>
      )}

      <button
        type="button"
        onClick={() => onPlay(track)}
        aria-label={`Play ${track.title}`}
        className="relative flex h-10 w-10 shrink-0 items-center justify-center overflow-hidden rounded-md bg-black"
      >
        <img
          src={highResArtwork(track.artworkUrl)}
          alt={track.albumTitle}
          className="h-full w-full object-contain"
        />
        <span
          className={`absolute inset-0 flex items-center justify-center bg-black/55 transition-opacity ${
            isCurrent ? "opacity-100" : "opacity-0 group-hover:opacity-100"
          }`}
        >
          {isCurrent && isPlaying ? (
            <Pause className="h-4 w-4 fill-white text-white" />
          ) : (
            <Play className="h-4 w-4 fill-white text-white ml-0.5" />
          )}
        </span>
      </button>

      {typeof index === "number" && (
        <span className="w-5 text-center text-xs tabular-nums text-zinc-500">
          {index + 1}
        </span>
      )}

      <div className="min-w-0 flex-1">
        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={() => onPlay(track)}
            className={`truncate text-left text-sm font-medium ${
              isCurrent ? "text-sky-400" : "text-zinc-100"
            }`}
          >
            {track.title}
          </button>
          {track.bpm ? (
            <span className="font-mono-tech hidden rounded bg-white/[0.05] px-1.5 py-0.5 text-[10px] text-zinc-400 sm:inline-block">
              {track.bpm} BPM
            </span>
          ) : null}
        </div>
        <p className="truncate text-xs text-zinc-400">
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              void openArtistPage(track.artistId, track.artistName);
            }}
            className="font-artist hover:text-[#E9B995] hover:underline"
          >
            {track.artistName}
          </button>
          {track.albumTitle ? ` · ${track.albumTitle}` : ""}
        </p>
      </div>

      <div className="flex items-center gap-1">
        {canReorder && onMoveUp && (
          <button
            type="button"
            disabled={index === 0}
            onClick={onMoveUp}
            aria-label={`Move ${track.title} up`}
            title="Move up"
            className="rounded-md p-1.5 text-zinc-500 opacity-0 transition hover:bg-white/10 hover:text-zinc-200 group-hover:opacity-100 disabled:opacity-20"
          >
            <ArrowUp className="h-3.5 w-3.5" />
          </button>
        )}
        {canReorder && onMoveDown && (
          <button
            type="button"
            disabled={typeof index === "number" && typeof totalCount === "number" && index >= totalCount - 1}
            onClick={onMoveDown}
            aria-label={`Move ${track.title} down`}
            title="Move down"
            className="rounded-md p-1.5 text-zinc-500 opacity-0 transition hover:bg-white/10 hover:text-zinc-200 group-hover:opacity-100 disabled:opacity-20"
          >
            <ArrowDown className="h-3.5 w-3.5" />
          </button>
        )}

        {onAddToQueue && (
          <button
            type="button"
            onClick={() => onAddToQueue(track.id)}
            aria-label={`Add ${track.title} to queue`}
            title="Add to queue"
            className="rounded-md p-1.5 text-zinc-500 opacity-0 transition hover:bg-white/10 hover:text-zinc-200 group-hover:opacity-100"
          >
            <Plus className="h-4 w-4" />
          </button>
        )}

        <div className="relative">
          <button
            type="button"
            onClick={() => setMenuOpen((v) => !v)}
            aria-label={`Add ${track.title} to playlist`}
            title="Add to playlist"
            className="rounded-md p-1.5 text-zinc-500 opacity-0 transition hover:bg-white/10 hover:text-zinc-200 group-hover:opacity-100"
          >
            <ListPlus className="h-4 w-4" />
          </button>

          {menuOpen && (
            <div className="absolute right-0 top-9 z-40 w-56 rounded-xl border border-white/10 bg-[#141720] p-2 shadow-2xl">
              <div className="mb-1.5 flex items-center justify-between px-1.5">
                <span className="text-[11px] font-semibold uppercase tracking-wider text-zinc-400">
                  Add to playlist
                </span>
                <button
                  type="button"
                  onClick={() => setMenuOpen(false)}
                  className="rounded p-0.5 text-zinc-500 hover:text-white"
                >
                  <X className="h-3.5 w-3.5" />
                </button>
              </div>
              <div className="max-h-40 space-y-0.5 overflow-y-auto">
                {playlists.length === 0 ? (
                  <p className="px-2 py-1.5 text-xs text-zinc-500">No playlists yet</p>
                ) : (
                  playlists.map((pl) => (
                    <button
                      key={pl.id}
                      type="button"
                      onClick={() => void handleAddToPlaylist(pl.id)}
                      className="flex w-full items-center justify-between rounded-md px-2 py-1.5 text-left text-xs text-zinc-200 transition hover:bg-white/10"
                    >
                      <span className="truncate">{pl.title}</span>
                      {addedToId === pl.id && <Check className="h-3.5 w-3.5 text-sky-400" />}
                    </button>
                  ))
                )}
              </div>
              <form onSubmit={handleCreateAndAdd} className="mt-2 flex gap-1 border-t border-white/10 pt-2">
                <input
                  type="text"
                  value={newPlaylistName}
                  onChange={(e) => setNewPlaylistName(e.target.value)}
                  placeholder="New playlist..."
                  className="min-w-0 flex-1 rounded-md border border-white/10 bg-white/[0.04] px-2 py-1 text-xs text-white placeholder-zinc-500 outline-none focus:border-sky-500/50"
                />
                <button
                  type="submit"
                  className="rounded-md bg-white px-2 py-1 text-[11px] font-medium text-zinc-950 hover:bg-zinc-200"
                >
                  Add
                </button>
              </form>
            </div>
          )}
        </div>

        <button
          type="button"
          onClick={() => onToggleLike(track.id)}
          aria-label={track.isLiked ? `Unlike ${track.title}` : `Like ${track.title}`}
          className={`rounded-md p-1.5 transition hover:bg-white/10 ${
            track.isLiked
              ? "text-rose-400 opacity-100"
              : "text-zinc-500 opacity-0 group-hover:opacity-100 hover:text-zinc-200"
          }`}
        >
          <Heart className={`h-4 w-4 ${track.isLiked ? "fill-rose-400" : ""}`} />
        </button>

        {onRemove && (
          <button
            type="button"
            onClick={onRemove}
            aria-label={`Remove ${track.title}`}
            title="Remove from playlist"
            className="rounded-md p-1.5 text-zinc-500 opacity-0 transition hover:bg-white/10 hover:text-rose-300 group-hover:opacity-100"
          >
            <X className="h-4 w-4" />
          </button>
        )}

        <span className="font-mono-tech w-11 text-right text-xs text-zinc-500">
          {formatDuration(track.durationMs)}
        </span>
      </div>
    </div>
  );
}
