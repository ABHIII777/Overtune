import { useEffect, useRef, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { ArrowDownCircle } from "lucide-react";
import { usePlayback } from "../../../hooks/usePlayback";
import { overtuneClient } from "../../../services/overtuneClient";
import { LyricsHeader } from "./LyricsHeader";
import { LyricsLine } from "./LyricsLine";
import { LyricsEmptyState } from "./LyricsEmptyState";
import { Status } from "../../../../bindings/overtune/internal/playback/models";

export function LyricsView() {
  const { state, seek } = usePlayback();
  const track = state.currentTrack;

  const {
    data: lyrics,
    isLoading,
    isError,
    error,
  } = useQuery({
    queryKey: ["lyrics", track?.id],
    queryFn: () => overtuneClient.getLyrics(track!.id),
    enabled: Boolean(track?.id),
  });

  const [manualScroll, setManualScroll] = useState(false);
  const activeLineRef = useRef<HTMLButtonElement | null>(null);
  const containerRef = useRef<HTMLDivElement | null>(null);

  const lines = lyrics?.lines ?? [];
  const isSynced = Boolean(lyrics?.isSynced && lines.length > 0);
  const activeLineIdx = isSynced
    ? lines.reduce((acc, line, idx) => {
        return state.positionMs >= line.timeMs ? idx : acc;
      }, 0)
    : -1;

  // Reset manual scroll pause when track changes.
  useEffect(() => {
    setManualScroll(false);
  }, [track?.id]);

  // Auto-scroll to the active synchronized lyric line unless user is manually browsing.
  useEffect(() => {
    if (!isSynced || manualScroll) return;
    const el = activeLineRef.current;
    if (el && typeof el.scrollIntoView === "function") {
      el.scrollIntoView({ behavior: "smooth", block: "center" });
    }
  }, [activeLineIdx, isSynced, manualScroll]);

  if (!track) return null;

  const isPlaying = state.status === Status.StatusPlaying;

  return (
    <div
      ref={containerRef}
      onWheel={() => {
        if (isSynced && !manualScroll) setManualScroll(true);
      }}
      onTouchStart={() => {
        if (isSynced && !manualScroll) setManualScroll(true);
      }}
      className="relative mx-auto flex h-full w-full max-w-3xl flex-col px-6 py-6 pb-16"
    >
      <LyricsHeader
        track={track}
        isPlaying={isPlaying}
        isSynced={isSynced}
        hasLyrics={Boolean(lyrics?.available)}
      />

      {isLoading ? (
        <LyricsEmptyState loading />
      ) : isError ? (
        <LyricsEmptyState
          error={error instanceof Error ? error.message : String(error)}
        />
      ) : !lyrics?.available ? (
        <LyricsEmptyState />
      ) : isSynced ? (
        <div className="space-y-4 py-8">
          {lines.map((line, idx) => {
            const status =
              idx === activeLineIdx
                ? "active"
                : idx < activeLineIdx
                  ? "past"
                  : "upcoming";
            return (
              <LyricsLine
                key={`${line.timeMs}-${idx}`}
                ref={status === "active" ? activeLineRef : undefined}
                text={line.text}
                timeMs={line.timeMs}
                status={status}
                onSeek={(ms) => {
                  setManualScroll(false);
                  void seek(ms);
                }}
              />
            );
          })}
        </div>
      ) : (
        <div className="py-6">
          <pre className="whitespace-pre-wrap font-sans text-lg leading-relaxed text-zinc-200">
            {lyrics.plainLyrics}
          </pre>
        </div>
      )}

      {isSynced && manualScroll && (
        <div className="sticky bottom-6 mt-auto flex justify-center pt-4">
          <button
            type="button"
            onClick={() => {
              setManualScroll(false);
              activeLineRef.current?.scrollIntoView({
                behavior: "smooth",
                block: "center",
              });
            }}
            className="inline-flex items-center gap-2 rounded-full border border-white/15 bg-zinc-900/90 px-4 py-2 text-xs font-medium text-white shadow-xl backdrop-blur-md transition hover:bg-zinc-800 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-400"
          >
            <ArrowDownCircle className="h-4 w-4 text-sky-400" />
            Sync to Active Line
          </button>
        </div>
      )}
    </div>
  );
}
