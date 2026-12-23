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
    if (currentIdx < 0) {
      await clearQueue();
      return;
    }
    // Remove upcoming items from the end backward so indices stay valid.
    for (let i = queue.length - 1; i >= upcomingStart; i--) {
      await removeFromQueue(i);
    }
  };

  return (
    <div className="mx-auto w-full max-w-3xl space-y-8 px-6 py-6 pb-12">
      {currentTrack && (
        <section className="space-y-2.5">
          <h2 className="text-xs font-semibold uppercase tracking-widest text-zinc-400">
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

      <section className="space-y-3">
        <div className="flex items-center justify-between">
          <div>
            <h2 className="text-xs font-semibold uppercase tracking-widest text-zinc-400">
              Playing Next
            </h2>
            <p className="mt-0.5 text-xs text-zinc-500">
              {upcoming.length} {upcoming.length === 1 ? "track" : "tracks"} upcoming
            </p>
          </div>

          <div className="flex items-center gap-2">
            <button
              type="button"
              role="switch"
              aria-checked={autoplayEnabled}
              onClick={() => void setAutoplayEnabled(!autoplayEnabled)}
              className={`inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-medium transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#E9B995] ${
                autoplayEnabled
                  ? "border-[#E9B995]/40 bg-[#E9B995]/15 text-[#E9B995]"
                  : "border-white/10 bg-white/[0.04] text-zinc-400 hover:text-zinc-200"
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

            {upcoming.length > 0 && (
              <button
                type="button"
                onClick={() => void handleClearUpcoming()}
                className="inline-flex items-center gap-1.5 rounded-full border border-white/10 bg-white/[0.04] px-3 py-1.5 text-xs font-medium text-zinc-300 transition hover:bg-white/10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-400"
              >
                <Trash2 className="h-3.5 w-3.5" />
                Clear Upcoming
              </button>
            )}
          </div>
        </div>

        {upcoming.length === 0 ? (
          <div className="rounded-xl border border-white/[0.07] bg-white/[0.02] p-8 text-center text-sm text-zinc-500">
            {isDiscovering
              ? "Discovering tracks that match your vibe…"
              : autoplayEnabled
                ? "No upcoming tracks queued. Smart Queue will add recommendations automatically during playback."
                : "No upcoming tracks queued. Add songs from Home, Search, or any playlist."}
          </div>
        ) : (
          <div className="space-y-1">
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
