import { ArrowDown, ArrowUp, Trash2, X } from "lucide-react";
import { usePlayback } from "../hooks/usePlayback";
import { formatDuration } from "../utils/format";

export function QueuePage() {
  const { state, playQueueIndex, reorderQueue, removeFromQueue, clearQueue } = usePlayback();
  const queue = state.queue ?? [];

  return (
    <div className="space-y-6 p-6 pb-10">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Queue</h1>
          <p className="mt-1 text-xs text-zinc-500">
            {queue.length} {queue.length === 1 ? "track" : "tracks"} · Persisted in SQLite
          </p>
        </div>

        {queue.length > 0 && (
          <button
            type="button"
            onClick={() => void clearQueue()}
            className="inline-flex items-center gap-1.5 rounded-lg border border-white/10 bg-white/[0.03] px-3 py-1.5 text-xs font-medium text-zinc-300 transition hover:bg-white/[0.08]"
          >
            <Trash2 className="h-3.5 w-3.5" />
            Clear Queue
          </button>
        )}
      </div>

      {queue.length === 0 ? (
        <div className="rounded-xl border border-white/[0.06] bg-white/[0.02] p-8 text-center text-sm text-zinc-500">
          Your queue is empty. Play or queue tracks from Home or Search.
        </div>
      ) : (
        <div className="space-y-1">
          {queue.map((track, idx) => {
            const isCurrent = idx === state.queueIndex;
            return (
              <div
                key={`${track.id}-${idx}`}
                className={`group flex items-center gap-3 rounded-lg px-3 py-2 transition-colors ${
                  isCurrent ? "bg-white/[0.08]" : "hover:bg-white/[0.04]"
                }`}
              >
                <span className="w-5 text-center text-xs tabular-nums text-zinc-500">
                  {idx + 1}
                </span>
                <img
                  src={track.artworkUrl}
                  alt={track.albumTitle}
                  className="h-9 w-9 rounded object-cover"
                />
                <button
                  type="button"
                  onClick={() => void playQueueIndex(idx)}
                  className="min-w-0 flex-1 text-left"
                >
                  <p
                    className={`truncate text-sm font-medium ${
                      isCurrent ? "text-sky-400" : "text-zinc-100"
                    }`}
                  >
                    {track.title}
                  </p>
                  <p className="truncate text-xs text-zinc-400">{track.artistName}</p>
                </button>
                <span className="text-xs tabular-nums text-zinc-500">
                  {formatDuration(track.durationMs)}
                </span>
                <button
                  type="button"
                  disabled={idx === 0}
                  onClick={() => void reorderQueue(idx, idx - 1)}
                  aria-label={`Move ${track.title} up`}
                  className="rounded p-1 text-zinc-500 opacity-0 transition group-hover:opacity-100 hover:bg-white/10 hover:text-zinc-200 disabled:opacity-20"
                >
                  <ArrowUp className="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  disabled={idx === queue.length - 1}
                  onClick={() => void reorderQueue(idx, idx + 1)}
                  aria-label={`Move ${track.title} down`}
                  className="rounded p-1 text-zinc-500 opacity-0 transition group-hover:opacity-100 hover:bg-white/10 hover:text-zinc-200 disabled:opacity-20"
                >
                  <ArrowDown className="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  onClick={() => void removeFromQueue(idx)}
                  aria-label={`Remove ${track.title} from queue`}
                  className="rounded p-1 text-zinc-500 opacity-0 transition group-hover:opacity-100 hover:bg-white/10 hover:text-zinc-200"
                >
                  <X className="h-4 w-4" />
                </button>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
