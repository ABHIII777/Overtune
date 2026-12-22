import { useQuery, useQueryClient } from "@tanstack/react-query";
import { overtuneClient, type Track } from "../services/overtuneClient";
import { usePlayback } from "../hooks/usePlayback";
import { useUIStore } from "../stores/uiStore";
import { TrackRow } from "../components/ui/TrackRow";
import { AlbumCard } from "../components/ui/AlbumCard";
import { Status } from "../../bindings/overtune/internal/playback/models";

export function HomePage() {
  const { state, playTrackData, addTrackDataToQueue } = usePlayback();
  const navigate = useUIStore((s) => s.navigate);
  const queryClient = useQueryClient();

  const { data: home, isLoading, isError, error } = useQuery({
    queryKey: ["catalog", "home"],
    queryFn: () => overtuneClient.getHome(),
  });

  const handleToggleLike = async (track: Track) => {
    await overtuneClient.toggleLikeTrack(track);
    await queryClient.invalidateQueries({ queryKey: ["catalog"] });
    await queryClient.invalidateQueries({ queryKey: ["library"] });
  };

  const playFromList = (track: Track, list: Track[]) => {
    void playTrackData(track, list);
  };

  if (isLoading || !home) {
    return (
      <div className="space-y-6 p-6">
        <div className="h-8 w-48 animate-pulse rounded-lg bg-white/[0.06]" />
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5">
          {Array.from({ length: 5 }).map((_, i) => (
            <div key={i} className="aspect-square animate-pulse rounded-xl bg-white/[0.04]" />
          ))}
        </div>
      </div>
    );
  }

  const quickPicks = home.quickPicks ?? [];
  const featuredAlbums = home.featuredAlbums ?? [];
  const moodPlaylists = home.moodPlaylists ?? [];
  const recentlyPlayed = home.recentlyPlayed ?? [];

  return (
    <div className="space-y-10 p-6 pb-10">
      <header className="flex items-end justify-between">
        <div>
          <p className="text-xs font-medium uppercase tracking-widest text-sky-400">
            Listen Now
          </p>
          <h1 className="mt-1 text-2xl font-semibold tracking-tight text-white">
            Good afternoon
          </h1>
        </div>
        <span className="rounded-full border border-white/[0.08] bg-white/[0.03] px-3 py-1 text-xs text-zinc-400">
          {isError ? `Streaming offline: ${String(error)}` : "YouTube Music + Local"}
        </span>
      </header>

      {recentlyPlayed.length > 0 && (
        <section>
          <h2 className="mb-3 text-base font-semibold text-zinc-100">Recently Played</h2>
          <div className="grid grid-cols-1 gap-1 lg:grid-cols-2">
            {recentlyPlayed.map((track) => (
              <TrackRow
                key={`recent-${track.id}`}
                track={track}
                isCurrent={state.currentTrack?.id === track.id}
                isPlaying={state.status === Status.StatusPlaying}
                onPlay={(t) => playFromList(t, recentlyPlayed)}
                onToggleLike={() => void handleToggleLike(track)}
                onAddToQueue={() => void addTrackDataToQueue(track)}
              />
            ))}
          </div>
        </section>
      )}

      <section>
        <div className="mb-3 flex items-center justify-between">
          <h2 className="text-base font-semibold text-zinc-100">Quick Picks</h2>
          <span className="text-xs text-zinc-500">Click any track to preview player state</span>
        </div>
        <div className="grid grid-cols-1 gap-1 lg:grid-cols-2">
          {quickPicks.map((track) => (
            <TrackRow
              key={track.id}
              track={track}
              isCurrent={state.currentTrack?.id === track.id}
              isPlaying={state.status === Status.StatusPlaying}
              onPlay={(t) => playFromList(t, quickPicks)}
              onToggleLike={() => void handleToggleLike(track)}
              onAddToQueue={() => void addTrackDataToQueue(track)}
            />
          ))}
        </div>
      </section>

      <section>
        <h2 className="mb-4 text-base font-semibold text-zinc-100">Featured Albums</h2>
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
          {featuredAlbums.map((album) => (
            <AlbumCard
              key={album.id}
              title={album.title}
              subtitle={`${album.artistName} · ${album.releaseYear}`}
              artworkUrl={album.artworkUrl}
              onOpen={() => navigate("album", album.id)}
              onPlay={() => {
                const tracks = album.tracks ?? [];
                if (tracks.length > 0) {
                  playFromList(tracks[0], tracks);
                }
              }}
            />
          ))}
        </div>
      </section>

      <section>
        <h2 className="mb-4 text-base font-semibold text-zinc-100">Flow Curated Playlists</h2>
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {moodPlaylists.map((playlist) => (
            <AlbumCard
              key={playlist.id}
              title={playlist.title}
              subtitle={playlist.description}
              artworkUrl={playlist.artworkUrl}
              onOpen={() => navigate("playlist", playlist.id)}
              onPlay={() => {
                const tracks = playlist.tracks ?? [];
                if (tracks.length > 0) {
                  playFromList(tracks[0], tracks);
                }
              }}
            />
          ))}
        </div>
      </section>
    </div>
  );
}
