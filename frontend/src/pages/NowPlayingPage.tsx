import { useEffect, useState } from "react";
import { Disc3, Radio, Sparkles } from "lucide-react";
import { usePlayback } from "../hooks/usePlayback";
import { overtuneClient } from "../services/overtuneClient";
import { useUIStore } from "../stores/uiStore";
import { formatDuration, highResArtwork } from "../utils/format";

const EMPTY_BANDS = Array.from({ length: 12 }, () => 0.08);

export function NowPlayingPage() {
  const { state } = usePlayback();
  const navigate = useUIStore((s) => s.navigate);
  const [bands, setBands] = useState<number[]>(EMPTY_BANDS);
  const [radioStatus, setRadioStatus] = useState<string | null>(null);
  const track = state.currentTrack;

  useEffect(() => {
    return overtuneClient.subscribeAudioLevels((levels) => {
      if (levels.bands && levels.bands.length === 12) {
        setBands(levels.bands.map((b) => Math.max(0.08, Math.min(1, b))));
      }
    });
  }, []);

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

  const handleStartRadio = async () => {
    setRadioStatus("Starting radio...");
    try {
      await overtuneClient.startTrackRadio(track);
      setRadioStatus("Radio queue loaded");
    } catch (err) {
      setRadioStatus(`Radio unavailable: ${String(err)}`);
    }
  };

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
          src={highResArtwork(track.artworkUrl)}
          alt={track.albumTitle}
          className="h-64 w-64 rounded-2xl object-cover shadow-2xl ring-1 ring-white/15"
        />

        {/* Real-time 12-band spectrum visualizer */}
        <div
          aria-label="Audio spectrum"
          className="mt-5 flex h-8 items-end justify-center gap-1"
        >
          {bands.map((val, idx) => (
            <span
              key={idx}
              className="w-1.5 rounded-full bg-sky-400/75 transition-all duration-75"
              style={{ height: `${Math.round(val * 32)}px` }}
            />
          ))}
        </div>

        <div className="mt-5 space-y-1.5">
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
          {track.sourceType === "youtube" && (
            <button
              type="button"
              onClick={() => void handleStartRadio()}
              className="inline-flex items-center gap-1.5 rounded-full border border-white/15 bg-white/[0.05] px-3 py-1 text-zinc-200 transition hover:bg-white/10"
            >
              <Radio className="h-3.5 w-3.5 text-sky-400" />
              Start Radio
            </button>
          )}
        </div>

        {radioStatus && (
          <p className="mt-3 text-xs text-zinc-400">{radioStatus}</p>
        )}

        {state.flowStatus && (
          <p className="mt-3 text-xs text-sky-300/90">{state.flowStatus}</p>
        )}
      </div>
    </div>
  );
}
