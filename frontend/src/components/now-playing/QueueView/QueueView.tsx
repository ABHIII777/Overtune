import { useState } from "react";
import { Sparkles, Trash2 } from "lucide-react";
import { usePlayback } from "../../../hooks/usePlayback";
import { CurrentTrack } from "./CurrentTrack";
import { QueueTrack } from "./QueueTrack";
import { Status } from "../../../../bindings/overtune/internal/playback/models";

export function QueueView() {
  const {
    state,
    togglePlayPause,
    playQueueIndex,
    reorderQueue,
    removeFromQueue,
    clearQueue,
    setAutoplayEnabled,
    dismissRecommendation,
  } = usePlayback();

  const [confirmClear, setConfirmClear] = useState(false);

  const queue = state.queue ?? [];
  const queueMeta = state.queueMeta ?? [];
  const currentIdx = state.queueIndex;
  const currentTrack = state.currentTrack;
  const isPlaying = state.status === Status.StatusPlaying;
  const autoplayEnabled = state.autoplayEnabled ?? true;
  const autoplayStatus = state.autoplayStatus ?? "idle";
  const isDiscovering =
    autoplayStatus === "collecting_context" ||
    autoplayStatus === "generating_candidates" ||
    autoplayStatus === "ranking_candidates" ||
    autoplayStatus === "filling_queue";

  // Separate currently playing track from upcoming tracks (no history shown).
  const upcomingStart = currentIdx >= 0 ? currentIdx + 1 : 0;
  const upcoming = queue.slice(upcomingStart);

  const handleClearUpcoming = async () => {
    setConfirmClear(false);
    if (currentIdx < 0) {
      await clearQueue();
      return;
    }
    for (let i = queue.length - 1; i >= upcomingStart; i--) {
      await removeFromQueue(i);
    }
  };

  return (
    <div className="flex min-h-full w-full flex-col gap-8 px-6 pt-4 pb-16 sm:px-10 lg:px-14">
      {/* Full-Screen Editorial Queue Header */}
      <header className="flex flex-col gap-4 border-b border-white/[0.08] pb-6 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <p className="text-[10.5px] font-semibold uppercase tracking-[0.26em] text-[#F0B994]">
            Listening Session
          </p>
          <div className="mt-1 flex flex-wrap items-baseline gap-3">
            <h1 className="font-display text-3xl font-medium tracking-tight text-[#F5EDE7] sm:text-4xl">
              Queue
            </h1>
            <span className="font-mono-tech text-xs text-[#A39891]">
              {upcoming.length} {upcoming.length === 1 ? "track" : "tracks"} up next
            </span>
          </div>
          <p className="mt-1 text-sm text-[#A39891]">
            Up next in your listening session
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <button
            type="button"
            role="switch"
            aria-checked={autoplayEnabled}
            onClick={() => void setAutoplayEnabled(!autoplayEnabled)}
            className={`inline-flex items-center gap-1.5 rounded-full border px-3.5 py-2 text-xs font-medium transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#F0B994] ${
              autoplayEnabled
                ? "border-[#F0B994]/40 bg-[#F0B994]/15 text-[#F0B994]"
                : "border-white/[0.1] bg-white/[0.04] text-[#A39891] hover:text-[#F5EDE7]"
            }`}
          >
            <Sparkles className="h-3.5 w-3.5" />
            <span>
              {isDiscovering
                ? "Finding Next…"
                : autoplayEnabled
                  ? "Smart Queue On"
                  : "Smart Queue Off"}
            </span>
          </button>

          {upcoming.length > 0 &&
            (confirmClear ? (
              <div className="inline-flex items-center gap-1.5">
                <button
                  type="button"
                  onClick={() => void handleClearUpcoming()}
                  className="rounded-full border border-rose-500/40 bg-rose-500/20 px-3.5 py-2 text-xs font-medium text-rose-200 transition hover:bg-rose-500/30 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-rose-400"
                >
                  Confirm Clear
                </button>
                <button
                  type="button"
                  onClick={() => setConfirmClear(false)}
                  className="rounded-full border border-white/[0.1] bg-white/[0.04] px-3 py-2 text-xs font-medium text-[#A39891] transition hover:text-[#F5EDE7]"
                >
                  Cancel
                </button>
              </div>
            ) : (
              <button
                type="button"
                onClick={() => setConfirmClear(true)}
                className="inline-flex items-center gap-1.5 rounded-full border border-white/[0.1] bg-white/[0.04] px-3.5 py-2 text-xs font-medium text-[#F5EDE7]/80 transition hover:bg-white/[0.08] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#F0B994]"
              >
                <Trash2 className="h-3.5 w-3.5" />
                Clear Upcoming
              </button>
            ))}
        </div>
      </header>

      {/* Currently Playing Focal Section */}
      {currentTrack && (
        <section aria-label="Playing Now" className="space-y-3">
          <h2 className="text-[11px] font-semibold uppercase tracking-[0.22em] text-[#A39891]">
            Playing Now
          </h2>
          <CurrentTrack
            track={currentTrack}
            isPlaying={isPlaying}
            isBuffering={Boolean(state.buffering)}
            onTogglePlayPause={() => void togglePlayPause()}
          />
        </section>
      )}

      {/* Upcoming Queue Section */}
      <section aria-label="Up Next" className="flex-1 space-y-3">
        <div className="flex items-baseline justify-between">
          <h2 className="text-[11px] font-semibold uppercase tracking-[0.22em] text-[#A39891]">
            Up Next
          </h2>
        </div>

        {upcoming.length === 0 ? (
          <div className="rounded-2xl border border-white/[0.07] bg-white/[0.02] p-10 text-center text-sm text-[#A39891]">
            {isDiscovering
              ? "Discovering tracks that match your vibe…"
              : autoplayEnabled
                ? "No upcoming tracks queued. Smart Queue will add recommendations automatically during playback."
                : "No upcoming tracks queued. Add songs from Home, Search, or any playlist."}
          </div>
        ) : (
          <div className="divide-y divide-white/[0.05]">
            {upcoming.map((track, offset) => {
              const realIdx = upcomingStart + offset;
              const meta = queueMeta[realIdx];
              const isRecommended = meta?.source === "smart_queue";
              return (
                <QueueTrack
                  key={`${track.id}-${realIdx}`}
                  track={track}
                  displayIndex={offset}
                  realIndex={realIdx}
                  isFirst={offset === 0}
                  isLast={offset === upcoming.length - 1}
                  isNext={offset === 0}
                  isRecommended={isRecommended}
                  recommendReason={meta?.reason}
                  onPlay={(idx) => void playQueueIndex(idx)}
                  onMove={(from, to) => void reorderQueue(from, to)}
                  onRemove={(idx) => void removeFromQueue(idx)}
                  onDismissRecommendation={
                    isRecommended
                      ? (idx) => void dismissRecommendation(track, idx)
                      : undefined
                  }
                />
              );
            })}
          </div>
        )}
      </section>
    </div>
  );
}
