import { useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, Disc3, Play, UserCheck, UserPlus } from "lucide-react";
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
  const goBack = useUIStore((s) => s.goBack);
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
    return (
      <div className="space-y-6 p-6">
        <div className="h-4 w-16 animate-pulse rounded bg-[#171717]" />
        <div className="flex items-end gap-6">
          <div className="h-40 w-40 animate-pulse rounded-xl bg-[#171717]" />
          <div className="space-y-3">
            <div className="h-8 w-48 animate-pulse rounded bg-[#171717]" />
            <div className="h-4 w-80 animate-pulse rounded bg-[#171717]" />
          </div>
        </div>
      </div>
    );
  }

  const artistTracks = artist.topTracks ?? [];
  const artistAlbums = artist.albums ?? [];
  const artistArt = highResArtwork(artist.imageUrl);

  return (
    <div className="space-y-8 p-6 pb-10">
      <button
        type="button"
        onClick={goBack}
        className="inline-flex items-center gap-1.5 text-xs font-medium text-[#92908D] transition hover:text-[#F2E9DF]"
      >
        <ArrowLeft className="h-3.5 w-3.5" />
        Back
      </button>

      <div className="flex flex-col gap-6 sm:flex-row sm:items-end">
        <div className="h-40 w-40 shrink-0 overflow-hidden rounded-xl bg-black shadow-2xl">
          {artistArt ? (
            <img
              src={artistArt}
              alt={artist.name}
              className="h-full w-full object-contain"
            />
          ) : (
            <div className="flex h-full w-full items-center justify-center text-[#686664]">
              <Disc3 className="h-12 w-12" />
            </div>
          )}
        </div>

        <div className="min-w-0 flex-1 space-y-2.5">
          <p className="text-[10px] font-semibold uppercase tracking-[0.22em] text-[#E9B995]">
            Artist{artist.subscribers ? ` · ${artist.subscribers}` : ""}
          </p>
          <h1 className="font-display font-artist text-4xl font-normal tracking-tight text-[#F2E9DF]">
            {artist.name}
          </h1>
          <p className="max-w-2xl text-sm leading-relaxed text-[#92908D]">
            {artist.description?.trim()
              ? artist.description
              : `${artist.name} discography and top releases on Overtune.`}
          </p>
          <div className="flex flex-wrap items-center gap-2.5 pt-1">
            {artistTracks.length > 0 && (
              <button
                type="button"
                onClick={() => void playTrackData(artistTracks[0], artistTracks)}
                className="inline-flex items-center gap-2 rounded-full bg-[#E9B995] px-5 py-2 text-xs font-semibold text-[#090909] transition hover:bg-[#f0c7a8]"
              >
                <Play className="h-3.5 w-3.5 fill-[#090909]" />
                Play Top Tracks
              </button>
            )}
            <button
              type="button"
              onClick={() => void handleToggleFollow()}
              className={`inline-flex items-center gap-1.5 rounded-full border px-4 py-2 text-xs font-medium transition ${
                artistFollowed
                  ? "border-[#E9B995]/45 bg-[#E9B995]/10 text-[#E9B995]"
                  : "border-white/[0.12] bg-[#171717] text-[#F2E9DF] hover:bg-[#202020]"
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

      {artistAlbums.length > 0 && (
        <section>
          <h2 className="mb-4 text-[15px] font-semibold text-[#F2E9DF]">
            Albums & Discography
          </h2>
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
            {artistAlbums.map((album) => (
              <AlbumCard
                key={album.id}
                title={album.title}
                subtitle={
                  album.releaseYear
                    ? `${album.releaseYear}${album.trackCount ? ` · ${album.trackCount} tracks` : ""}`
                    : album.trackCount
                      ? `${album.trackCount} tracks`
                      : "Album"
                }
                artworkUrl={album.artworkUrl}
                onOpen={() => navigate("album", album.id)}
              />
            ))}
          </div>
        </section>
      )}

      {artistTracks.length > 0 && (
        <section>
          <h2 className="mb-3 text-[15px] font-semibold text-[#F2E9DF]">
            Popular Tracks
          </h2>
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
    </div>
  );
}
