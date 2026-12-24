import { FileMusic, Play, Shuffle } from "lucide-react";
import type { Track } from "../../services/overtuneClient";
import { TrackRow } from "../ui/TrackRow";
import { Status } from "../../../bindings/overtune/internal/playback/models";

interface LibrarySongsViewProps {
  tracks: Track[];
  isLoading: boolean;
  canReorder: boolean;
  hideTopActions?: boolean;
  emptyTitle: string;
  emptySubtitle: string;
  isLocalEmpty?: boolean;
  currentTrackId?: string;
  playbackStatus: Status;
  onPlayTrack: (track: Track, list: Track[]) => void;
  onShuffleAll: (list: Track[]) => void;
  onToggleLike: (track: Track) => void;
  onAddToQueue: (track: Track) => void;
  onReorder?: (fromIndex: number, toIndex: number) => void;
  onDiscover?: () => void;
}

export function LibrarySongsView({
  tracks,
  isLoading,
  canReorder,
  hideTopActions = false,
  emptyTitle,
  emptySubtitle,
  isLocalEmpty,
  currentTrackId,
  playbackStatus,
  onPlayTrack,
  onShuffleAll,
  onToggleLike,
  onAddToQueue,
  onReorder,
  onDiscover,
}: LibrarySongsViewProps) {
  if (isLoading) {
    return (
      <div className="space-y-2">
        {Array.from({ length: 6 }).map((_, i) => (
          <div
            key={i}
            className="h-14 animate-pulse rounded-xl bg-[#120F0E]"
          />
        ))}
      </div>
    );
  }

  if (tracks.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center rounded-2xl border border-white/[0.06] bg-[#120F0E] p-12 text-center">
        {isLocalEmpty && <FileMusic className="mb-3 h-9 w-9 text-[#6F6661]" />}
        <p className="font-editorial text-xl text-[#F5EDE7]">{emptyTitle}</p>
        <p className="mt-1 max-w-md text-xs text-[#A39891]">{emptySubtitle}</p>
        {onDiscover && (
          <button
            type="button"
            onClick={onDiscover}
            className="mt-4 rounded-full bg-[#F0B994] px-4 py-1.5 text-xs font-semibold text-[#1A120D] transition hover:bg-[#F7C9A6]"
          >
            Discover Music
          </button>
        )}
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {!hideTopActions && (
        <div className="flex items-center gap-2.5">
          <button
            type="button"
            onClick={() => onPlayTrack(tracks[0], tracks)}
            className="inline-flex items-center gap-2 rounded-full bg-[#F0B994] px-4 py-1.5 text-xs font-semibold text-[#1A120D] transition hover:bg-[#F7C9A6]"
          >
            <Play className="h-3.5 w-3.5 fill-current" />
            Play All
          </button>
          <button
            type="button"
            onClick={() => onShuffleAll(tracks)}
            className="inline-flex items-center gap-1.5 rounded-full border border-white/10 bg-[#120F0E] px-3.5 py-1.5 text-xs font-medium text-[#A39891] transition hover:border-[#F0B994]/35 hover:text-[#F5EDE7]"
          >
            <Shuffle className="h-3.5 w-3.5" />
            Shuffle
          </button>
          <span className="font-mono-tech ml-auto text-[11px] text-[#6F6661]">
            {tracks.length} {tracks.length === 1 ? "track" : "tracks"}
          </span>
        </div>
      )}

      <div className="space-y-1">
        {tracks.map((track, idx) => (
          <TrackRow
            key={track.id}
            track={track}
            index={idx}
            totalCount={tracks.length}
            isCurrent={currentTrackId === track.id}
            isPlaying={playbackStatus === Status.StatusPlaying}
            canReorder={canReorder}
            onPlay={(t) => onPlayTrack(t, tracks)}
            onToggleLike={() => onToggleLike(track)}
            onAddToQueue={() => onAddToQueue(track)}
            onMoveUp={
              canReorder && onReorder && idx > 0
                ? () => onReorder(idx, idx - 1)
                : undefined
            }
            onMoveDown={
              canReorder && onReorder && idx < tracks.length - 1
                ? () => onReorder(idx, idx + 1)
                : undefined
            }
            onDragReorder={canReorder ? onReorder : undefined}
          />
        ))}
      </div>
    </div>
  );
}
