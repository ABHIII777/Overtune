import { Disc3, Sparkles } from "lucide-react";
import { usePlayback } from "../hooks/usePlayback";
import { useUIStore } from "../stores/uiStore";
import { formatDuration } from "../utils/format";

export function NowPlayingPage() {
  const { state } = usePlayback();
  const navigate = useUIStore((s) => s.navigate);
  const track = state.currentTrack;

  if (!track) {
    return (
      <div className="flex h-full flex-col items-center justify-center p-6 text-center">
        <Disc3 className="h-12 w-12 text-zinc-700" />
        <h2 className="mt-4 text-lg font-medium text-zinc-200">Nothing playing yet</h2>
        <p className="mt-1 max-w-sm text-sm text-zinc-500">
          Pick any track from Home or Search to inspect the Now Playing stage and Flow
          transition preview.
        </p>
        <button
          type="button"
          onClick={() => navigate("home")}
          className="mt-5 rounded-full bg-white/10 px-4 py-2 text-sm font-medium text-white transition hover:bg-white/15"
        >
          Browse Home
        </button>
      </div>
    );
  }

  return (
    <div className="relative flex h-full flex-col items-center justify-center overflow-hidden p-8">
      {/* Restrained artwork-derived ambient glow */}
      <div
        aria-hidden="true"
        className="pointer-events-none absolute h-96 w-96 rounded-full opacity-20 blur-3xl"
        style={{ backgroundColor: track.accentColor || "#38bdf8" }}
      />

      <div className="relative z-10 flex max-w-2xl flex-col items-center text-center">
        <img
          src={track.artworkUrl}
          alt={track.albumTitle}
          className="h-64 w-64 rounded-2xl object-cover shadow-2xl ring-1 ring-white/15"
        />

        <div className="mt-7 space-y-1.5">
          <h1 className="text-2xl font-semibold tracking-tight text-white">
            {track.title}
          </h1>
          <p className="text-sm text-zinc-400">
            {track.artistName} · {track.albumTitle}
          </p>
        </div>

        <div className="mt-5 flex flex-wrap items-center justify-center gap-2 text-xs text-zinc-400">
          <span className="inline-flex items-center gap-1.5 rounded-full border border-sky-500/30 bg-sky-500/10 px-3 py-1 text-sky-300">
            <Sparkles className="h-3.5 w-3.5" />
            Transition: {state.transition}
          </span>
          {track.bpm ? (
            <span className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1 tabular-nums">
              {track.bpm} BPM
            </span>
          ) : null}
          {track.musicalKey ? (
            <span className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1">
              Key {track.musicalKey}
            </span>
          ) : null}
          <span className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1 tabular-nums">
            {formatDuration(state.positionMs)} / {formatDuration(state.durationMs)}
          </span>
        </div>

        {state.flowStatus && (
          <p className="mt-4 text-xs text-sky-300/90">{state.flowStatus}</p>
        )}

        {!state.audioEngineReady && (
          <p className="mt-6 rounded-lg border border-amber-500/20 bg-amber-500/5 px-3.5 py-2 text-xs text-amber-300/90">
            Phase 1 UI Shell: Playback state is managed by Go. Real audio decoding & output
            will be enabled in Phase 4.
          </p>
        )}
      </div>
    </div>
  );
}
