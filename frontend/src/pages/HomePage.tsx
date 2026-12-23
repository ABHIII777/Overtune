import { useEffect, useRef, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Disc3,
  Heart,
  ListMusic,
  ListPlus,
  MessageSquareQuote,
  MoreHorizontal,
  Play,
} from "lucide-react";
import { overtuneClient, type Track } from "../services/overtuneClient";
import { usePlayback } from "../hooks/usePlayback";
import { useUIStore } from "../stores/uiStore";
import { formatDuration, highResArtwork } from "../utils/format";
import { Status } from "../../bindings/overtune/internal/playback/models";
import {
  CURATED_HERO_TRACK,
  CURATED_PLAYLISTS,
  CURATED_POPULAR_TRACKS,
  CURATED_RECENT_TRACKS,
  HERO_COPY,
  IMAGES,
  withCuratedFallback,
} from "../data/midnightCatalog";

/** Waveform silhouette under the vinyl arc: [left, width, height] in px. */
const WAVEFORM_BARS: Array<[number, number, number]> = [
  [0, 4, 8], [8, 4, 8], [15, 4, 19], [23, 4, 14], [30, 4, 29], [37, 4, 19],
  [45, 4, 10], [53, 4, 16], [61, 4, 18], [68, 4, 9], [75, 4, 8], [83, 4, 14],
  [90, 4, 23], [98, 3, 15], [105, 4, 9], [112, 5, 11], [120, 4, 17],
  [128, 3, 10], [135, 4, 8], [143, 3, 9], [150, 4, 6], [157, 5, 9],
  [165, 4, 12], [172, 5, 20], [179, 4, 13], [187, 4, 9], [194, 4, 18],
  [201, 4, 9], [208, 4, 14], [215, 4, 22], [222, 4, 14], [230, 4, 9],
  [237, 4, 17], [243, 4, 10], [250, 4, 10], [258, 3, 7],
];

/** Curated card copy line breaks so the five cards wrap like the reference. */
const CARD_TITLE_BREAKS: Record<string, string> = {
  "Acoustic Mornings": "Acoustic\nMornings",
  "Midnight Memories": "Midnight\nMemories",
  "Good Vibes": "Good\nVibes",
};

const CARD_DESC_BREAKS: Record<string, string> = {
  "Chill songs for city nights": "Chill songs for\ncity nights",
  "Songs that hit different": "Songs that\nhit different",
  "Soft, calm & beautiful": "Soft, calm &\nbeautiful",
  "Nostalgic tunes for the soul": "Nostalgic tunes\nfor the soul",
  "Feel good playlist": "Feel good\nplaylist",
};

const FALLBACK_HERO_META = {
  likes: "2.4M",
  genre: "Indie Pop",
  tagline: "Turn it up and let the night unfold.",
};

