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
import { formatDuration, highResArtwork } from "../../utils/format";
import { openArtistPage } from "../../utils/artistNav";
import {
  RepeatMode,
  Status,
  TransitionMode,
} from "../../../bindings/overtune/internal/playback/models";
import { useQueryClient } from "@tanstack/react-query";

const TRANSITION_ORDER: TransitionMode[] = [
  TransitionMode.TransitionFlow,
  TransitionMode.TransitionCrossfade,
  TransitionMode.TransitionGapless,
  TransitionMode.TransitionOff,
];

const TRANSITION_LABELS: Record<string, string> = {
  flow: "Flow",
  crossfade: "Crossfade",
  gapless: "Gapless",
  off: "Off",
};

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
    const idx = TRANSITION_ORDER.indexOf(state.transition);
    const next = TRANSITION_ORDER[(idx + 1) % TRANSITION_ORDER.length];
    void setTransitionMode(next);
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
      className="m-player m-player-bg wails-no-drag border border-white/[0.015] border-b-white/[0.045] shadow-[0_22px_50px_rgba(0,0,0,0.42)]"
    >
      <div className="m-player-grid">
        {/* ------------------------------------------------------------ */}
        {/*  Track                                                        */}
        {/* ------------------------------------------------------------ */}
        <div className="flex min-w-0 items-center">
          {track ? (
            <>
              <button
                type="button"
                onClick={() => navigate("now-playing")}
                aria-label="Open now playing"
                className="group relative h-[56px] w-[56px] shrink-0 overflow-hidden rounded-[10px] bg-black ring-1 ring-white/[0.06]"
              >
                {artwork ? (
                  <img
                    src={artwork}
                    alt=""
                    className="h-full w-full object-contain transition-transform duration-500 group-hover:scale-105"
                  />
                ) : (
                  <span className="flex h-full w-full items-center justify-center text-[var(--text-muted)]">
                    <Sparkles strokeWidth={1.5} className="h-4 w-4" />
                  </span>
                )}
              </button>

              <div className="m-player-meta ml-[22px] min-w-0 shrink-0">
                <button
                  type="button"
                  onClick={() => navigate("now-playing")}
                  className="block w-full truncate text-left text-[17px] leading-[20px] font-semibold text-[#EFE7E1] transition hover:text-[var(--accent-primary)]"
                >
                  {track.title}
                </button>
                <button
                  type="button"
                  onClick={() => void openArtistPage(track.artistId, track.artistName)}
                  className="font-artist mt-[6px] block w-full truncate text-left text-[13px] leading-[16px] text-[#8B837E] transition hover:text-[var(--accent-primary)] hover:underline"
                >
                  {track.artistName}
                </button>
              </div>

              <button
                type="button"
                onClick={handleToggleLike}
                aria-label={track.isLiked ? "Unlike current track" : "Like current track"}
                className={`mt-[3px] flex h-7 w-7 shrink-0 items-center justify-center self-start rounded-full transition ${
                  track.isLiked
                    ? "text-[var(--accent-primary)]"
                    : "text-[#8B837E] hover:text-[var(--text-primary)]"
                }`}
              >
                <Heart
                  strokeWidth={1.5}
                  className={`h-[18px] w-[18px] ${
                    track.isLiked ? "fill-[var(--accent-primary)]" : ""
                  }`}
                />
              </button>
            </>
          ) : (
            <div className="flex items-center gap-3 text-[#8A7F78]">
              <div className="flex h-12 w-12 items-center justify-center rounded-[8px] border border-dashed border-white/10 bg-white/[0.02]">
                <Sparkles strokeWidth={1.5} className="h-4 w-4" />
              </div>
              <div>
                <p className="text-[12.5px] font-medium text-[#A39891]">
                  Nothing playing
                </p>
                <p className="text-[11px] text-[#6F6661]">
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
            className={`flex h-9 w-9 items-center justify-center rounded-full transition ${
              state.shuffle
                ? "text-[var(--accent-primary)]"
                : "text-[#A59B95] hover:bg-white/[0.04] hover:text-[var(--text-primary)]"
            }`}
          >
            <Shuffle strokeWidth={1.6} className="h-[21px] w-[21px]" />
          </button>

          <button
            type="button"
            onClick={() => void previousTrack()}
            aria-label="Previous track"
            disabled={!track}
            className="flex h-9 w-9 items-center justify-center rounded-full text-[var(--text-primary)] transition hover:bg-white/[0.04] hover:text-[var(--accent-primary)] disabled:opacity-35"
          >
            <SkipBack strokeWidth={1.5} className="h-[22px] w-[22px] fill-current" />
          </button>

          <button
            type="button"
            onClick={() => void togglePlayPause()}
            aria-label={isPlaying ? "Pause" : "Play"}
            disabled={!track}
            className="flex h-[52px] w-[52px] items-center justify-center rounded-full bg-[var(--accent-primary)] text-[var(--accent-foreground)] shadow-[0_8px_24px_rgba(240,185,148,0.22)] transition hover:scale-[1.04] hover:bg-[var(--accent-strong)] active:scale-[0.96] disabled:opacity-40"
          >
            {isPlaying ? (
              <Pause className="h-[20px] w-[20px] fill-current" />
            ) : (
              <Play className="ml-[2px] h-[20px] w-[20px] fill-current" />
            )}
          </button>

          <button
            type="button"
            onClick={() => void nextTrack()}
            aria-label="Next track"
            disabled={!track}
            className="flex h-9 w-9 items-center justify-center rounded-full text-[var(--text-primary)] transition hover:bg-white/[0.04] hover:text-[var(--accent-primary)] disabled:opacity-35"
          >
            <SkipForward strokeWidth={1.5} className="h-[22px] w-[22px] fill-current" />
          </button>

          <button
            type="button"
            onClick={() => void cycleRepeat()}
            aria-label="Cycle repeat mode"
            className={`flex h-9 w-9 items-center justify-center rounded-full transition ${
              state.repeat !== RepeatMode.RepeatOff
                ? "text-[var(--accent-primary)]"
                : "text-[#A59B95] hover:bg-white/[0.04] hover:text-[var(--text-primary)]"
            }`}
          >
            {state.repeat === RepeatMode.RepeatOne ? (
              <Repeat1 strokeWidth={1.6} className="h-[21px] w-[21px]" />
            ) : (
              <Repeat strokeWidth={1.6} className="h-[21px] w-[21px]" />
            )}
          </button>
        </div>

        {/* ------------------------------------------------------------ */}
        {/*  Progress · Volume · Queue                                    */}
        {/* ------------------------------------------------------------ */}
        <div className="m-player-right">
          <div className="m-player-progress relative flex h-full items-center">
            <div className="-translate-y-[0.5px] relative h-[3px] w-full rounded-full bg-white/[0.12]">
              <div
                className="absolute inset-y-0 left-0 rounded-full bg-[var(--accent-primary)]"
                style={{ width: `${progressPct}%` }}
              />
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
            <div className="font-mono-tech pointer-events-none absolute inset-x-0 top-[56px] flex items-center justify-between text-[11px] leading-none text-[#8E8580]">
              <span className="-ml-[2px]">{formatDuration(elapsedMs)}</span>
              <span className="-mr-[3px]">{formatDuration(duration)}</span>
            </div>
          </div>

          <div className="m-player-volume group/volume relative">
            <button
              type="button"
              onClick={() => void toggleMute()}
              aria-label={state.isMuted ? "Unmute" : "Mute"}
              title={state.isMuted ? "Unmute" : "Mute"}
              className="flex h-8 w-8 items-center justify-center rounded-full text-[#8A7F78] transition hover:bg-white/[0.04] hover:text-[var(--text-primary)]"
            >
              {state.isMuted || state.volume === 0 ? (
                <VolumeX strokeWidth={1.6} className="h-[22px] w-[22px]" />
              ) : (
                <Volume2 strokeWidth={1.6} className="h-[22px] w-[22px]" />
              )}
            </button>

            <div className="invisible absolute right-[-6px] bottom-[42px] z-50 w-[232px] rounded-[12px] border border-[var(--border-subtle)] bg-[#151110] p-3 opacity-0 shadow-[0_18px_45px_rgba(0,0,0,0.55)] transition group-focus-within/volume:visible group-focus-within/volume:opacity-100 group-hover/volume:visible group-hover/volume:opacity-100">
              <div className="flex items-center gap-2.5">
                <Volume2 strokeWidth={1.5} className="h-4 w-4 shrink-0 text-[#8A7F78]" />
                <input
                  type="range"
                  aria-label="Volume"
                  min={0}
                  max={1}
                  step={0.01}
                  value={state.isMuted ? 0 : state.volume}
                  onChange={(e) => void setVolume(Number(e.target.value))}
                  style={{
                    background: `linear-gradient(to right, var(--accent-primary) ${(state.isMuted ? 0 : state.volume) * 100}%, rgba(255, 240, 228, 0.16) ${(state.isMuted ? 0 : state.volume) * 100}%)`,
                  }}
                  className="overtune-range h-1 flex-1 cursor-pointer appearance-none rounded-full"
                />
              </div>
              <div className="mt-3 flex items-center justify-between gap-2">
                <button
                  type="button"
                  onClick={cycleTransition}
                  title="Cycle transition mode (Flow / Crossfade / Gapless / Off)"
                  className={`inline-flex h-7 items-center gap-1.5 rounded-full border px-2.5 text-[11px] font-medium transition ${
                    state.transition === TransitionMode.TransitionFlow
                      ? "border-[var(--accent-primary)]/30 bg-[var(--accent-primary)]/10 text-[var(--accent-primary)]"
                      : "border-[var(--border-subtle)] bg-white/[0.02] text-[#A39891] hover:text-[var(--text-primary)]"
                  }`}
                >
                  <Sparkles strokeWidth={1.5} className="h-3 w-3" />
                  <span>{TRANSITION_LABELS[state.transition] ?? "Flow"}</span>
                </button>
                <button
                  type="button"
                  onClick={() =>
                    navigate(activePage === "lyrics" ? "home" : "lyrics")
                  }
                  aria-label="Open lyrics"
                  title="Lyrics"
                  className={`flex h-7 w-7 items-center justify-center rounded-full transition ${
                    activePage === "lyrics"
                      ? "bg-white/10 text-[var(--accent-primary)]"
                      : "text-[#A39891] hover:bg-white/[0.05] hover:text-[var(--text-primary)]"
                  }`}
                >
                  <MessageSquareQuote strokeWidth={1.5} className="h-4 w-4" />
                </button>
              </div>
            </div>
          </div>

          <button
            type="button"
            onClick={() => navigate(activePage === "queue" ? "home" : "queue")}
            aria-label="Open queue"
            title="Queue"
            className={`m-player-queue flex h-8 w-8 items-center justify-center rounded-full transition ${
              activePage === "queue"
                ? "bg-white/[0.06] text-[var(--accent-primary)]"
                : "text-[#9A918B] hover:bg-white/[0.04] hover:text-[var(--text-primary)]"
            }`}
          >
            <ListMusic strokeWidth={1.6} className="h-[24px] w-[24px]" />
          </button>
        </div>
      </div>
    </footer>
  );
}
