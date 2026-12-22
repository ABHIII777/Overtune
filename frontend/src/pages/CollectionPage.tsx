import { useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, Play } from "lucide-react";
import { overtuneClient, type Album, type Playlist } from "../services/overtuneClient";
import { useUIStore } from "../stores/uiStore";
import { usePlayback } from "../hooks/usePlayback";
import { TrackRow } from "../components/ui/TrackRow";
import { Status } from "../../bindings/overtune/internal/playback/models";

interface CollectionPageProps {
  kind: "album" | "playlist";
  id: string;
}

export function CollectionPage({ kind, id }: CollectionPageProps) {
  const navigate = useUIStore((s) => s.navigate);
  const { state, playTrack, addToQueue } = usePlayback();
  const queryClient = useQueryClient();

  const { data, isLoading } = useQuery<Album | Playlist>({
    queryKey: ["catalog", kind, id],
    queryFn: async (): Promise<Album | Playlist> =>
      kind === "album" ? overtuneClient.getAlbum(id) : overtuneClient.getPlaylist(id),
  });

  const handleToggleLike = async (trackId: string) => {
    await overtuneClient.toggleLike(trackId);
    await queryClient.invalidateQueries({ queryKey: ["catalog"] });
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
        onClick={() => navigate("home")}
        className="inline-flex items-center gap-1.5 text-xs font-medium text-zinc-400 transition hover:text-white"
      >
        <ArrowLeft className="h-3.5 w-3.5" />
        Back to Home
      </button>

      <div className="flex flex-col gap-6 sm:flex-row sm:items-end">
        <img
          src={data.artworkUrl}
          alt={data.title}
          className="h-44 w-44 shrink-0 rounded-xl object-cover shadow-2xl ring-1 ring-white/10"
        />
        <div className="space-y-3">
          <p className="text-xs font-semibold uppercase tracking-widest text-sky-400">
            {kind}
          </p>
          <h1 className="text-3xl font-semibold tracking-tight text-white">
            {data.title}
          </h1>
          <p className="max-w-xl text-sm text-zinc-400">{subtitle}</p>
          <div className="pt-1">
            <button
              type="button"
              disabled={tracks.length === 0}
              onClick={() => {
                if (tracks.length > 0) {
                  void playTrack(
                    tracks[0].id,
                    tracks.map((t) => t.id),
                  );
                }
              }}
              className="inline-flex items-center gap-2 rounded-full bg-white px-5 py-2 text-sm font-medium text-zinc-950 transition hover:scale-[1.02] active:scale-[0.98] disabled:opacity-40"
            >
              <Play className="h-4 w-4 fill-zinc-950" />
              Play All
            </button>
          </div>
        </div>
      </div>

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
            onAddToQueue={(tid) => void addToQueue(tid)}
          />
        ))}
      </div>
    </div>
  );
}
