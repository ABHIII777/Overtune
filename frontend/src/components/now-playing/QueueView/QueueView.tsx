import { Trash2 } from "lucide-react";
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
  } = usePlayback();

  const queue = state.queue ?? [];
  const currentIdx = state.queueIndex;
  const currentTrack = state.currentTrack;
  const isPlaying = state.status === Status.StatusPlaying;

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

        {upcoming.length === 0 ? (
          <div className="rounded-xl border border-white/[0.07] bg-white/[0.02] p-8 text-center text-sm text-zinc-500">
            No upcoming tracks queued. Add songs from Home, Search, or any playlist.
          </div>
        ) : (
          <div className="space-y-1">
            {upcoming.map((track, offset) => {
              const realIdx = upcomingStart + offset;
              return (
                <QueueTrack
                  key={`${track.id}-${realIdx}`}
                  track={track}
                  displayIndex={offset}
                  realIndex={realIdx}
                  isFirst={offset === 0}
                  isLast={offset === upcoming.length - 1}
                  onPlay={(idx) => void playQueueIndex(idx)}
                  onMove={(from, to) => void reorderQueue(from, to)}
                  onRemove={(idx) => void removeFromQueue(idx)}
                />
              );
            })}
          </div>
        )}
      </section>
    </div>
  );
}
