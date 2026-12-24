import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Check, Heart, ListPlus, Radio, Sparkles, X } from "lucide-react";
import { overtuneClient, type Track } from "../../../services/overtuneClient";
import { TransitionMode } from "../../../../bindings/overtune/internal/playback/models";
import { TRANSITION_LABELS } from "../../../utils/transition";

interface TrackActionsProps {
  track: Track;
  transition: TransitionMode;
  flowStatus?: string;
  onCycleTransition: () => void;
}

export function TrackActions({
  track,
  transition,
  flowStatus,
  onCycleTransition,
}: TrackActionsProps) {
  const queryClient = useQueryClient();
  const [playlistOpen, setPlaylistOpen] = useState(false);
  const [newName, setNewName] = useState("");
  const [addedId, setAddedId] = useState<string | null>(null);
  const [radioStatus, setRadioStatus] = useState<string | null>(null);

  const { data: playlistsRaw } = useQuery({
    queryKey: ["library", "playlists"],
    queryFn: () => overtuneClient.listUserPlaylists(),
    enabled: playlistOpen,
  });
  const playlists = playlistsRaw ?? [];

  const handleToggleLike = async () => {
    await overtuneClient.toggleLikeTrack(track);
    await queryClient.invalidateQueries({ queryKey: ["catalog"] });
    await queryClient.invalidateQueries({ queryKey: ["library"] });
  };

  const handleAddToPlaylist = async (playlistId: string) => {
    await overtuneClient.addTrackToPlaylist(playlistId, track);
    setAddedId(playlistId);
    await queryClient.invalidateQueries({ queryKey: ["library", "playlists"] });
    await queryClient.invalidateQueries({ queryKey: ["catalog", "playlist", playlistId] });
    setTimeout(() => {
      setAddedId(null);
      setPlaylistOpen(false);
    }, 450);
  };

  const handleCreateAndAdd = async (e: React.FormEvent) => {
    e.preventDefault();
    const title = newName.trim();
    if (!title) return;
    const created = await overtuneClient.createPlaylist(title, "User playlist");
    setNewName("");
    await handleAddToPlaylist(created.id);
  };

  const handleStartRadio = async () => {
    setRadioStatus("Starting radio...");
    try {
      await overtuneClient.startTrackRadio(track);
      setRadioStatus("Radio queue loaded");
    } catch (err) {
      setRadioStatus(`Radio unavailable: ${String(err)}`);
    }
  };

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center justify-center gap-2 lg:justify-start">
        <button
          type="button"
          onClick={() => void handleToggleLike()}
          aria-label={track.isLiked ? "Unlike track" : "Like track"}
          aria-pressed={track.isLiked}
          className={`inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-medium transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#E9B995] ${
            track.isLiked
              ? "border-[#E9B995]/45 bg-[#E9B995]/15 text-[#E9B995]"
              : "border-white/[0.1] bg-[#171717] text-[#F2E9DF]/80 hover:bg-[#202020]"
          }`}
        >
          <Heart className={`h-3.5 w-3.5 ${track.isLiked ? "fill-[#E9B995] text-[#E9B995]" : ""}`} />
          <span>{track.isLiked ? "Liked" : "Like"}</span>
        </button>

        <div className="relative">
          <button
            type="button"
            onClick={() => setPlaylistOpen((v) => !v)}
            aria-label="Add to playlist"
            className="inline-flex items-center gap-1.5 rounded-full border border-white/[0.1] bg-white/[0.04] px-3 py-1.5 text-xs font-medium text-[#F5EDE7]/80 transition hover:bg-white/[0.08] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#F0B994]"
          >
            <ListPlus className="h-3.5 w-3.5" />
            <span>Add to Playlist</span>
          </button>

          {playlistOpen && (
            <div className="absolute left-0 bottom-10 z-40 w-56 rounded-xl border border-white/[0.1] bg-[#151110] p-2 shadow-2xl">
              <div className="mb-1.5 flex items-center justify-between px-1.5">
                <span className="text-[11px] font-semibold uppercase tracking-wider text-[#A39891]">
                  Playlists
                </span>
                <button
                  type="button"
                  onClick={() => setPlaylistOpen(false)}
                  className="rounded p-0.5 text-[#6F6661] hover:text-[#F5EDE7]"
                >
                  <X className="h-3.5 w-3.5" />
                </button>
              </div>
              <div className="max-h-36 space-y-0.5 overflow-y-auto">
                {playlists.length === 0 ? (
                  <p className="px-2 py-1.5 text-xs text-[#6F6661]">No playlists yet</p>
                ) : (
                  playlists.map((pl) => (
                    <button
                      key={pl.id}
                      type="button"
                      onClick={() => void handleAddToPlaylist(pl.id)}
                      className="flex w-full items-center justify-between rounded-md px-2 py-1.5 text-left text-xs text-[#F5EDE7]/90 transition hover:bg-white/[0.06]"
                    >
                      <span className="truncate">{pl.title}</span>
                      {addedId === pl.id && <Check className="h-3.5 w-3.5 text-[#F0B994]" />}
                    </button>
                  ))
                )}
              </div>
              <form onSubmit={handleCreateAndAdd} className="mt-2 flex gap-1 border-t border-white/[0.08] pt-2">
                <input
                  type="text"
                  value={newName}
                  onChange={(e) => setNewName(e.target.value)}
                  placeholder="New playlist..."
                  className="min-w-0 flex-1 rounded-md border border-white/[0.1] bg-white/[0.04] px-2 py-1 text-xs text-[#F5EDE7] placeholder-[#6F6661] outline-none focus:border-[#F0B994]/50"
                />
                <button
                  type="submit"
                  className="rounded-md bg-[#F0B994] px-2 py-1 text-[11px] font-medium text-[#1A120D] hover:bg-[#F7C9A6]"
                >
                  Add
                </button>
              </form>
            </div>
          )}
        </div>

        {track.sourceType === "youtube" && (
          <button
            type="button"
            onClick={() => void handleStartRadio()}
            className="inline-flex items-center gap-1.5 rounded-full border border-white/[0.1] bg-white/[0.04] px-3 py-1.5 text-xs font-medium text-[#F5EDE7]/80 transition hover:bg-white/[0.08] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#F0B994]"
          >
            <Radio className="h-3.5 w-3.5 text-[#F0B994]" />
            <span>Start Radio</span>
          </button>
        )}

        <button
          type="button"
          onClick={onCycleTransition}
          title="Cycle transition mode (Flow / Crossfade / Gapless / Off)"
          aria-label={`Transition mode: ${TRANSITION_LABELS[transition] ?? transition}`}
          className={`inline-flex cursor-pointer items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-medium transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#F0B994] ${
            transition === TransitionMode.TransitionOff
              ? "border-white/[0.1] bg-white/[0.04] text-[#A39891] hover:bg-white/[0.08] hover:text-[#F5EDE7]"
              : "border-[#F0B994]/25 bg-[#F0B994]/10 text-[#F0B994] hover:bg-[#F0B994]/20"
          }`}
        >
          <Sparkles className="h-3.5 w-3.5" />
          <span>{TRANSITION_LABELS[transition] ?? transition}</span>
        </button>

        {track.bpm ? (
          <span className="font-mono-tech rounded-full border border-white/[0.08] bg-white/[0.03] px-2.5 py-1.5 text-[11px] text-[#A39891]">
            {track.bpm} BPM{track.musicalKey ? ` · ${track.musicalKey}` : ""}
          </span>
        ) : null}
      </div>

      {(radioStatus || flowStatus) && (
        <p className="text-center text-xs text-[#F0B994]/90 lg:text-left">
          {radioStatus || flowStatus}
        </p>
      )}
    </div>
  );
}
