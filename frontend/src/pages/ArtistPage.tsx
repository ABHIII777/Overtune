import { useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, Play, UserCheck, UserPlus } from "lucide-react";
import { overtuneClient, type Track } from "../services/overtuneClient";
import { highResArtwork } from "../utils/format";
import { useUIStore } from "../stores/uiStore";
import { usePlayback } from "../hooks/usePlayback";
import { TrackRow } from "../components/ui/TrackRow";
import { AlbumCard } from "../components/ui/AlbumCard";
import { Status } from "../../bindings/overtune/internal/playback/models";

interface ArtistPageProps {
  id: string;
}

export function ArtistPage({ id }: ArtistPageProps) {
  const navigate = useUIStore((s) => s.navigate);
  const { state, playTrackData, addTrackDataToQueue } = usePlayback();
  const queryClient = useQueryClient();

  const { data: artist, isLoading } = useQuery({
    queryKey: ["catalog", "artist", id],
    queryFn: () => overtuneClient.getArtist(id),
  });

  const { data: artistFollowed = false } = useQuery({
    queryKey: ["library", "artist-saved", id],
    queryFn: () => overtuneClient.isArtistSaved(id),
  });

  const handleToggleFollow = async () => {
    if (!artist) return;
    await overtuneClient.toggleFollowArtist(artist);
    await queryClient.invalidateQueries({ queryKey: ["library", "artist-saved", id] });
    await queryClient.invalidateQueries({ queryKey: ["library", "artists"] });
  };

  const handleToggleLike = async (track: Track) => {
    await overtuneClient.toggleLikeTrack(track);
    await queryClient.invalidateQueries({ queryKey: ["catalog"] });
    await queryClient.invalidateQueries({ queryKey: ["library"] });
  };

  if (isLoading || !artist) {
    return <div className="p-6 text-sm text-zinc-500">Loading artist...</div>;
  }

  const artistTracks = artist.topTracks ?? [];
  const artistAlbums = artist.albums ?? [];

  return (
    <div className="space-y-8 p-6 pb-10">
      <button
        type="button"
        onClick={() => navigate("home")}
        className="inline-flex items-center gap-1.5 text-xs font-medium text-zinc-400 transition hover:text-white"
      >
        <ArrowLeft className="h-3.5 w-3.5" />
        Back
      </button>

      <div className="flex flex-col gap-6 sm:flex-row sm:items-end">
        <img
          src={highResArtwork(artist.imageUrl)}
          alt={artist.name}
          className="h-36 w-36 shrink-0 rounded-full object-cover shadow-2xl ring-1 ring-white/15"
        />
        <div className="space-y-2.5">
          <p className="text-xs font-semibold uppercase tracking-widest text-sky-400">
            Artist · {artist.subscribers}
          </p>
          <h1 className="text-3xl font-semibold tracking-tight">{artist.name}</h1>
          <p className="max-w-2xl text-sm text-zinc-400">{artist.description}</p>
          <div className="flex flex-wrap items-center gap-2 pt-1">
            {artistTracks.length > 0 && (
              <button
                type="button"
                onClick={() => void playTrackData(artistTracks[0], artistTracks)}
                className="inline-flex items-center gap-2 rounded-full bg-white px-5 py-2 text-sm font-medium text-zinc-950 transition hover:scale-[1.02]"
              >
                <Play className="h-4 w-4 fill-zinc-950" />
                Play Top Tracks
              </button>
            )}
            <button
              type="button"
              onClick={() => void handleToggleFollow()}
              className={`inline-flex items-center gap-1.5 rounded-full border px-4 py-2 text-xs font-medium transition ${
                artistFollowed
                  ? "border-sky-500/40 bg-sky-500/15 text-sky-300"
                  : "border-white/15 bg-white/[0.04] text-zinc-200 hover:bg-white/10"
              }`}
            >
              {artistFollowed ? (
                <>
                  <UserCheck className="h-3.5 w-3.5" />
                  Following
                </>
              ) : (
                <>
                  <UserPlus className="h-3.5 w-3.5" />
                  Follow
                </>
              )}
            </button>
          </div>
        </div>
      </div>

      {artistTracks.length > 0 && (
        <section>
          <h2 className="mb-3 text-base font-semibold">Popular Tracks</h2>
          <div className="space-y-1">
            {artistTracks.map((track, idx) => (
              <TrackRow
                key={track.id}
                track={track}
                index={idx}
                isCurrent={state.currentTrack?.id === track.id}
                isPlaying={state.status === Status.StatusPlaying}
                onPlay={(t) => void playTrackData(t, artistTracks)}
                onToggleLike={() => void handleToggleLike(track)}
                onAddToQueue={() => void addTrackDataToQueue(track)}
              />
            ))}
          </div>
        </section>
      )}

      {artistAlbums.length > 0 && (
        <section>
          <h2 className="mb-4 text-base font-semibold">Albums & EPs</h2>
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4">
            {artistAlbums.map((album) => (
              <AlbumCard
                key={album.id}
                title={album.title}
                subtitle={`${album.releaseYear} · ${album.trackCount} tracks`}
                artworkUrl={album.artworkUrl}
                onOpen={() => navigate("album", album.id)}
              />
            ))}
          </div>
        </section>
      )}
    </div>
  );
}
