import { MessageSquareQuote } from "lucide-react";

interface LyricsEmptyStateProps {
  loading?: boolean;
  error?: string | null;
}

export function LyricsEmptyState({ loading, error }: LyricsEmptyStateProps) {
  if (loading) {
    return (
      <div className="space-y-4 py-10">
        {Array.from({ length: 6 }).map((_, i) => (
          <div
            key={i}
            className="h-7 animate-pulse rounded-lg bg-white/[0.06]"
            style={{ width: `${55 + ((i * 13) % 35)}%` }}
          />
        ))}
      </div>
    );
  }

  if (error) {
    return (
      <div className="my-8 rounded-2xl border border-rose-500/25 bg-rose-500/10 p-8 text-center">
        <MessageSquareQuote className="mx-auto h-9 w-9 text-rose-300/80" />
        <p className="mt-3 text-sm font-medium text-rose-200">
          Could not load lyrics
        </p>
        <p className="mt-1 text-xs text-rose-300/80">{error}</p>
      </div>
    );
  }

  return (
    <div className="my-8 rounded-2xl border border-white/[0.07] bg-white/[0.02] p-10 text-center">
      <MessageSquareQuote className="mx-auto h-9 w-9 text-zinc-600" />
      <p className="mt-3 text-sm font-medium text-zinc-300">
        Lyrics unavailable for this track
      </p>
      <p className="mt-1 text-xs text-zinc-500">
        No synchronized provider lyrics or local .lrc sidecar file was found.
      </p>
    </div>
  );
}
