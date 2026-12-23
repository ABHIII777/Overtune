import { useEffect, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Disc3, Heart, ListPlus, Pause, Play } from "lucide-react";
import { overtuneClient, type Track } from "../services/overtuneClient";
import { usePlayback } from "../hooks/usePlayback";
import { useUIStore } from "../stores/uiStore";
import { formatDuration, highResArtwork } from "../utils/format";
import { Status } from "../../bindings/overtune/internal/playback/models";

const IDLE_BARS = [
  0.22, 0.38, 0.55, 0.3, 0.72, 0.45, 0.88, 0.62, 0.4, 0.78, 0.52, 0.34,
  0.65, 0.82, 0.48, 0.32, 0.58, 0.42, 0.28, 0.2,
];

export function HomePage() {
  const { state, playTrackData, togglePlayPause, addTrackDataToQueue } =
    usePlayback();
  const navigate = useUIStore((s) => s.navigate);
  const queryClient = useQueryClient();
  const [bands, setBands] = useState<number[]>(IDLE_BARS);

  const { data: home, isLoading } = useQuery({
    queryKey: ["catalog", "home"],
    queryFn: () => overtuneClient.getHome(),
  });

  useEffect(() => {
    return overtuneClient.subscribeAudioLevels((levels) => {
      if (levels.bands && levels.bands.length === 12) {
        const expanded = [
          ...levels.bands,
          ...levels.bands.slice(2, 10).reverse(),
        ].map((v) => Math.max(0.12, Math.min(1, v)));
        setBands(expanded);
      }
    });
  }, []);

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
      <div className="space-y-8 px-6 pt-2 pb-10">
        <div className="flex flex-col gap-6 lg:flex-row lg:items-center">
          <div className="h-56 w-56 shrink-0 animate-pulse rounded-xl bg-[#171717]" />
          <div className="flex-1 space-y-3">
            <div className="h-3 w-24 animate-pulse rounded bg-[#171717]" />
            <div className="h-10 w-64 animate-pulse rounded bg-[#171717]" />
            <div className="h-5 w-40 animate-pulse rounded bg-[#171717]" />
          </div>
        </div>
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5">
          {Array.from({ length: 5 }).map((_, i) => (
            <div
              key={i}
              className="aspect-[4/3] animate-pulse rounded-xl bg-[#171717]"
            />
          ))}
        </div>
      </div>
    );
  }

  const quickPicks = home.quickPicks ?? [];
  const featuredAlbums = home.featuredAlbums ?? [];
  const moodPlaylists = home.moodPlaylists ?? [];

  const heroTrack =
    state.currentTrack ??
    quickPicks[0] ??
    featuredAlbums[0]?.tracks?.[0] ??
    null;

  const isHeroPlaying =
    Boolean(heroTrack && state.currentTrack?.id === heroTrack.id) &&
    state.status === Status.StatusPlaying;

  const heroArt = heroTrack ? highResArtwork(heroTrack.artworkUrl) : "";

  const handleHeroPlay = () => {
    if (!heroTrack) return;
    if (state.currentTrack?.id === heroTrack.id) {
      void togglePlayPause();
    } else {
      playFromList(heroTrack, quickPicks.length > 0 ? quickPicks : [heroTrack]);
    }
  };

  return (
    <div className="space-y-9 px-6 pt-2 pb-10">
      {/* Featured / Now Playing Hero matching Midnight reference */}
      {heroTrack && (
        <section
          aria-label="Featured track"
          className="relative flex flex-col gap-7 overflow-hidden rounded-2xl py-3 lg:flex-row lg:items-center lg:gap-10"
        >
          {/* Left: Large Square Artwork */}
          <button
            type="button"
            onClick={() => navigate("now-playing")}
            className="group relative h-52 w-52 shrink-0 overflow-hidden rounded-xl bg-[#171717] shadow-[0_24px_60px_rgba(0,0,0,0.75)] ring-1 ring-white/[0.08] sm:h-56 sm:w-56"
          >
            {heroArt ? (
              <img
                src={heroArt}
                alt={heroTrack.albumTitle || heroTrack.title}
                className="h-full w-full object-cover transition-transform duration-500 group-hover:scale-[1.03]"
              />
            ) : (
              <div className="flex h-full w-full items-center justify-center text-[#686664]">
                <Disc3 className="h-14 w-14" />
              </div>
            )}
          </button>

          {/* Center: Editorial Serif Title, Artist Typography & Warm Actions */}
          <div className="relative z-10 min-w-0 flex-1 space-y-3">
            <p className="text-[10px] font-semibold uppercase tracking-[0.24em] text-[#E9B995]">
              {state.currentTrack?.id === heroTrack.id
                ? "Now Playing"
                : "Featured"}
            </p>

            <h1 className="font-display truncate text-4xl font-normal tracking-tight text-[#F2E9DF] sm:text-5xl">
              {heroTrack.title}
            </h1>

            <div className="flex flex-wrap items-center gap-x-2.5 gap-y-1">
              {heroTrack.artistId ? (
                <button
                  type="button"
                  onClick={() => navigate("artist", heroTrack.artistId)}
                  className="font-artist truncate text-xl text-[#F2E9DF]/85 transition hover:text-[#E9B995]"
                >
                  {heroTrack.artistName}
                </button>
              ) : (
                <span className="font-artist truncate text-xl text-[#F2E9DF]/85">
                  {heroTrack.artistName}
                </span>
              )}
            </div>

            <div className="flex flex-wrap items-center gap-2 text-xs text-[#92908D]">
              <Heart
                className={`h-3 w-3 ${
                  heroTrack.isLiked
                    ? "fill-[#E9B995] text-[#E9B995]"
                    : "text-[#686664]"
                }`}
              />
              {heroTrack.albumTitle && (
                <>
                  <span>{heroTrack.albumTitle}</span>
                  <span aria-hidden="true" className="text-[#686664]">
                    ·
                  </span>
                </>
              )}
              {heroTrack.durationMs > 0 && (
                <span className="tabular-nums">
                  {formatDuration(heroTrack.durationMs)}
                </span>
              )}
            </div>

            <div className="flex items-center gap-3 pt-2">
              <button
                type="button"
                onClick={handleHeroPlay}
                aria-label={
                  isHeroPlaying
                    ? `Pause ${heroTrack.title}`
                    : `Play ${heroTrack.title}`
                }
                className="inline-flex items-center gap-2 rounded-full bg-[#E9B995] px-6 py-2.5 text-xs font-semibold text-[#090909] shadow-lg transition hover:bg-[#f0c7a8] active:scale-[0.98]"
              >
                {isHeroPlaying ? (
                  <Pause className="h-3.5 w-3.5 fill-[#090909]" />
                ) : (
                  <Play className="h-3.5 w-3.5 fill-[#090909]" />
                )}
                <span>{isHeroPlaying ? "Pause" : "Play"}</span>
              </button>

              <button
                type="button"
                onClick={() => void handleToggleLike(heroTrack)}
                aria-label={
                  heroTrack.isLiked ? "Unlike featured track" : "Like featured track"
                }
                className={`flex h-9 w-9 items-center justify-center rounded-full border transition ${
                  heroTrack.isLiked
                    ? "border-[#E9B995]/45 bg-[#E9B995]/10 text-[#E9B995]"
                    : "border-white/[0.12] text-[#92908D] hover:border-white/25 hover:text-[#F2E9DF]"
                }`}
              >
                <Heart
                  className={`h-4 w-4 ${heroTrack.isLiked ? "fill-[#E9B995]" : ""}`}
                />
              </button>

              <button
                type="button"
                onClick={() => void addTrackDataToQueue(heroTrack)}
                aria-label="Add featured track to queue"
                title="Add to Queue"
                className="flex h-9 w-9 items-center justify-center rounded-full border border-white/[0.12] text-[#92908D] transition hover:border-white/25 hover:text-[#F2E9DF]"
              >
                <ListPlus className="h-4 w-4" />
              </button>
            </div>
          </div>

          {/* Right: Subtle Vinyl Silhouette + Warm Waveform Bars */}
          <div className="hidden xl:flex flex-col items-end justify-between self-stretch py-2 pr-2">
            <div
              aria-hidden="true"
              className={`relative h-36 w-36 rounded-full border border-white/[0.06] bg-[radial-gradient(circle_at_center,#1d1b19_0%,#11100f_35%,#171614_55%,#0b0b0b_100%)] shadow-2xl ${
                isHeroPlaying ? "animate-vinyl-spin" : ""
              }`}
            >
              <div className="absolute inset-4 rounded-full border border-white/[0.04]" />
              <div className="absolute inset-8 rounded-full border border-white/[0.04]" />
              <div className="absolute top-1/2 left-1/2 h-9 w-9 -translate-x-1/2 -translate-y-1/2 rounded-full border border-[#E9B995]/25 bg-[#171513]" />
              <div className="absolute top-1/2 left-1/2 h-2 w-2 -translate-x-1/2 -translate-y-1/2 rounded-full bg-[#090909]" />
            </div>

            <div
              aria-hidden="true"
              className="mt-4 flex h-7 items-end gap-[3px]"
            >
              {bands.map((val, idx) => (
                <span
                  key={idx}
                  className="w-[2.5px] rounded-full bg-[#E9B995]/85 transition-all duration-100"
                  style={{ height: `${Math.max(4, Math.round(val * 26))}px` }}
                />
              ))}
            </div>
          </div>
        </section>
      )}

      {/* Made for you — Compact Horizontal Artwork Playlist Cards */}
      {moodPlaylists.length > 0 && (
        <section>
          <div className="mb-3.5 flex items-center justify-between">
            <h2 className="text-[15px] font-semibold text-[#F2E9DF]">
              Made for you
            </h2>
            <button
              type="button"
              onClick={() => navigate("explore")}
              className="text-xs text-[#92908D] transition hover:text-[#E9B995]"
            >
              See all
            </button>
          </div>

          <div className="grid grid-cols-2 gap-3.5 sm:grid-cols-3 lg:grid-cols-5">
            {moodPlaylists.slice(0, 5).map((playlist) => {
              const art = highResArtwork(playlist.artworkUrl);
              return (
                <div
                  key={playlist.id}
                  onClick={() => navigate("playlist", playlist.id)}
                  role="button"
                  tabIndex={0}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" || e.key === " ") {
                      e.preventDefault();
                      navigate("playlist", playlist.id);
                    }
                  }}
                  className="group relative aspect-[5/4] cursor-pointer overflow-hidden rounded-xl bg-[#171717] ring-1 ring-white/[0.07] transition hover:ring-[#E9B995]/35"
                >
                  {art ? (
                    <img
                      src={art}
                      alt={playlist.title}
                      className="h-full w-full object-cover transition-transform duration-500 group-hover:scale-105"
                    />
                  ) : (
                    <div className="flex h-full w-full items-center justify-center text-[#686664]">
                      <Disc3 className="h-8 w-8" />
                    </div>
                  )}
                  <div className="absolute inset-0 bg-gradient-to-t from-black/90 via-black/35 to-transparent" />
                  <div className="absolute right-3 bottom-3 left-3 flex items-end justify-between gap-2">
                    <div className="min-w-0">
                      <p className="truncate text-xs font-semibold text-[#F2E9DF]">
                        {playlist.title}
                      </p>
                      {playlist.description && (
                        <p className="mt-0.5 line-clamp-1 text-[11px] text-[#92908D]">
                          {playlist.description}
                        </p>
                      )}
                    </div>
                    <button
                      type="button"
                      aria-label={`Play ${playlist.title}`}
                      onClick={(e) => {
                        e.stopPropagation();
                        const tracks = playlist.tracks ?? [];
                        if (tracks.length > 0) {
                          playFromList(tracks[0], tracks);
                        } else {
                          navigate("playlist", playlist.id);
                        }
                      }}
                      className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-[#F2E9DF] text-[#090909] shadow-md transition hover:scale-105 hover:bg-[#E9B995]"
                    >
                      <Play className="ml-0.5 h-3 w-3 fill-[#090909]" />
                    </button>
                  </div>
                </div>
              );
            })}
          </div>
        </section>
      )}

      {/* Lower Two-Column Dashboard: Featured Albums + Popular Tracks */}
      <div className="grid grid-cols-1 gap-8 xl:grid-cols-12">
        {/* Left: Featured Albums */}
        <section className="xl:col-span-7">
          <div className="mb-3.5 flex items-center justify-between">
            <h2 className="text-[15px] font-semibold text-[#F2E9DF]">
              Featured Albums
            </h2>
            <button
              type="button"
              onClick={() => navigate("albums")}
              className="text-xs text-[#92908D] transition hover:text-[#E9B995]"
            >
              See all
            </button>
          </div>

          <div className="grid grid-cols-2 gap-3.5 sm:grid-cols-3 md:grid-cols-4">
            {featuredAlbums.slice(0, 8).map((album) => {
              const art = highResArtwork(album.artworkUrl);
              return (
                <div
                  key={album.id}
                  onClick={() => navigate("album", album.id)}
                  role="button"
                  tabIndex={0}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" || e.key === " ") {
                      e.preventDefault();
                      navigate("album", album.id);
                    }
                  }}
                  className="group cursor-pointer rounded-xl bg-[#121212] p-2.5 ring-1 ring-white/[0.05] transition hover:bg-[#191919] hover:ring-white/[0.1]"
                >
                  <div className="relative aspect-square overflow-hidden rounded-lg bg-[#171717]">
                    {art ? (
                      <img
                        src={art}
                        alt={album.title}
                        className="h-full w-full object-cover transition-transform duration-300 group-hover:scale-[1.03]"
                      />
                    ) : (
                      <div className="flex h-full w-full items-center justify-center text-[#686664]">
                        <Disc3 className="h-8 w-8" />
                      </div>
                    )}
                    <button
                      type="button"
                      aria-label={`Play ${album.title}`}
                      onClick={(e) => {
                        e.stopPropagation();
                        const tracks = album.tracks ?? [];
                        if (tracks.length > 0) {
                          playFromList(tracks[0], tracks);
                        }
                      }}
                      className="absolute right-2 bottom-2 flex h-8 w-8 translate-y-1 items-center justify-center rounded-full bg-[#E9B995] text-[#090909] opacity-0 shadow-lg transition group-hover:translate-y-0 group-hover:opacity-100"
                    >
                      <Play className="ml-0.5 h-3.5 w-3.5 fill-[#090909]" />
                    </button>
                  </div>
                  <p className="mt-2 truncate text-xs font-medium text-[#F2E9DF]">
                    {album.title}
                  </p>
                  <p className="font-artist mt-0.5 truncate text-[11px] text-[#92908D]">
                    {album.artistName}
                  </p>
                </div>
              );
            })}
          </div>
        </section>

        {/* Right: Popular Tracks */}
        <section className="xl:col-span-5">
          <div className="mb-3.5 flex items-center justify-between">
            <h2 className="text-[15px] font-semibold text-[#F2E9DF]">
              Popular tracks
            </h2>
            <button
              type="button"
              onClick={() => navigate("explore")}
              className="text-xs text-[#92908D] transition hover:text-[#E9B995]"
            >
              See all
            </button>
          </div>

          <div className="space-y-1">
            {quickPicks.slice(0, 6).map((track, idx) => {
              const isCurrent = state.currentTrack?.id === track.id;
              const art = highResArtwork(track.artworkUrl);
              return (
                <div
                  key={track.id}
                  className={`group flex items-center gap-3 rounded-lg px-2.5 py-2 transition ${
                    isCurrent
                      ? "bg-[#201A15]"
                      : "hover:bg-[#171717]"
                  }`}
                >
                  <span
                    className={`w-5 shrink-0 text-center text-[11px] font-medium tabular-nums ${
                      isCurrent ? "text-[#E9B995]" : "text-[#686664]"
                    }`}
                  >
                    {String(idx + 1).padStart(2, "0")}
                  </span>

                  <button
                    type="button"
                    aria-label={`Play ${track.title}`}
                    onClick={() => playFromList(track, quickPicks)}
                    className="relative h-10 w-10 shrink-0 overflow-hidden rounded-md bg-[#171717]"
                  >
                    {art ? (
                      <img
                        src={art}
                        alt={track.albumTitle || track.title}
                        className="h-full w-full object-cover"
                      />
                    ) : (
                      <div className="flex h-full w-full items-center justify-center text-[#686664]">
                        <Disc3 className="h-4 w-4" />
                      </div>
                    )}
                    <span className="absolute inset-0 flex items-center justify-center bg-black/50 opacity-0 transition group-hover:opacity-100">
                      <Play className="h-3.5 w-3.5 fill-[#F2E9DF] text-[#F2E9DF]" />
                    </span>
                  </button>

                  <div className="min-w-0 flex-1">
                    <button
                      type="button"
                      onClick={() => playFromList(track, quickPicks)}
                      className={`block w-full truncate text-left text-[13px] font-medium ${
                        isCurrent ? "text-[#E9B995]" : "text-[#F2E9DF]"
                      }`}
                    >
                      {track.title}
                    </button>
                    <p className="font-artist truncate text-[11.5px] text-[#92908D]">
                      {track.artistName}
                    </p>
                  </div>

                  <span className="shrink-0 text-[11px] tabular-nums text-[#686664]">
                    {track.durationMs > 0
                      ? formatDuration(track.durationMs)
                      : "--:--"}
                  </span>

                  <button
                    type="button"
                    onClick={() => void handleToggleLike(track)}
                    aria-label={
                      track.isLiked
                        ? `Unlike ${track.title}`
                        : `Like ${track.title}`
                    }
                    className={`rounded-md p-1.5 transition ${
                      track.isLiked
                        ? "text-[#E9B995]"
                        : "text-[#686664] opacity-0 group-hover:opacity-100 hover:text-[#F2E9DF]"
                    }`}
                  >
                    <Heart
                      className={`h-3.5 w-3.5 ${
                        track.isLiked ? "fill-[#E9B995]" : ""
                      }`}
                    />
                  </button>
                </div>
              );
            })}
          </div>
        </section>
      </div>
    </div>
  );
}
