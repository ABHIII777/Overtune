import { useQuery } from "@tanstack/react-query";
import { MessageSquareQuote } from "lucide-react";
import { usePlayback } from "../hooks/usePlayback";
import { overtuneClient } from "../services/overtuneClient";
import { highResArtwork } from "../utils/format";
import { useUIStore } from "../stores/uiStore";

export function LyricsPage() {
  const { state, seek } = usePlayback();
  const navigate = useUIStore((s) => s.navigate);
  const track = state.currentTrack;

  const { data: lyrics, isLoading } = useQuery({
    queryKey: ["lyrics", track?.id],
    queryFn: () => overtuneClient.getLyrics(track!.id),
    enabled: Boolean(track?.id),
  });

  if (!track) {
    return (
      <div className="flex h-full flex-col items-center justify-center p-6 text-center">
        <MessageSquareQuote className="h-12 w-12 text-zinc-700" />
        <h2 className="mt-4 text-lg font-medium text-zinc-200">No active track</h2>
        <p className="mt-1 max-w-sm text-sm text-zinc-500">
          Select a track to view synchronized or plain lyrics.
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

  const lines = lyrics?.lines ?? [];
  const activeLineIdx = lines.reduce((acc, line, idx) => {
    return state.positionMs >= line.timeMs ? idx : acc;
  }, 0);

  return (
    <div className="mx-auto max-w-2xl space-y-8 p-8 pb-16">
      <div className="flex items-center gap-4">
        <img
          src={highResArtwork(track.artworkUrl)}
          alt={track.albumTitle}
          className="h-14 w-14 rounded-lg object-cover ring-1 ring-white/10"
        />
        <div>
          <h1 className="text-xl font-semibold">{track.title}</h1>
          <p className="text-sm text-zinc-400">
            {track.artistName} · {track.albumTitle}
          </p>
        </div>
      </div>

      {isLoading ? (
        <p className="text-sm text-zinc-500">Loading lyrics...</p>
      ) : !lyrics?.available ? (
        <div className="rounded-xl border border-white/[0.07] bg-white/[0.02] p-8 text-center">
          <p className="text-sm font-medium text-zinc-300">Lyrics unavailable</p>
          <p className="mt-1 text-xs text-zinc-500">
            No cached or sidecar (.lrc) lyrics were found for this track. Playback
            continues normally.
          </p>
        </div>
      ) : lyrics.isSynced && lines.length > 0 ? (
        <div className="space-y-5 py-4">
          {lines.map((line, idx) => {
            const isActive = idx === activeLineIdx;
            return (
              <button
                key={`${line.timeMs}-${idx}`}
                type="button"
                onClick={() => void seek(line.timeMs)}
                className={`block w-full text-left text-2xl font-semibold tracking-tight transition-all ${
                  isActive
                    ? "scale-[1.01] text-white"
                    : "text-zinc-600 hover:text-zinc-400"
                }`}
              >
                {line.text}
              </button>
            );
          })}
        </div>
      ) : (
        <pre className="whitespace-pre-wrap font-sans text-base leading-relaxed text-zinc-300">
          {lyrics.plainLyrics}
        </pre>
      )}
    </div>
  );
}
