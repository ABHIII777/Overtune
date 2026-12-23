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
  };

  return (
    <footer className="flex h-20 shrink-0 items-center justify-between border-t border-[var(--border-subtle)] bg-[#0D0D0D]/95 px-5 backdrop-blur-xl">
      {/* Left: Track Info */}
      <div className="flex w-[30%] min-w-0 items-center gap-3">
        {track ? (
          <>
            <button
              type="button"
              onClick={() => navigate("now-playing")}
              className="group relative h-12 w-12 shrink-0 overflow-hidden rounded-lg bg-[#171717] ring-1 ring-white/[0.08]"
            >
              <img
                src={highResArtwork(track.artworkUrl)}
                alt={track.albumTitle}
                className="h-full w-full object-cover transition-transform group-hover:scale-105"
              />
            </button>
            <div className="min-w-0 flex-1">
              <button
                type="button"
                onClick={() => navigate("now-playing")}
                className="block truncate text-left text-sm font-medium text-[#F2E9DF] hover:underline"
              >
                {track.title}
              </button>
              <p className="font-artist truncate text-xs text-[#92908D]">
                {track.artistName}
              </p>
            </div>
            <button
              type="button"
              onClick={handleToggleLike}
              aria-label={track.isLiked ? "Unlike current track" : "Like current track"}
              className={`rounded-md p-1.5 transition hover:bg-white/[0.06] ${
                track.isLiked ? "text-[#E9B995]" : "text-[#686664] hover:text-[#F2E9DF]"
              }`}
            >
              <Heart className={`h-4 w-4 ${track.isLiked ? "fill-[#E9B995]" : ""}`} />
            </button>
          </>
        ) : (
          <div className="flex items-center gap-3 text-zinc-500">
            <div className="flex h-12 w-12 items-center justify-center rounded-lg border border-dashed border-white/10 bg-white/[0.02]">
              <Sparkles className="h-4 w-4 text-zinc-600" />
            </div>
            <div>
              <p className="text-xs font-medium text-zinc-400">No track selected</p>
              <p className="text-[11px] text-zinc-600">Select a track from Home or Search</p>
            </div>
          </div>
        )}
      </div>

      {/* Center: Transport & Scrubber */}
      <div className="flex w-[40%] max-w-xl flex-col items-center gap-1.5">
        <div className="flex items-center gap-3">
          <button
            type="button"
            onClick={() => void toggleShuffle()}
            aria-label="Toggle shuffle"
            className={`rounded-md p-1.5 transition ${
              state.shuffle ? "text-[#E9B995]" : "text-[#686664] hover:text-[#F2E9DF]"
            }`}
          >
            <Shuffle className="h-3.5 w-3.5" />
          </button>

          <button
            type="button"
            onClick={() => void previousTrack()}
            aria-label="Previous track"
            disabled={!track}
            className="rounded-md p-1.5 text-[#F2E9DF]/80 transition hover:text-[#F2E9DF] disabled:opacity-40"
          >
            <SkipBack className="h-4 w-4 fill-current" />
          </button>

          <button
            type="button"
            onClick={() => void togglePlayPause()}
            aria-label={isPlaying ? "Pause" : "Play"}
            disabled={!track}
            className="flex h-9 w-9 items-center justify-center rounded-full bg-[#E9B995] text-[#090909] shadow transition hover:scale-105 hover:bg-[#f0c7a8] active:scale-95 disabled:opacity-40"
          >
            {isPlaying ? (
              <Pause className="h-4 w-4 fill-[#090909]" />
            ) : (
              <Play className="h-4 w-4 fill-[#090909] ml-0.5" />
            )}
          </button>

          <button
            type="button"
            onClick={() => void nextTrack()}
            aria-label="Next track"
            disabled={!track}
            className="rounded-md p-1.5 text-[#F2E9DF]/80 transition hover:text-[#F2E9DF] disabled:opacity-40"
          >
            <SkipForward className="h-4 w-4 fill-current" />
          </button>

          <button
            type="button"
            onClick={() => void cycleRepeat()}
            aria-label="Cycle repeat mode"
            className={`rounded-md p-1.5 transition ${
              state.repeat !== RepeatMode.RepeatOff
                ? "text-[#E9B995]"
                : "text-[#686664] hover:text-[#F2E9DF]"
            }`}
          >
            {state.repeat === RepeatMode.RepeatOne ? (
              <Repeat1 className="h-3.5 w-3.5" />
            ) : (
              <Repeat className="h-3.5 w-3.5" />
            )}
          </button>
        </div>

        <div className="flex w-full items-center gap-2.5">
          <span className="w-9 text-right text-[11px] tabular-nums text-zinc-500">
            {formatDuration(elapsedMs)}
          </span>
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
            style={{
              background: `linear-gradient(to right, #E9B995 ${progressPct}%, rgba(242, 233, 223, 0.14) ${progressPct}%)`,
            }}
            className="overtune-range h-1 flex-1 cursor-pointer appearance-none rounded-full disabled:cursor-default disabled:opacity-40"
          />
          <span className="w-9 text-[11px] tabular-nums text-zinc-500">
            {formatDuration(duration)}
          </span>
        </div>
      </div>

      {/* Right: Flow Mode, Queue, Volume */}
      <div className="flex w-[30%] items-center justify-end gap-3">
        <button
          type="button"
          onClick={cycleTransition}
          title="Cycle transition mode (Flow / Crossfade / Gapless / Off)"
          className={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-xs font-medium transition ${
            state.transition === TransitionMode.TransitionFlow
              ? "border-[#E9B995]/30 bg-[#E9B995]/10 text-[#E9B995]"
              : "border-white/10 bg-[#171717] text-[#92908D] hover:text-[#F2E9DF]"
          }`}
        >
          <Sparkles className="h-3 w-3" />
          <span>{TRANSITION_LABELS[state.transition] ?? "Flow"}</span>
        </button>

        <button
          type="button"
          onClick={() => navigate(activePage === "lyrics" ? "home" : "lyrics")}
          aria-label="Open lyrics"
          className={`rounded-md p-1.5 transition ${
            activePage === "lyrics"
              ? "bg-white/10 text-[#E9B995]"
              : "text-[#92908D] hover:bg-white/[0.06] hover:text-[#F2E9DF]"
          }`}
        >
          <MessageSquareQuote className="h-4 w-4" />
        </button>

        <button
          type="button"
          onClick={() => navigate(activePage === "queue" ? "home" : "queue")}
          aria-label="Open queue"
          className={`rounded-md p-1.5 transition ${
            activePage === "queue"
              ? "bg-white/10 text-[#E9B995]"
              : "text-[#92908D] hover:bg-white/[0.06] hover:text-[#F2E9DF]"
          }`}
        >
          <ListMusic className="h-4 w-4" />
        </button>

        <div className="hidden items-center gap-1.5 sm:flex">
          <button
            type="button"
            onClick={() => void toggleMute()}
            aria-label={state.isMuted ? "Unmute" : "Mute"}
            className="rounded-md p-1.5 text-zinc-400 transition hover:text-zinc-200"
          >
            {state.isMuted || state.volume === 0 ? (
              <VolumeX className="h-4 w-4" />
            ) : (
              <Volume2 className="h-4 w-4" />
            )}
          </button>
          <input
            type="range"
            aria-label="Volume"
            min={0}
            max={1}
            step={0.01}
            value={state.isMuted ? 0 : state.volume}
            onChange={(e) => void setVolume(Number(e.target.value))}
            style={{
              background: `linear-gradient(to right, rgb(228 228 231) ${(state.isMuted ? 0 : state.volume) * 100}%, rgba(255, 255, 255, 0.15) ${(state.isMuted ? 0 : state.volume) * 100}%)`,
            }}
            className="overtune-range h-1 w-20 cursor-pointer appearance-none rounded-full"
          />
        </div>
      </div>
    </footer>
  );
}