export function HomePage() {
  const {
    state,
    playTrackData,
    togglePlayPause,
    addTrackDataToQueue,
    playNextTrack,
  } = usePlayback();
  const navigate = useUIStore((s) => s.navigate);
  const queryClient = useQueryClient();
  const [moreOpen, setMoreOpen] = useState(false);
  const moreRef = useRef<HTMLDivElement | null>(null);

  const { data: home, isLoading } = useQuery({
    queryKey: ["catalog", "home"],
    queryFn: () => overtuneClient.getHome(),
  });

  useEffect(() => {
    if (!moreOpen) return;
    const onPointerDown = (event: MouseEvent) => {
      if (moreRef.current && !moreRef.current.contains(event.target as Node)) {
        setMoreOpen(false);
      }
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setMoreOpen(false);
    };
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [moreOpen]);

  const handleToggleLike = async (track: Track) => {
    await overtuneClient.toggleLikeTrack(track);
    await queryClient.invalidateQueries({ queryKey: ["catalog"] });
    await queryClient.invalidateQueries({ queryKey: ["library"] });
    await queryClient.invalidateQueries({ queryKey: ["playback"] });
  };

  const playFromList = (track: Track, list: Track[]) => {
    void playTrackData(track, list);
  };

  if (isLoading || !home) {
    return (
      <div className="m-home">
        <div className="m-home-inner">
          <div className="m-hero flex gap-12">
            <div className="m-hero-cover animate-pulse bg-[var(--surface-card)]" />
            <div className="flex-1 space-y-4 pt-8">
              <div className="h-3 w-28 animate-pulse rounded-full bg-[var(--surface-card)]" />
              <div className="h-16 w-64 animate-pulse rounded-lg bg-[var(--surface-card)]" />
              <div className="h-9 w-44 animate-pulse rounded-lg bg-[var(--surface-card)]" />
              <div className="h-4 w-72 animate-pulse rounded-full bg-[var(--surface-card)]" />
              <div className="h-12 w-32 animate-pulse rounded-full bg-[var(--surface-card)]" />
            </div>
          </div>
          <div className="m-card-grid mt-9">
            {Array.from({ length: 5 }).map((_, i) => (
              <div
                key={i}
                className="m-card animate-pulse rounded-[12px] bg-[var(--surface-card)]"
              />
            ))}
          </div>
        </div>
      </div>
    );
  }

  const quickPicks = home.quickPicks ?? [];
  const featuredAlbums = home.featuredAlbums ?? [];
  const moodPlaylists = home.moodPlaylists ?? [];
  const recentlyPlayedData = home.recentlyPlayed ?? [];

  const heroTrack: Track =
    state.currentTrack ??
    quickPicks[0] ??
    featuredAlbums[0]?.tracks?.[0] ??
    CURATED_HERO_TRACK;

  const isHeroPlaying =
    Boolean(state.currentTrack && state.currentTrack.id === heroTrack.id) &&
    state.status === Status.StatusPlaying;

  const heroArt = highResArtwork(heroTrack.artworkUrl) || IMAGES.heroPerfect;
  const heroMeta = HERO_COPY[heroTrack.id] ?? FALLBACK_HERO_META;

  const madeForYou = withCuratedFallback(moodPlaylists, CURATED_PLAYLISTS, 5);
  const recentlyPlayed = withCuratedFallback(
    recentlyPlayedData,
    CURATED_RECENT_TRACKS,
    5,
  );
  const popularTracks = withCuratedFallback(
    quickPicks,
    CURATED_POPULAR_TRACKS,
    4,
  );

  const handleHeroPlay = () => {
    if (state.currentTrack?.id === heroTrack.id) {
      void togglePlayPause();
    } else {
      playFromList(heroTrack, quickPicks.length > 0 ? quickPicks : [heroTrack]);
    }
  };

  return (
    <div className="m-home">
      <div className="m-home-inner">
        {/* ---------------------------------------------------------------- */}
        {/*  Hero                                                             */}
        {/* ---------------------------------------------------------------- */}
        <section aria-label="Featured track" className="m-hero flex gap-12">
          <button
            type="button"
            onClick={() => navigate("now-playing")}
            aria-label="Open now playing view"
            className="m-hero-cover group relative z-10 shrink-0 bg-[var(--surface-card)] text-left ring-1 ring-white/[0.06]"
          >
            {heroArt ? (
              <img
                src={heroArt}
                alt={heroTrack.albumTitle || heroTrack.title}
                className="h-full w-full object-cover transition-transform duration-700 group-hover:scale-[1.035]"
              />
            ) : (
              <span className="flex h-full w-full items-center justify-center text-[var(--text-muted)]">
                <Disc3 strokeWidth={1.2} className="h-16 w-16" />
              </span>
            )}
          </button>

          <div className="relative z-10 min-w-0 flex-1 pt-[25px]">
            <p className="m-hero-eyebrow mt-[2px]">Now Playing</p>
            <h1 className="m-hero-title mt-[1px] max-w-[620px] break-words">
              {heroTrack.title}
            </h1>

            {heroTrack.artistId ? (
              <button
                type="button"
                onClick={() => navigate("artist", heroTrack.artistId)}
                className="m-hero-artist mt-[11px] max-w-none text-left whitespace-nowrap transition hover:text-[var(--accent-primary)]"
              >
                {heroTrack.artistName}
              </button>
            ) : (
              <span className="m-hero-artist mt-[11px] max-w-none whitespace-nowrap">
                {heroTrack.artistName}
              </span>
            )}

            <div className="-mt-[6px] flex items-center gap-[10px] text-[13px] text-[#948B86]">
              <Heart
                strokeWidth={1.5}
                className={`h-4 w-4 shrink-0 ${
                  heroTrack.isLiked
                    ? "fill-[var(--accent-primary)] text-[var(--accent-primary)]"
                    : "text-[#948B86]"
                }`}
              />
              <span className="font-medium">{heroMeta.likes}</span>
              <span
                aria-hidden="true"
                className="mx-[1px] inline-block h-[3px] w-[3px] rounded-full bg-[#7E7671]"
              />
              <span>{heroMeta.genre}</span>
            </div>

            <p className="mt-[13px] max-w-[460px] text-[14px] leading-[1.4] text-[#A09690]">
              {heroMeta.tagline}
            </p>

            <div className="mt-[24px] flex items-center gap-[10px]">
              <button
                type="button"
                onClick={handleHeroPlay}
                aria-label={
                  isHeroPlaying
                    ? `Pause ${heroTrack.title}`
                    : `Play ${heroTrack.title}`
                }
                className="inline-flex h-[47px] w-[124px] items-center justify-center gap-[9px] rounded-full bg-[var(--accent-primary)] text-[14px] font-semibold text-[var(--accent-foreground)] shadow-[0_10px_28px_rgba(240,185,148,0.16)] transition hover:bg-[var(--accent-strong)] active:scale-[0.98]"
              >
                <Play className="h-[13px] w-[13px] fill-current" />
                <span>Play</span>
              </button>

              <button
                type="button"
                onClick={() => void handleToggleLike(heroTrack)}
                aria-label={
                  heroTrack.isLiked
                    ? "Unlike featured track"
                    : "Like featured track"
                }
                className={`flex h-[47px] w-[47px] items-center justify-center rounded-full border transition active:scale-[0.97] ${
                  heroTrack.isLiked
                    ? "border-[var(--accent-primary)]/55 bg-[var(--accent-primary)]/12 text-[var(--accent-primary)]"
                    : "border-[var(--border-strong)] text-[#B4A8A0] hover:border-[#F0B994]/50 hover:text-[var(--accent-primary)]"
                }`}
              >
                <Heart
                  strokeWidth={1.5}
                  className={`h-[18px] w-[18px] ${
                    heroTrack.isLiked ? "fill-[var(--accent-primary)]" : ""
                  }`}
                />
              </button>

              <div ref={moreRef} className="relative">
                <button
                  type="button"
                  onClick={() => setMoreOpen((open) => !open)}
                  aria-label="More options"
                  aria-expanded={moreOpen}
                  aria-haspopup="menu"
                  className="flex h-[47px] w-[47px] items-center justify-center rounded-full border border-[var(--border-strong)] text-[#948B86] transition hover:border-[#F0B994]/50 hover:text-[var(--accent-primary)] active:scale-[0.97]"
                >
                  <MoreHorizontal strokeWidth={1.5} className="h-[19px] w-[19px]" />
                </button>
                {moreOpen && (
                  <div
                    role="menu"
                    className="m-anim-in absolute top-[55px] left-0 z-40 w-[186px] rounded-[12px] border border-[var(--border-subtle)] bg-[#151110] p-1.5 shadow-[0_18px_45px_rgba(0,0,0,0.55)]"
                  >
                    <button
                      type="button"
                      role="menuitem"
                      onClick={() => {
                        setMoreOpen(false);
                        void playNextTrack(heroTrack);
                      }}
                      className="flex h-9 w-full items-center gap-2.5 rounded-[8px] px-2.5 text-left text-[12.5px] text-[#A39891] transition hover:bg-white/[0.05] hover:text-[var(--text-primary)]"
                    >
                      <ListPlus strokeWidth={1.5} className="h-4 w-4" />
                      <span>Play next</span>
                    </button>
                    <button
                      type="button"
                      role="menuitem"
                      onClick={() => {
                        setMoreOpen(false);
                        void addTrackDataToQueue(heroTrack);
                      }}
                      className="flex h-9 w-full items-center gap-2.5 rounded-[8px] px-2.5 text-left text-[12.5px] text-[#A39891] transition hover:bg-white/[0.05] hover:text-[var(--text-primary)]"
                    >
                      <ListMusic strokeWidth={1.5} className="h-4 w-4" />
                      <span>Add to queue</span>
                    </button>
                    <button
                      type="button"
                      role="menuitem"
                      onClick={() => {
                        setMoreOpen(false);
                        navigate("lyrics");
                      }}
                      className="flex h-9 w-full items-center gap-2.5 rounded-[8px] px-2.5 text-left text-[12.5px] text-[#A39891] transition hover:bg-white/[0.05] hover:text-[var(--text-primary)]"
                    >
                      <MessageSquareQuote strokeWidth={1.5} className="h-4 w-4" />
                      <span>Lyrics</span>
                    </button>
                  </div>
                )}
              </div>
            </div>
          </div>

          {/* Record sleeve arc fading into the page */}
          <img
            src={IMAGES.vinylArc}
            alt=""
            aria-hidden="true"
            draggable={false}
            className="m-vinyl-arc absolute -top-[11px] -right-[56px] z-0 h-[229px] w-[320px] max-w-none object-cover"
          />

          {/* Warm waveform */}
          <div
            aria-hidden="true"
            className="m-hero-wave pointer-events-none absolute -right-[11px] bottom-[21px] z-10 h-[29px] w-[259px]"
          >
            {WAVEFORM_BARS.map(([left, width, height], idx) => (
              <span
                key={idx}
                className="m-wave-bar"
                style={{
                  left: `${left}px`,
                  width: `${width}px`,
                  height: `${height}px`,
                }}
              />
            ))}
          </div>
        </section>

        {/* ---------------------------------------------------------------- */}
        {/*  Made for you                                                     */}
        {/* ---------------------------------------------------------------- */}
        <section aria-label="Made for you" className="mt-[32px]">
          <div className="mb-[12px] flex h-[24px] items-center justify-between">
            <h2 className="m-section-title m-made-title">Made for you</h2>
            <button
              type="button"
              onClick={() => navigate("explore")}
              className="m-see-all"
            >
              See all
            </button>
          </div>

          <div className="m-card-grid">
            {madeForYou.map((playlist) => {
              const art = highResArtwork(playlist.artworkUrl);
              return (
                <div
                  key={playlist.id}
                  role="button"
                  tabIndex={0}
                  onClick={() => navigate("playlist", playlist.id)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" || e.key === " ") {
                      e.preventDefault();
                      navigate("playlist", playlist.id);
                    }
                  }}
                  className="m-card group relative cursor-pointer overflow-hidden rounded-[12px] bg-[var(--surface-card)] ring-1 ring-white/[0.06] transition duration-300 hover:ring-[#F0B994]/30"
                >
                  {art ? (
                    <img
                      src={art}
                      alt={playlist.title}
                      className="absolute inset-0 h-full w-full object-cover transition-transform duration-700 group-hover:scale-[1.05]"
                    />
                  ) : (
                    <div className="absolute inset-0 flex items-center justify-center text-[var(--text-muted)]">
                      <Disc3 strokeWidth={1.2} className="h-8 w-8" />
                    </div>
                  )}
                  <div
                    aria-hidden="true"
                    className="absolute inset-0 bg-[linear-gradient(180deg,rgba(10,8,7,0)_0%,rgba(10,8,7,0.18)_38%,rgba(10,8,7,0.78)_78%,rgba(10,8,7,0.94)_100%)]"
                  />
                  <div className="absolute inset-x-0 bottom-0 flex items-end justify-between gap-[8px] pr-[22px] pb-[14px] pl-[14px]">
                    <div className="min-w-0 flex-1">
                      <p className="whitespace-pre-line text-[15px] leading-[19px] font-semibold text-[#F5EDE7]">
                        {CARD_TITLE_BREAKS[playlist.title] ?? playlist.title}
                      </p>
                      {playlist.description && (
                        <p
                          className={`whitespace-pre-line text-[11.5px] leading-[17px] text-[#9E948E] ${
                            CARD_TITLE_BREAKS[playlist.title]
                              ? "mt-[3px]"
                              : "mt-[8px]"
                          }`}
                        >
                          {CARD_DESC_BREAKS[playlist.description] ??
                            playlist.description}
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
                      className="flex h-[27px] w-[27px] shrink-0 items-center justify-center rounded-full bg-[#F2E6DA] text-[#1A120D] shadow-[0_4px_12px_rgba(0,0,0,0.4)] transition hover:scale-105 hover:bg-white active:scale-95"
                    >
                      <Play className="ml-[1px] h-[11px] w-[11px] fill-current" />
                    </button>
                  </div>
                </div>
              );
            })}
          </div>
        </section>

        {/* ---------------------------------------------------------------- */}
        {/*  Recently played  |  Popular tracks                               */}
        {/* ---------------------------------------------------------------- */}
        <div className="m-lower mt-[24px]">
          <section aria-label="Recently played" className="min-w-0">
            <div className="flex h-[24px] items-center justify-between">
              <h2 className="m-section-title">Recently played</h2>
            </div>

            <div className="mt-[14px] grid grid-cols-5 gap-4">
              {recentlyPlayed.map((track) => {
                const art = highResArtwork(track.artworkUrl);
                const isCurrent = state.currentTrack?.id === track.id;
                return (
                  <div key={track.id} className="group min-w-0">
                    <button
                      type="button"
                      aria-label={`Play ${track.title}`}
                      onClick={() => playFromList(track, recentlyPlayed)}
                      className="relative block aspect-[114/110] w-full overflow-hidden rounded-[10px] bg-[var(--surface-card)] ring-1 ring-white/[0.05]"
                    >
                      {art ? (
                        <img
                          src={art}
                          alt={track.albumTitle || track.title}
                          className="h-full w-full object-cover transition-transform duration-500 group-hover:scale-[1.05]"
                        />
                      ) : (
                        <span className="flex h-full w-full items-center justify-center text-[var(--text-muted)]">
                          <Disc3 strokeWidth={1.2} className="h-6 w-6" />
                        </span>
                      )}
                      <span
                        aria-hidden="true"
                        className="absolute inset-0 flex items-center justify-center bg-black/35 opacity-0 transition group-hover:opacity-100"
                      >
                        <span className="flex h-8 w-8 items-center justify-center rounded-full bg-[#F2E6DA]/95 text-[#1A120D]">
                          <Play className="ml-[1px] h-3 w-3 fill-current" />
                        </span>
                      </span>
                    </button>
                    <button
                      type="button"
                      onClick={() => playFromList(track, recentlyPlayed)}
                      className={`mt-[8px] block w-full truncate pl-[1px] text-left text-[12.5px] leading-[16px] font-semibold tracking-[-0.01em] transition hover:text-[var(--accent-primary)] ${
                        isCurrent
                          ? "text-[var(--accent-primary)]"
                          : "text-[#D8D0CA]"
                      }`}
                    >
                      {track.title}
                    </button>
                    <p className="mt-[2px] truncate pl-[1px] text-[12px] leading-[15px] text-[#827A75]">
                      {track.artistName}
                    </p>
                  </div>
                );
              })}
            </div>
          </section>

          <div aria-hidden="true" className="m-lower-divider" />

          <section aria-label="Popular tracks" className="min-w-0">
            <div className="flex h-[24px] items-center justify-between">
              <h2 className="m-section-title">Popular tracks</h2>
              <button
                type="button"
                onClick={() => navigate("explore")}
                className="m-see-all"
              >
                See all
              </button>
            </div>

            <div className="mt-[8px]">
              {popularTracks.map((track, idx) => {
                const art = highResArtwork(track.artworkUrl);
                return (
                  <div
                    key={track.id}
                    className="group -mr-[3px] -ml-2 flex h-[42px] items-center gap-[12px] rounded-[8px] pr-0 pl-2 transition hover:bg-white/[0.03]"
                  >
                    <span className="-ml-[2px] mr-[2px] w-[20px] shrink-0 text-center text-[10.5px] font-medium tabular-nums text-[#857E79]">
                      {String(idx + 1).padStart(2, "0")}
                    </span>

                    <button
                      type="button"
                      aria-label={`Play ${track.title}`}
                      onClick={() => playFromList(track, popularTracks)}
                      className="relative h-9 w-9 shrink-0 overflow-hidden rounded-[6px] bg-[var(--surface-card)] ring-1 ring-white/[0.05]"
                    >
                      {art ? (
                        <img
                          src={art}
                          alt={track.albumTitle || track.title}
                          className="h-full w-full object-cover"
                        />
                      ) : (
                        <span className="flex h-full w-full items-center justify-center text-[var(--text-muted)]">
                          <Disc3 strokeWidth={1.2} className="h-4 w-4" />
                        </span>
                      )}
                      <span
                        aria-hidden="true"
                        className="absolute inset-0 flex items-center justify-center bg-black/45 opacity-0 transition group-hover:opacity-100"
                      >
                        <Play className="ml-[1px] h-3 w-3 fill-[#F5EDE7] text-[#F5EDE7]" />
                      </span>
                    </button>

                    <div className="ml-[1px] min-w-0 flex-1">
                      <button
                        type="button"
                        onClick={() => playFromList(track, popularTracks)}
                        className="block w-full truncate text-left text-[13px] leading-[15px] font-semibold text-[#D8D0CA] transition hover:text-[var(--accent-primary)]"
                      >
                        {track.title}
                      </button>
                      <p className="mt-[3px] truncate text-[12px] leading-[14px] text-[#7B7470]">
                        {track.artistName}
                      </p>
                    </div>

                    <span className="mr-[15px] w-[34px] shrink-0 text-right text-[12.5px] tracking-[0.01em] tabular-nums text-[#817A76]">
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
                      className={`flex h-7 w-7 shrink-0 items-center justify-center rounded-full transition ${
                        track.isLiked
                          ? "text-[var(--accent-primary)]"
                          : "text-[#746E6B] hover:text-[var(--text-primary)]"
                      }`}
                    >
                      <Heart
                        strokeWidth={1.5}
                        className={`h-[19px] w-[19px] ${
                          track.isLiked ? "fill-[var(--accent-primary)]" : ""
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
    </div>
  );
}
