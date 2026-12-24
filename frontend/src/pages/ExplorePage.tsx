import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Compass } from "lucide-react";
import { overtuneClient, type Track } from "../services/overtuneClient";
import { usePlayback } from "../hooks/usePlayback";
import { useUIStore } from "../stores/uiStore";
import { TrackRow } from "../components/ui/TrackRow";
import { AlbumCard } from "../components/ui/AlbumCard";
import { ArtistCredits } from "../components/ui/ArtistCredits";
import { Status } from "../../bindings/overtune/internal/playback/models";

export function ExplorePage() {
  const { state, playTrackData, addTrackDataToQueue } = usePlayback();
  const navigate = useUIStore((s) => s.navigate);
  const queryClient = useQueryClient();

  const { data: explore, isLoading } = useQuery({
    queryKey: ["catalog", "explore"],
    queryFn: () => overtuneClient.getExplore(),
  });

  const handleToggleLike = async (track: Track) => {
    await overtuneClient.toggleLikeTrack(track);
    await queryClient.invalidateQueries({ queryKey: ["catalog"] });
    await queryClient.invalidateQueries({ queryKey: ["library"] });
  };

  const playFromList = (track: Track, list: Track[]) => {
    void playTrackData(track, list);
  };

  if (isLoading || !explore) {
    return (
      <div className="space-y-6 p-6">
        <div className="h-8 w-44 animate-pulse rounded-lg bg-white/[0.06]" />
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
          {Array.from({ length: 6 }).map((_, i) => (
            <div key={i} className="h-20 animate-pulse rounded-xl bg-white/[0.04]" />
          ))}
        </div>
      </div>
    );
  }

  const moods = explore.moods ?? [];
  const topTracks = explore.topTracks ?? [];
  const newReleases = explore.newReleases ?? [];

  return (
    <div className="space-y-10 p-6 pb-10">
      <header>
        <p className="inline-flex items-center gap-1.5 text-xs font-medium uppercase tracking-widest text-sky-400">
          <Compass className="h-3.5 w-3.5" />
          Explore
        </p>
        <h1 className="type-page-title mt-1">
          Moods, Genres & Charts
        </h1>
      </header>

      <section>
        <h2 className="mb-4 text-base font-semibold">Moods & Genres</h2>
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
          {moods.map((mood) => (
            <button
              key={mood.id}
              type="button"
              onClick={() => navigate("search")}
              className="group relative flex h-20 items-end overflow-hidden rounded-xl border border-white/[0.08] bg-[#141720]/90 p-3.5 text-left transition hover:border-white/20"
            >
              <span
                aria-hidden="true"
                className="absolute -top-6 -right-6 h-20 w-20 rounded-full opacity-25 blur-xl transition-opacity group-hover:opacity-45"
                style={{ backgroundColor: mood.accentColor }}
              />
              <span
                className="absolute inset-y-3 left-0 w-1 rounded-r-full"
                style={{ backgroundColor: mood.accentColor }}
              />
              <span className="relative text-sm font-medium text-zinc-100">
                {mood.title}
              </span>
            </button>
          ))}
        </div>
      </section>

      <section>
        <h2 className="mb-4 text-base font-semibold">New Releases</h2>
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
          {newReleases.map((album) => (
            <AlbumCard
              key={album.id}
              title={album.title}
              subtitle={`${album.artistName} · ${album.releaseYear}`}
              subtitleNode={
                <>
                  <ArtistCredits
                    artists={album.artists}
                    fallbackName={album.artistName}
                    fallbackId={album.artistId}
                    artistClassName="font-artist"
                  />
                  {album.releaseYear ? ` · ${album.releaseYear}` : ""}
                </>
              }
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
        <h2 className="mb-3 text-base font-semibold">Top Charts</h2>
        <div className="grid grid-cols-1 gap-1 lg:grid-cols-2">
          {topTracks.map((track, idx) => (
            <TrackRow
              key={track.id}
              track={track}
              index={idx}
              isCurrent={state.currentTrack?.id === track.id}
              isPlaying={state.status === Status.StatusPlaying}
              onPlay={(t) => playFromList(t, topTracks)}
              onToggleLike={() => void handleToggleLike(track)}
              onAddToQueue={() => void addTrackDataToQueue(track)}
            />
          ))}
        </div>
      </section>
    </div>
  );
}
