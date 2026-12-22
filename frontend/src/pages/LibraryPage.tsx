import { useQuery, useQueryClient } from "@tanstack/react-query";
import { overtuneClient } from "../services/overtuneClient";
import { usePlayback } from "../hooks/usePlayback";
import { TrackRow } from "../components/ui/TrackRow";
import { Status } from "../../bindings/overtune/internal/playback/models";

interface LibraryPageProps {
  likedOnly?: boolean;
}

export function LibraryPage({ likedOnly = false }: LibraryPageProps) {
  const { state, playTrack, addToQueue } = usePlayback();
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
  const tracks = likedOnly ? allTracks.filter((t) => t.isLiked) : allTracks;

  return (
    <div className="space-y-6 p-6 pb-10">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight text-white">
          {likedOnly ? "Liked Songs" : "Library"}
        </h1>
        <p className="mt-1 text-xs text-zinc-500">
          {tracks.length} {tracks.length === 1 ? "track" : "tracks"} · Persistent SQLite
          library arrives in Phase 5
        </p>
      </div>

      {isLoading ? (
        <p className="text-sm text-zinc-500">Loading tracks...</p>
      ) : tracks.length === 0 ? (
        <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-8 text-center text-sm text-zinc-500">
          No liked tracks yet. Click the heart icon on any track to add it here.
        </div>
      ) : (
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
      )}
    </div>
  );
}
