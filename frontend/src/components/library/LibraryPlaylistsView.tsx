import { useState } from "react";
import { Disc3, Play, Plus, Shuffle, Trash2 } from "lucide-react";
import type { Playlist } from "../../services/overtuneClient";
import { highResArtwork } from "../../utils/format";

interface LibraryPlaylistsViewProps {
  playlists: Playlist[];
  isLoading: boolean;
  onCreatePlaylist: (title: string, description: string) => Promise<void>;
  onOpenPlaylist: (id: string) => void;
  onPlayPlaylist: (id: string, shuffle?: boolean) => Promise<void>;
  onDeletePlaylist: (id: string) => Promise<void>;
}

export function LibraryPlaylistsView({
  playlists,
  isLoading,
  onCreatePlaylist,
  onOpenPlaylist,
  onPlayPlaylist,
  onDeletePlaylist,
}: LibraryPlaylistsViewProps) {
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [confirmDeleteId, setConfirmDeleteId] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = title.trim();
    if (!trimmed) return;
    await onCreatePlaylist(trimmed, description.trim() || "User playlist");
    setTitle("");
    setDescription("");
  };

  return (
    <div className="space-y-6">
      <form
        onSubmit={(e) => void handleSubmit(e)}
        className="flex flex-wrap items-center gap-2.5"
      >
        <input
          type="text"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          placeholder="New playlist name..."
          aria-label="New playlist name"
          className="w-56 rounded-full border border-white/[0.08] bg-[#120F0E] px-4 py-2 text-xs text-[#F5EDE7] placeholder-[#6F6661] outline-none focus:border-[#F0B994]/45"
        />
        <input
          type="text"
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          placeholder="Optional description..."
          aria-label="Playlist description"
          className="w-56 rounded-full border border-white/[0.08] bg-[#120F0E] px-4 py-2 text-xs text-[#F5EDE7] placeholder-[#6F6661] outline-none focus:border-[#F0B994]/45"
        />
        <button
          type="submit"
          className="inline-flex items-center gap-1.5 rounded-full bg-[#F0B994] px-4 py-2 text-xs font-semibold text-[#1A120D] transition hover:bg-[#F7C9A6]"
        >
          <Plus className="h-3.5 w-3.5" />
          Create Playlist
        </button>
      </form>

      {isLoading ? (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
          {Array.from({ length: 4 }).map((_, i) => (
            <div
              key={i}
              className="aspect-square animate-pulse rounded-xl bg-[#120F0E]"
            />
          ))}
        </div>
      ) : playlists.length === 0 ? (
        <div className="rounded-2xl border border-white/[0.06] bg-[#120F0E] p-10 text-center">
          <p className="font-editorial text-xl text-[#F5EDE7]">
            No playlists yet
          </p>
          <p className="mt-1 text-xs text-[#A39891]">
            Create your first playlist above to organize tracks into custom
            collections.
          </p>
        </div>
      ) : (
        <div className="grid grid-cols-2 gap-5 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
          {playlists.map((playlist) => {
            const art = highResArtwork(playlist.artworkUrl);
            const isConfirming = confirmDeleteId === playlist.id;

            return (
              <div
                key={playlist.id}
                className="group flex flex-col rounded-2xl border border-white/[0.06] bg-[#120F0E] p-3.5 transition duration-300 hover:-translate-y-0.5 hover:border-[#F0B994]/35 hover:bg-[#16110F]"
              >
                <div className="relative aspect-square w-full overflow-hidden rounded-lg bg-black">
                  <button
                    type="button"
                    onClick={() => onOpenPlaylist(playlist.id)}
                    className="block h-full w-full"
                  >
                    {art ? (
                      <img
                        src={art}
                        alt={playlist.title}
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
                      onClick={() => void onPlayPlaylist(playlist.id, true)}
                      aria-label={`Shuffle ${playlist.title}`}
                      title="Shuffle playlist"
                      className="flex h-8 w-8 items-center justify-center rounded-full border border-white/15 bg-black/80 text-[#F5EDE7] backdrop-blur transition hover:scale-105"
                    >
                      <Shuffle className="h-3.5 w-3.5" />
                    </button>
                    <button
                      type="button"
                      onClick={() => void onPlayPlaylist(playlist.id, false)}
                      aria-label={`Play ${playlist.title}`}
                      title="Play playlist"
                      className="flex h-8 w-8 items-center justify-center rounded-full bg-[#F0B994] text-[#1A120D] shadow-lg transition hover:scale-105 hover:bg-[#F7C9A6]"
                    >
                      <Play className="ml-0.5 h-3.5 w-3.5 fill-current" />
                    </button>
                  </div>
                </div>

                <div className="mt-3 flex items-start justify-between gap-2">
                  <button
                    type="button"
                    onClick={() => onOpenPlaylist(playlist.id)}
                    className="min-w-0 flex-1 text-left"
                  >
                    <p className="truncate text-[15px] font-semibold text-[#F5EDE7] group-hover:text-[#F0B994]">
                      {playlist.title}
                    </p>
                    <p className="font-mono-tech mt-0.5 truncate text-[11px] text-[#A39891]">
                      {playlist.trackCount}{" "}
                      {playlist.trackCount === 1 ? "track" : "tracks"}
                      {playlist.description ? ` · ${playlist.description}` : ""}
                    </p>
                  </button>

                  {isConfirming ? (
                    <div className="flex items-center gap-1">
                      <button
                        type="button"
                        onClick={() => {
                          setConfirmDeleteId(null);
                          void onDeletePlaylist(playlist.id);
                        }}
                        className="rounded bg-rose-500/20 px-2 py-0.5 text-[10px] font-medium text-rose-200 hover:bg-rose-500/35"
                      >
                        Delete
                      </button>
                      <button
                        type="button"
                        onClick={() => setConfirmDeleteId(null)}
                        className="rounded px-1.5 py-0.5 text-[10px] text-[#A39891] hover:text-[#F5EDE7]"
                      >
                        Cancel
                      </button>
                    </div>
                  ) : (
                    <button
                      type="button"
                      onClick={() => setConfirmDeleteId(playlist.id)}
                      aria-label={`Delete ${playlist.title}`}
                      className="rounded p-1 text-[#6F6661] opacity-0 transition group-hover:opacity-100 hover:text-rose-300"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
