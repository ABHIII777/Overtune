import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ArrowLeft,
  Disc3,
  Play,
  Shuffle,
  UserCheck,
  UserPlus,
} from "lucide-react";
import {
  overtuneClient,
  type Album,
  type Track,
} from "../services/overtuneClient";
import { highResArtwork } from "../utils/format";
import { useUIStore } from "../stores/uiStore";
import { usePlayback } from "../hooks/usePlayback";
import { TrackRow } from "../components/ui/TrackRow";
import { AlbumCard } from "../components/ui/AlbumCard";
import { ArtistCredits } from "../components/ui/ArtistCredits";
import { AmbientHeroBackdrop } from "../components/ui/AmbientHeroBackdrop";
import { Status } from "../../bindings/overtune/internal/playback/models";

interface ArtistPageProps {
  id: string;
}

export function ArtistPage({ id }: ArtistPageProps) {
  const navigate = useUIStore((s) => s.navigate);
  const goBack = useUIStore((s) => s.goBack);
  const { state, playTrackData, addTrackDataToQueue } = usePlayback();
  const queryClient = useQueryClient();
  const [bioExpanded, setBioExpanded] = useState(false);

  const {
    data: artist,
    isLoading,
    isError,
    refetch,
  } = useQuery({
    queryKey: ["catalog", "artist", id],
    queryFn: () => overtuneClient.getArtist(id),
  });

  const { data: artistFollowed = false } = useQuery({
    queryKey: ["library", "artist-saved", id],
    queryFn: () => overtuneClient.isArtistSaved(id),
  });

  const { data: savedAlbums = [] } = useQuery({
    queryKey: ["library", "albums"],
    queryFn: () => overtuneClient.listSavedAlbums(),
  });
  const savedAlbumIds = new Set((savedAlbums ?? []).map((a) => a.id));

  const handleToggleFollow = async () => {
    if (!artist) return;
    await overtuneClient.toggleFollowArtist(artist);
    await queryClient.invalidateQueries({
      queryKey: ["library", "artist-saved", id],
    });
    await queryClient.invalidateQueries({ queryKey: ["library", "artists"] });
  };

  const handleToggleLike = async (track: Track) => {
    await overtuneClient.toggleLikeTrack(track);
    await queryClient.invalidateQueries({ queryKey: ["catalog"] });
    await queryClient.invalidateQueries({ queryKey: ["library"] });
  };

  const handleToggleSaveAlbum = async (album: Album) => {
    await overtuneClient.toggleSaveAlbum(album);
    await queryClient.invalidateQueries({ queryKey: ["library", "albums"] });
    await queryClient.invalidateQueries({
      queryKey: ["library", "album-saved", album.id],
    });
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

  if (isLoading) {
    return (
      <div className="w-full space-y-8 px-6 py-8 sm:px-10 lg:px-14">
        <div className="h-4 w-16 animate-pulse rounded bg-[#120F0E]" />
        <div className="flex flex-col gap-7 sm:flex-row sm:items-end">
          <div className="h-48 w-48 animate-pulse rounded-2xl bg-[#120F0E] sm:h-56 sm:w-56" />
          <div className="space-y-3">
            <div className="h-10 w-64 animate-pulse rounded bg-[#120F0E]" />
            <div className="h-4 w-80 animate-pulse rounded bg-[#120F0E]" />
          </div>
        </div>
      </div>
    );
  }

  if (isError || !artist) {
    return (
      <div className="w-full space-y-4 px-6 py-10 sm:px-10 lg:px-14">
        <button
          type="button"
          onClick={goBack}
          className="inline-flex items-center gap-1.5 text-xs font-medium text-[#A39891] transition hover:text-[#F5EDE7]"
        >
          <ArrowLeft className="h-3.5 w-3.5" />
          Back
        </button>
        <div className="rounded-2xl border border-white/[0.06] bg-[#120F0E] p-8 text-center">
          <p className="font-editorial text-xl text-[#F5EDE7]">
            Unable to load artist right now
          </p>
          <button
            type="button"
            onClick={() => void refetch()}
            className="mt-4 rounded-full bg-[#F0B994] px-5 py-2 text-xs font-semibold text-[#1A120D] hover:bg-[#F7C9A6]"
          >
            Retry
          </button>
        </div>
      </div>
    );
  }

  const artistTracks = artist.topTracks ?? [];
  const allReleases = artist.albums ?? [];
  const relatedArtists = artist.relatedArtists ?? [];
  const artistPlaylists = artist.playlists ?? [];
  const artistArt = highResArtwork(artist.imageUrl);
  const bio = artist.description?.trim() ?? "";

  const singlesAndEps = allReleases.filter(
    (a) => a.albumType === "Single" || a.albumType === "EP"
  );
  const fullAlbums = allReleases.filter(
    (a) => a.albumType !== "Single" && a.albumType !== "EP"
  );

  const renderReleaseGrid = (releases: Album[]) => (
    <div className="grid grid-cols-2 gap-5 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
      {releases.map((album) => {
        const metaParts = [
          album.releaseYear ? String(album.releaseYear) : "",
          album.albumType || (album.trackCount ? `${album.trackCount} tracks` : "Release"),
        ].filter(Boolean);
        return (
          <AlbumCard
            key={album.id}
            title={album.title}
            subtitle={metaParts.join(" · ")}
            subtitleNode={
              <span className="inline-flex flex-wrap items-center gap-1">
                {album.artists && album.artists.length > 0 && (
                  <>
                    <ArtistCredits
                      artists={album.artists}
                      fallbackName={album.artistName}
                      fallbackId={album.artistId}
                      artistClassName="font-artist"
                    />
                    {metaParts.length > 0 && <span>·</span>}
                  </>
                )}
                <span className="font-mono-tech">{metaParts.join(" · ")}</span>
              </span>
            }
            artworkUrl={album.artworkUrl}
            isSaved={savedAlbumIds.has(album.id)}
            onToggleSave={() => void handleToggleSaveAlbum(album)}
            onOpen={() => navigate("album", album.id)}
          />
        );
      })}
    </div>
  );

  return (
    <div className="min-h-full w-full pb-[var(--ot-player-clearance,124px)]">
      {/* Artist Hero */}
      <section className="relative overflow-hidden px-6 pt-3 pb-4 sm:px-10 lg:px-14">
        <AmbientHeroBackdrop artworkUrl={artistArt} />

        <div className="relative z-10 mx-auto max-w-[1440px] space-y-4">
          <button
            type="button"
            onClick={goBack}
            className="inline-flex items-center gap-1.5 text-xs font-medium text-[var(--text-secondary)] transition hover:text-[var(--text-primary)]"
          >
            <ArrowLeft className="h-3.5 w-3.5" />
            Back
          </button>

          <div className="ot-hero-stage flex flex-col gap-5 rounded-[var(--ot-radius-card)] p-5 sm:flex-row sm:items-center sm:gap-7 sm:p-6 lg:gap-8 lg:p-7">
            <div className="ot-artist-artwork h-36 w-36 shrink-0 overflow-hidden bg-black/80 sm:h-44 sm:w-44 lg:h-48 lg:w-48">
              {artistArt ? (
                <img
                  src={artistArt}
                  alt={artist.name}
                  className="h-full w-full object-contain"
                />
              ) : (
                <div className="flex h-full w-full items-center justify-center text-[var(--text-muted)]">
                  <Disc3 className="h-12 w-12" />
                </div>
              )}
            </div>

            <div className="min-w-0 flex-1 space-y-2.5">
              <p className="text-[11px] font-semibold uppercase tracking-[0.22em] text-[var(--accent-primary)]">
                Artist{artist.subscribers ? ` · ${artist.subscribers}` : ""}
              </p>

              <h1 className="ot-artist-title w-full max-w-full">
                {artist.name}
              </h1>

              {bio && (
                <div className="max-w-2xl space-y-1">
                  <p
                    className={`text-[13.5px] leading-relaxed text-[var(--text-secondary)] ${
                      bioExpanded ? "" : "line-clamp-2"
                    }`}
                  >
                    {bio}
                  </p>
                  {bio.length > 140 && (
                    <button
                      type="button"
                      onClick={() => setBioExpanded((v) => !v)}
                      className="text-xs font-medium text-[var(--accent-primary)] hover:underline"
                    >
                      {bioExpanded ? "Show less" : "Read more"}
                    </button>
                  )}
                </div>
              )}

              <div className="flex flex-wrap items-center gap-2.5 pt-1.5">
                {artistTracks.length > 0 && (
                  <>
                    <button
                      type="button"
                      onClick={() =>
                        void playTrackData(artistTracks[0], artistTracks)
                      }
                      className="inline-flex h-9 items-center gap-2 rounded-full bg-[var(--accent-primary)] px-5 text-xs font-semibold text-[var(--accent-foreground)] shadow-[0_8px_22px_rgba(240,185,148,0.18)] transition hover:bg-[var(--accent-strong)] active:scale-[0.98]"
                    >
                      <Play className="h-3.5 w-3.5 fill-current" />
                      Play Top Tracks
                    </button>
                    <button
                      type="button"
                      onClick={() => handleShufflePlay(artistTracks)}
                      className="ot-btn-surface inline-flex h-9 items-center gap-1.5 rounded-full px-4 text-xs font-medium text-[var(--text-primary)]"
                    >
                      <Shuffle className="h-3.5 w-3.5" />
                      Shuffle
                    </button>
                  </>
                )}

                <button
                  type="button"
                  onClick={() => void handleToggleFollow()}
                  aria-pressed={artistFollowed}
                  className={`inline-flex h-9 items-center gap-1.5 rounded-full border px-4 text-xs font-medium transition ${
                    artistFollowed
                      ? "border-[var(--accent-primary)]/45 bg-[var(--accent-primary)]/15 text-[var(--accent-primary)]"
                      : "ot-btn-surface text-[var(--text-primary)]"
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
        </div>
      </section>

      <div className="mx-auto max-w-[1440px] space-y-10 px-6 pt-3 sm:px-10 lg:px-14">
        {/* Popular Tracks */}
        {artistTracks.length > 0 && (
          <section aria-label="Popular Tracks" className="space-y-3.5">
            <h2 className="text-[21px] font-semibold tracking-[-0.015em] text-[var(--text-primary)]">
              Popular Tracks
            </h2>
            <div className="space-y-1">
              {artistTracks.map((track, idx) => (
                <TrackRow
                  key={track.id}
                  track={track}
                  index={idx}
                  totalCount={artistTracks.length}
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

        {/* Discography: Albums */}
        {fullAlbums.length > 0 && (
          <section aria-label="Albums" className="space-y-3.5">
            <h2 className="text-[21px] font-semibold tracking-[-0.015em] text-[var(--text-primary)]">
              Albums
            </h2>
            {renderReleaseGrid(fullAlbums)}
          </section>
        )}

        {/* Discography: Singles & EPs */}
        {singlesAndEps.length > 0 && (
          <section aria-label="Singles and EPs" className="space-y-3.5">
            <h2 className="text-[21px] font-semibold tracking-[-0.015em] text-[var(--text-primary)]">
              Singles &amp; EPs
            </h2>
            {renderReleaseGrid(singlesAndEps)}
          </section>
        )}

        {/* Related Artists */}
        {relatedArtists.length > 0 && (
          <section aria-label="Related Artists" className="space-y-3.5">
            <h2 className="text-[21px] font-semibold tracking-[-0.015em] text-[var(--text-primary)]">
              Related Artists
            </h2>
            <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">
              {relatedArtists.map((rel) => {
                const relArt = highResArtwork(rel.imageUrl);
                return (
                  <button
                    key={rel.id}
                    type="button"
                    onClick={() => navigate("artist", rel.id)}
                    className="ot-card group flex flex-col items-center rounded-[var(--ot-radius-card)] p-4 text-center transition duration-300 hover:-translate-y-0.5"
                  >
                    <div className="h-24 w-24 overflow-hidden rounded-full bg-black ring-1 ring-white/10">
                      {relArt ? (
                        <img
                          src={relArt}
                          alt={rel.name}
                          loading="lazy"
                          className="h-full w-full object-contain transition-transform duration-300 group-hover:scale-[1.03]"
                        />
                      ) : (
                        <div className="flex h-full w-full items-center justify-center text-[#6F6661]">
                          <Disc3 className="h-8 w-8" />
                        </div>
                      )}
                    </div>
                    <p className="font-artist mt-3 w-full truncate text-sm font-medium text-[#F5EDE7] group-hover:text-[#F0B994]">
                      {rel.name}
                    </p>
                    {rel.subscribers && (
                      <p className="mt-0.5 w-full truncate text-xs text-[#A39891]">
                        {rel.subscribers}
                      </p>
                    )}
                  </button>
                );
              })}
            </div>
          </section>
        )}

        {/* Featured Playlists */}
        {artistPlaylists.length > 0 && (
          <section aria-label="Featured Playlists" className="space-y-3.5">
            <h2 className="text-[21px] font-semibold tracking-[-0.015em] text-[var(--text-primary)]">
              Featured Playlists
            </h2>
            <div className="grid grid-cols-2 gap-5 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
              {artistPlaylists.map((pl) => (
                <AlbumCard
                  key={pl.id}
                  title={pl.title}
                  subtitle={pl.description || "Playlist"}
                  artworkUrl={pl.artworkUrl}
                  onOpen={() => navigate("playlist", pl.id)}
                />
              ))}
            </div>
          </section>
        )}
      </div>
    </div>
  );
}
