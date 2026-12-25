import { useEffect, useRef, useState } from "react";
import {
  Heart,
  ListMusic,
  MessageSquareQuote,
  Pause,
  Play,
  Repeat,
  Repeat1,
  Shuffle,
  SkipBack,
  SkipForward,
  Sparkles,
  Volume2,
  VolumeX,
} from "lucide-react";
import { usePlayback } from "../../hooks/usePlayback";
import { overtuneClient } from "../../services/overtuneClient";
import { useUIStore } from "../../stores/uiStore";
import { formatDuration, formatTrackDuration, highResArtwork } from "../../utils/format";
import { ArtistCredits } from "../ui/ArtistCredits";
import {
  RepeatMode,
  Status,
  TransitionMode,
} from "../../../bindings/overtune/internal/playback/models";
import { getNextTransitionMode, TRANSITION_LABELS } from "../../utils/transition";
import { useQueryClient } from "@tanstack/react-query";

export function PlayerBar() {
  const {
    state,
    togglePlayPause,
    nextTrack,
    previousTrack,
    seek,
    setVolume,
    toggleMute,
    toggleShuffle,
    cycleRepeat,
    setTransitionMode,
  } = usePlayback();

  const navigate = useUIStore((s) => s.navigate);
  const activePage = useUIStore((s) => s.activePage);
  const queryClient = useQueryClient();

  const track = state.currentTrack;
  const isPlaying = state.status === Status.StatusPlaying;
  const isBuffering = Boolean(state.buffering);
  const duration = state.durationMs || track?.durationMs || 0;
  const [displayPosMs, setDisplayPosMs] = useState(state.positionMs || 0);
  const scrubbingRef = useRef(false);

  useEffect(() => {
    if (!scrubbingRef.current) {
      setDisplayPosMs(state.positionMs || 0);
    }
  }, [state.positionMs, track?.id, state.status, isBuffering]);

  useEffect(() => {
    if (!isPlaying || isBuffering || !track) return;
    const basePos = state.positionMs || 0;
    const startedAt = Date.now();
    const id = window.setInterval(() => {
      if (scrubbingRef.current) return;
      // Cap client-side extrapolation between 500ms backend ticks so sleep/wake
      // or timer throttling can never cause 10-15s progress jumps.
      const elapsed = Math.min(Date.now() - startedAt, 750);
      const next = basePos + elapsed;
      setDisplayPosMs(duration > 0 ? Math.min(next, duration) : next);
    }, 200);
    return () => window.clearInterval(id);
  }, [isPlaying, isBuffering, track?.id, state.positionMs, duration]);

  const elapsedMs = duration > 0 ? Math.min(displayPosMs, duration) : displayPosMs;
  const sliderPos = duration > 0 ? elapsedMs : 0;
  const progressPct =
    duration > 0 ? Math.min(100, Math.max(0, (elapsedMs / duration) * 100)) : 0;

  const cycleTransition = () => {
    void setTransitionMode(getNextTransitionMode(state.transition));
  };

  const handleToggleLike = async () => {
    if (!track) return;
    await overtuneClient.toggleLike(track.id);
    await queryClient.invalidateQueries({ queryKey: ["catalog"] });
    await queryClient.invalidateQueries({ queryKey: ["library"] });
    await queryClient.invalidateQueries({ queryKey: ["playback"] });
  };

  const artwork = track ? highResArtwork(track.artworkUrl) : "";

  return (
    <footer
      aria-label="Player"
      className="m-player m-player-bg wails-no-drag border border-white/[0.08] border-t-white/[0.14] shadow-[0_24px_60px_rgba(0,0,0,0.72),0_0_0_1px_rgba(0,0,0,0.45)]"
    >
      <div className="m-player-grid">
        {/* ------------------------------------------------------------ */}
        {/*  Track                                                        */}
        {/* ------------------------------------------------------------ */}
        <div className="flex min-w-0 items-center gap-3.5">
          {track ? (
            <>
              <button
                key={track.id}
                type="button"
                onClick={() => navigate("now-playing")}
                aria-label="Open now playing"
                className="group relative h-[54px] w-[54px] shrink-0 overflow-hidden rounded-[10px] bg-black shadow-[0_10px_24px_rgba(0,0,0,0.65)] ring-1 ring-white/[0.12] transition duration-300 hover:ring-[var(--accent-primary)]/45"
              >
                {artwork ? (
                  <img
                    src={artwork}
                    alt={track.albumTitle || track.title}
                    className="h-full w-full object-contain transition-transform duration-500 group-hover:scale-105"
                  />
                ) : (
                  <span className="flex h-full w-full items-center justify-center text-[var(--accent-primary)]/75">
                    <Sparkles strokeWidth={1.5} className="h-4 w-4" />
                  </span>
                )}
              </button>

              <div className="m-player-meta min-w-0 flex-1">
                <button
                  type="button"
                  onClick={() => navigate("now-playing")}
                  className="block w-full truncate text-left text-[15px] leading-[20px] font-semibold tracking-[-0.01em] text-[#F5EDE7] transition hover:text-[var(--accent-primary)]"
                >
                  {track.title}
                </button>
                <div className="font-artist mt-[3px] truncate text-[12.5px] leading-[16px] text-[#B8ADA6]">
                  <ArtistCredits
                    artists={track.artists}
                    fallbackName={track.artistName}
                    fallbackId={track.artistId}
                    stopPropagation={false}
                  />
                </div>
              </div>

              <button
                type="button"
                onClick={handleToggleLike}
                aria-label={track.isLiked ? "Unlike current track" : "Like current track"}
                className={`flex h-8 w-8 shrink-0 items-center justify-center rounded-full transition active:scale-95 ${
                  track.isLiked
                    ? "bg-[var(--accent-primary)]/12 text-[var(--accent-primary)]"
                    : "text-[#A89E97] hover:bg-white/[0.06] hover:text-[#F5EDE7]"
                }`}
              >
                <Heart
                  strokeWidth={1.6}
                  className={`h-[17px] w-[17px] ${
                    track.isLiked ? "fill-[var(--accent-primary)]" : ""
                  }`}
                />
              </button>
            </>
          ) : (
            <div className="flex items-center gap-3 text-[#9D928B]">
              <div className="flex h-12 w-12 items-center justify-center rounded-[10px] border border-white/[0.08] bg-white/[0.03] shadow-inner">
                <Sparkles strokeWidth={1.5} className="h-4 w-4 text-[var(--accent-primary)]/70" />
              </div>
              <div className="min-w-0">
                <p className="truncate text-[13px] font-medium text-[#E5DDD6]">
                  Nothing playing
                </p>
                <p className="truncate text-[11.5px] text-[#8E847E]">
                  Pick a track to start listening
                </p>
              </div>
            </div>
          )}
        </div>

        {/* ------------------------------------------------------------ */}
        {/*  Transport                                                    */}
        {/* ------------------------------------------------------------ */}
        <div className="m-player-transport">
          <button
            type="button"
            onClick={() => void toggleShuffle()}
            aria-label="Toggle shuffle"
            aria-pressed={state.shuffle}
            className={`relative flex h-9 w-9 items-center justify-center rounded-full transition active:scale-95 ${
              state.shuffle
                ? "bg-[var(--accent-primary)]/14 text-[var(--accent-primary)] ring-1 ring-[var(--accent-primary)]/30"
                : "text-[#C2B8B1] hover:bg-white/[0.07] hover:text-[#F5EDE7]"
            }`}
          >
            <Shuffle strokeWidth={1.7} className="h-[18px] w-[18px]" />
          </button>

          <button
            type="button"
            onClick={() => void previousTrack()}
            aria-label="Previous track"
            disabled={!track}
            className="flex h-9 w-9 items-center justify-center rounded-full text-[#F5EDE7] transition hover:bg-white/[0.08] hover:text-[var(--accent-primary)] active:scale-95 disabled:text-[#685F5A] disabled:hover:bg-transparent"
          >
            <SkipBack strokeWidth={1.6} className="h-[20px] w-[20px] fill-current" />
          </button>

          <button
            type="button"
            onClick={() => void togglePlayPause()}
            aria-label={isPlaying ? "Pause" : "Play"}
            disabled={!track}
            className="flex h-[48px] w-[48px] items-center justify-center rounded-full bg-[var(--accent-primary)] text-[var(--accent-foreground)] shadow-[0_10px_28px_rgba(240,185,148,0.28)] transition hover:scale-[1.05] hover:bg-[var(--accent-strong)] active:scale-[0.96] disabled:bg-white/[0.09] disabled:text-[#7D746F] disabled:shadow-none disabled:hover:scale-100"
          >
            {isPlaying ? (
              <Pause className="h-[19px] w-[19px] fill-current" />
            ) : (
              <Play className="ml-[2px] h-[19px] w-[19px] fill-current" />
            )}
          </button>

          <button
            type="button"
            onClick={() => void nextTrack()}
            aria-label="Next track"
            disabled={!track}
            className="flex h-9 w-9 items-center justify-center rounded-full text-[#F5EDE7] transition hover:bg-white/[0.08] hover:text-[var(--accent-primary)] active:scale-95 disabled:text-[#685F5A] disabled:hover:bg-transparent"
          >
            <SkipForward strokeWidth={1.6} className="h-[20px] w-[20px] fill-current" />
          </button>

          <button
            type="button"
            onClick={() => void cycleRepeat()}
            aria-label="Cycle repeat mode"
            aria-pressed={state.repeat !== RepeatMode.RepeatOff}
            className={`relative flex h-9 w-9 items-center justify-center rounded-full transition active:scale-95 ${
              state.repeat !== RepeatMode.RepeatOff
                ? "bg-[var(--accent-primary)]/14 text-[var(--accent-primary)] ring-1 ring-[var(--accent-primary)]/30"
                : "text-[#C2B8B1] hover:bg-white/[0.07] hover:text-[#F5EDE7]"
            }`}
          >
            {state.repeat === RepeatMode.RepeatOne ? (
              <Repeat1 strokeWidth={1.7} className="h-[18px] w-[18px]" />
            ) : (
              <Repeat strokeWidth={1.7} className="h-[18px] w-[18px]" />
            )}
          </button>
        </div>

        {/* ------------------------------------------------------------ */}
        {/*  Progress · Volume · Queue                                    */}
        {/* ------------------------------------------------------------ */}
        <div className="m-player-right">
          <div className="m-player-progress group/seek relative flex h-full flex-col justify-center">
            <div className="relative h-[4px] w-full rounded-full bg-white/[0.15] transition-all group-hover/seek:h-[5px]">
              <div
                className="relative h-full rounded-full bg-gradient-to-r from-[#E9B995] to-[#F7C9A6] shadow-[0_0_12px_rgba(240,185,148,0.35)]"
                style={{ width: `${progressPct}%` }}
              >
                {track && duration > 0 && (
                  <span
                    aria-hidden="true"
                    className="pointer-events-none absolute top-1/2 right-0 h-3 w-3 -translate-y-1/2 translate-x-1/2 rounded-full bg-[#F7C9A6] opacity-0 shadow-[0_0_10px_rgba(240,185,148,0.75)] transition-opacity group-hover/seek:opacity-100"
                  />
                )}
              </div>
              <input
                type="range"
                aria-label="Seek position"
                min={0}
                max={duration || 100}
                value={sliderPos}
                disabled={!track || duration === 0}
                onPointerDown={() => {
                  scrubbingRef.current = true;
                }}
                onPointerUp={() => {
                  scrubbingRef.current = false;
                }}
                onBlur={() => {
                  scrubbingRef.current = false;
                }}
                onChange={(e) => {
                  const nextPos = Number(e.target.value);
                  setDisplayPosMs(nextPos);
                  void seek(nextPos);
                }}
                className="m-seek-input"
              />
            </div>
            <div className="font-mono-tech pointer-events-none mt-2 flex items-center justify-between text-[11px] leading-none text-[#B3A8A1]">
              <span>{formatDuration(elapsedMs)}</span>
              <span className="text-[#8E847E]">{formatTrackDuration(duration)}</span>
            </div>
          </div>

          <button
            type="button"
            onClick={cycleTransition}
            title="Cycle transition mode (Flow / Crossfade / Gapless / Off)"
            className={`hidden h-7 shrink-0 items-center gap-1.5 rounded-full border px-2.5 text-[11px] font-medium transition xl:inline-flex ${
              state.transition === TransitionMode.TransitionOff
                ? "border-white/[0.1] bg-white/[0.03] text-[#9E948D] hover:bg-white/[0.07] hover:text-[#F5EDE7]"
                : "border-[var(--accent-primary)]/35 bg-[var(--accent-primary)]/12 text-[var(--accent-primary)] hover:bg-[var(--accent-primary)]/20"
            }`}
          >
            <Sparkles strokeWidth={1.6} className="h-3 w-3" />
            <span>{TRANSITION_LABELS[state.transition] ?? "Flow"}</span>
          </button>

          <div className="m-player-volume group/volume relative">
            <button
              type="button"
              onClick={() => void toggleMute()}
              aria-label={state.isMuted ? "Unmute" : "Mute"}
              title={state.isMuted ? "Unmute" : "Mute"}
              className={`flex h-8 w-8 items-center justify-center rounded-full transition ${
                state.isMuted || state.volume === 0
                  ? "bg-white/[0.06] text-[#F0B994]"
                  : "text-[#C2B8B1] hover:bg-white/[0.07] hover:text-[#F5EDE7]"
              }`}
            >
              {state.isMuted || state.volume === 0 ? (
                <VolumeX strokeWidth={1.7} className="h-[19px] w-[19px]" />
              ) : (
                <Volume2 strokeWidth={1.7} className="h-[19px] w-[19px]" />
              )}
            </button>

            <div className="invisible absolute right-0 bottom-[42px] z-50 w-[210px] rounded-[12px] border border-white/[0.12] bg-[#161210] p-3 opacity-0 shadow-[0_18px_45px_rgba(0,0,0,0.7)] transition group-focus-within/volume:visible group-focus-within/volume:opacity-100 group-hover/volume:visible group-hover/volume:opacity-100">
              <div className="flex items-center gap-2.5">
                <Volume2 strokeWidth={1.6} className="h-4 w-4 shrink-0 text-[#C2B8B1]" />
                <input
                  type="range"
                  aria-label="Volume"
                  min={0}
                  max={1}
                  step={0.01}
                  value={state.isMuted ? 0 : state.volume}
                  onChange={(e) => void setVolume(Number(e.target.value))}
                  style={{
                    background: `linear-gradient(to right, var(--accent-primary) ${(state.isMuted ? 0 : state.volume) * 100}%, rgba(255, 240, 228, 0.18) ${(state.isMuted ? 0 : state.volume) * 100}%)`,
                  }}
                  className="overtune-range h-1 flex-1 cursor-pointer appearance-none rounded-full"
                />
                <span className="font-mono-tech w-8 text-right text-[10.5px] text-[#B3A8A1]">
                  {Math.round((state.isMuted ? 0 : state.volume) * 100)}%
                </span>
              </div>
            </div>
          </div>

          <button
            type="button"
            onClick={() => navigate(activePage === "lyrics" ? "home" : "lyrics")}
            aria-label="Open lyrics"
            title="Lyrics"
            className={`flex h-8 w-8 shrink-0 items-center justify-center rounded-full transition ${
              activePage === "lyrics"
                ? "bg-[var(--accent-primary)]/14 text-[var(--accent-primary)] ring-1 ring-[var(--accent-primary)]/30"
                : "text-[#C2B8B1] hover:bg-white/[0.07] hover:text-[#F5EDE7]"
            }`}
          >
            <MessageSquareQuote strokeWidth={1.7} className="h-[18px] w-[18px]" />
          </button>

          <button
            type="button"
            onClick={() => navigate(activePage === "queue" ? "home" : "queue")}
            aria-label="Open queue"
            title="Queue"
            className={`m-player-queue flex h-8 w-8 items-center justify-center rounded-full transition ${
              activePage === "queue"
                ? "bg-[var(--accent-primary)]/14 text-[var(--accent-primary)] ring-1 ring-[var(--accent-primary)]/30"
                : "text-[#C2B8B1] hover:bg-white/[0.07] hover:text-[#F5EDE7]"
            }`}
          >
            <ListMusic strokeWidth={1.7} className="h-[19px] w-[19px]" />
          </button>
        </div>
      </div>
    </footer>
  );
}
