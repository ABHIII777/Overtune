import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ArrowLeft,
  Bookmark,
  Check,
  Disc3,
  Pencil,
  Play,
  Shuffle,
  Trash2,
} from "lucide-react";
import {
  overtuneClient,
  type Album,
  type Playlist,
  type Track,
} from "../services/overtuneClient";
import { highResArtwork } from "../utils/format";
import { useUIStore } from "../stores/uiStore";
import { usePlayback } from "../hooks/usePlayback";
import { TrackRow } from "../components/ui/TrackRow";
import { ArtistCredits } from "../components/ui/ArtistCredits";
import { AmbientHeroBackdrop } from "../components/ui/AmbientHeroBackdrop";
import { Status } from "../../bindings/overtune/internal/playback/models";

interface CollectionPageProps {
  kind: "album" | "playlist";
  id: string;
}

export function CollectionPage({ kind, id }: CollectionPageProps) {
  const navigate = useUIStore((s) => s.navigate);
  const goBack = useUIStore((s) => s.goBack);
  const { state, playTrackData, addTrackDataToQueue } = usePlayback();
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [editTitle, setEditTitle] = useState("");
  const [editDesc, setEditDesc] = useState("");
  const [confirmDelete, setConfirmDelete] = useState(false);

  const { data, isLoading } = useQuery<Album | Playlist>({
    queryKey: ["catalog", kind, id],
    queryFn: async (): Promise<Album | Playlist> =>
      kind === "album"
        ? overtuneClient.getAlbum(id)
        : overtuneClient.getPlaylist(id),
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
    (id.startsWith("pl-") ||
      (userPlaylistsRaw ?? []).some((p) => p.id === id));

  const handleToggleSaveAlbum = async () => {
    if (kind !== "album" || !data) return;
    await overtuneClient.toggleSaveAlbum(data as Album);
    await queryClient.invalidateQueries({
      queryKey: ["library", "album-saved", id],
    });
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
    await queryClient.invalidateQueries({
      queryKey: ["catalog", "playlist", id],
    });
    await queryClient.invalidateQueries({ queryKey: ["library", "playlists"] });
  };

  const handleRemoveTrack = async (position: number) => {
    if (!isUserPlaylist) return;
    await overtuneClient.removeTrackFromPlaylist(id, position);
    await queryClient.invalidateQueries({
      queryKey: ["catalog", "playlist", id],
    });
    await queryClient.invalidateQueries({ queryKey: ["library", "playlists"] });
  };

  const handleSaveEdit = async (e: React.FormEvent) => {
    e.preventDefault();
    const title = editTitle.trim();
    if (!title) return;
    await overtuneClient.renamePlaylist(id, title, editDesc.trim());
    setEditing(false);
    await queryClient.invalidateQueries({
      queryKey: ["catalog", "playlist", id],
    });
    await queryClient.invalidateQueries({ queryKey: ["library", "playlists"] });
  };

  const handleDeletePlaylist = async () => {
    if (!isUserPlaylist) return;
    await overtuneClient.deletePlaylist(id);
    await queryClient.invalidateQueries({ queryKey: ["library", "playlists"] });
    navigate("playlists");
  };

  const handleShufflePlay = (tracks: Track[]) => {
    if (tracks.length === 0) return;
    const copy = [...tracks];
    for (let i = copy.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1));
      [copy[i], copy[j]] = [copy[j], copy[i]];
    }
    void playTrackData(copy[0], copy);
  };

  if (isLoading || !data) {
    return (
      <div className="w-full space-y-6 px-6 py-8 sm:px-10 lg:px-14">
        <div className="h-4 w-24 animate-pulse rounded bg-[#120F0E]" />
        <div className="flex flex-col gap-6 sm:flex-row sm:items-end">
          <div className="h-48 w-48 animate-pulse rounded-2xl bg-[#120F0E]" />
          <div className="space-y-3">
            <div className="h-9 w-64 animate-pulse rounded bg-[#120F0E]" />
            <div className="h-4 w-48 animate-pulse rounded bg-[#120F0E]" />
          </div>
        </div>
      </div>
    );
  }

  const tracks = data.tracks ?? [];
  const heroArt = highResArtwork(data.artworkUrl || tracks[0]?.artworkUrl);

  return (
    <div className="min-h-full w-full pb-28">
      {/* Cinematic Artwork-Driven Hero */}
      <section className="relative overflow-hidden px-6 pt-5 pb-10 sm:px-10 lg:px-14">
        <AmbientHeroBackdrop
          artworkUrl={heroArt}
          accentColor={data.accentColor}
        />

        <div className="relative z-10 space-y-6">
          <button
            type="button"
            onClick={() =>
              isUserPlaylist ? navigate("playlists") : goBack()
            }
            className="inline-flex items-center gap-1.5 text-xs font-medium text-[#A39891] transition hover:text-[#F5EDE7]"
          >
            <ArrowLeft className="h-3.5 w-3.5" />
            {isUserPlaylist ? "Back to Playlists" : "Back"}
          </button>

          <div className="flex flex-col gap-7 sm:flex-row sm:items-end">
            <div className="h-48 w-48 shrink-0 overflow-hidden rounded-2xl bg-black/90 shadow-[0_24px_70px_-15px_rgba(0,0,0,0.85)] ring-1 ring-white/10 sm:h-56 sm:w-56">
              {heroArt ? (
                <img
                  src={heroArt}
                  alt={data.title}
                  className="h-full w-full object-contain"
                />
              ) : (
                <div className="flex h-full w-full items-center justify-center text-[#6F6661]">
                  <Disc3 className="h-14 w-14" />
                </div>
              )}
            </div>

            <div className="min-w-0 flex-1 space-y-3">
              <p className="text-[10.5px] font-semibold uppercase tracking-[0.26em] text-[#F0B994]">
                {isUserPlaylist ? "Your Playlist" : kind}
              </p>

              {editing ? (
                <form onSubmit={handleSaveEdit} className="space-y-2.5">
                  <input
                    type="text"
                    value={editTitle}
                    onChange={(e) => setEditTitle(e.target.value)}
                    aria-label="Playlist title"
                    className="w-full max-w-md rounded-xl border border-white/15 bg-[#120F0E]/90 px-3.5 py-2 text-xl font-semibold text-[#F5EDE7] outline-none focus:border-[#F0B994]/50"
                  />
                  <input
                    type="text"
                    value={editDesc}
                    onChange={(e) => setEditDesc(e.target.value)}
                    placeholder="Description..."
                    aria-label="Playlist description"
                    className="w-full max-w-md rounded-xl border border-white/10 bg-[#120F0E]/90 px-3.5 py-2 text-xs text-[#F5EDE7] outline-none focus:border-[#F0B994]/50"
                  />
                  <div className="flex gap-2">
                    <button
                      type="submit"
                      className="inline-flex items-center gap-1 rounded-full bg-[#F0B994] px-4 py-1.5 text-xs font-semibold text-[#1A120D] hover:bg-[#F7C9A6]"
                    >
                      <Check className="h-3.5 w-3.5" />
                      Save
                    </button>
                    <button
                      type="button"
                      onClick={() => setEditing(false)}
                      className="rounded-full border border-white/10 bg-white/[0.04] px-4 py-1.5 text-xs text-[#A39891] hover:text-[#F5EDE7]"
                    >
                      Cancel
                    </button>
                  </div>
                </form>
              ) : (
                <>
                  <h1
                    className={
                      kind === "album"
                        ? "m-hero-title max-w-[780px]"
                        : "font-display line-clamp-2 text-3xl font-medium tracking-tight text-[#F5EDE7] sm:text-5xl"
                    }
                  >
                    {data.title}
                  </h1>
                  {"artistName" in data ? (
                    <div className="space-y-1">
                      <div className="m-hero-artist block max-w-full">
                        <ArtistCredits
                          artists={data.artists}
                          fallbackName={data.artistName}
                          fallbackId={data.artistId}
                        />
                      </div>
                      <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm text-[#A39891]">
                        {data.releaseYear > 0 && (
                          <span className="font-mono-tech text-xs text-[#A39891]">
                            {data.releaseYear}
                          </span>
                        )}
                        <span className="font-mono-tech text-xs text-[#6F6661]">
                          {data.releaseYear > 0 ? "· " : ""}
                          {tracks.length}{" "}
                          {tracks.length === 1 ? "track" : "tracks"}
                        </span>
                      </div>
                    </div>
                  ) : (
                    <div className="space-y-1">
                      {data.description && (
                        <p className="max-w-2xl text-sm text-[#A39891]">
                          {data.description}
                        </p>
                      )}
                      <p className="font-mono-tech text-xs text-[#6F6661]">
                        {tracks.length} {tracks.length === 1 ? "track" : "tracks"}
                      </p>
                    </div>
                  )}
                </>
              )}

              <div className="flex flex-wrap items-center gap-2.5 pt-1">
                <button
                  type="button"
                  disabled={tracks.length === 0}
                  onClick={() => void playTrackData(tracks[0], tracks)}
                  className="inline-flex items-center gap-2 rounded-full bg-[#F0B994] px-5 py-2 text-xs font-semibold text-[#1A120D] transition hover:bg-[#F7C9A6] disabled:opacity-40"
                >
                  <Play className="h-3.5 w-3.5 fill-current" />
                  Play
                </button>

                <button
                  type="button"
                  disabled={tracks.length === 0}
                  onClick={() => handleShufflePlay(tracks)}
                  className="inline-flex items-center gap-1.5 rounded-full border border-white/[0.12] bg-white/[0.04] px-4 py-2 text-xs font-medium text-[#F5EDE7] transition hover:bg-white/[0.08] disabled:opacity-40"
                >
                  <Shuffle className="h-3.5 w-3.5" />
                  Shuffle
                </button>

                {kind === "album" && (
                  <button
                    type="button"
                    onClick={() => void handleToggleSaveAlbum()}
                    aria-pressed={albumSaved}
                    className={`inline-flex items-center gap-1.5 rounded-full border px-4 py-2 text-xs font-medium transition ${
                      albumSaved
                        ? "border-[#F0B994]/45 bg-[#F0B994]/15 text-[#F0B994]"
                        : "border-white/[0.12] bg-white/[0.04] text-[#F5EDE7] hover:bg-white/[0.08]"
                    }`}
                  >
                    {albumSaved ? (
                      <>
                        <Check className="h-3.5 w-3.5" />
                        Saved
                      </>
                    ) : (
                      <>
                        <Bookmark className="h-3.5 w-3.5" />
                        Save Album
                      </>
                    )}
                  </button>
                )}

                {isUserPlaylist && !editing && (
                  <>
                    <button
                      type="button"
                      onClick={() => {
                        setEditTitle(data.title);
                        setEditDesc(
                          "description" in data ? data.description : ""
                        );
                        setEditing(true);
                      }}
                      className="inline-flex items-center gap-1.5 rounded-full border border-white/[0.12] bg-white/[0.04] px-4 py-2 text-xs font-medium text-[#F5EDE7] transition hover:bg-white/[0.08]"
                    >
                      <Pencil className="h-3.5 w-3.5" />
                      Edit
                    </button>

                    {confirmDelete ? (
                      <div className="inline-flex items-center gap-1.5">
                        <button
                          type="button"
                          onClick={() => void handleDeletePlaylist()}
                          className="rounded-full border border-rose-500/40 bg-rose-500/20 px-4 py-2 text-xs font-medium text-rose-200 transition hover:bg-rose-500/30"
                        >
                          Confirm Delete
                        </button>
                        <button
                          type="button"
                          onClick={() => setConfirmDelete(false)}
                          className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-2 text-xs text-[#A39891] hover:text-[#F5EDE7]"
                        >
                          Cancel
                        </button>
                      </div>
                    ) : (
                      <button
                        type="button"
                        onClick={() => setConfirmDelete(true)}
                        className="inline-flex items-center gap-1.5 rounded-full border border-rose-500/25 bg-rose-500/10 px-4 py-2 text-xs font-medium text-rose-300 transition hover:bg-rose-500/20"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                        Delete
                      </button>
                    )}
                  </>
                )}
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Track List */}
      <section className="px-6 pt-4 sm:px-10 lg:px-14">
        {tracks.length === 0 ? (
          <div className="rounded-2xl border border-white/[0.06] bg-[#120F0E] p-10 text-center text-sm text-[#A39891]">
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
      </section>
    </div>
  );
}
