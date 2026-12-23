import { useEffect } from "react";
import { useQuery } from "@tanstack/react-query";
import { Disc3 } from "lucide-react";
import { NowPlayingNavigation, type NowPlayingTab } from "./NowPlayingNavigation";
import { PlayerView } from "./PlayerView/PlayerView";
import { QueueView } from "./QueueView/QueueView";
import { LyricsView } from "./LyricsView/LyricsView";
import { usePlayback } from "../../hooks/usePlayback";
import { useUIStore } from "../../stores/uiStore";
import { overtuneClient } from "../../services/overtuneClient";
import { highResArtwork } from "../../utils/format";

interface NowPlayingLayoutProps {
  activeTab: NowPlayingTab;
}

export function NowPlayingLayout({ activeTab }: NowPlayingLayoutProps) {
  const { state } = usePlayback();
  const navigate = useUIStore((s) => s.navigate);
  const track = state.currentTrack;

  const { data: lyrics } = useQuery({
    queryKey: ["lyrics", track?.id],
    queryFn: () => overtuneClient.getLyrics(track!.id),
    enabled: Boolean(track?.id),
  });

  const queue = state.queue ?? [];
  const upcomingCount =
    state.queueIndex >= 0
      ? Math.max(0, queue.length - (state.queueIndex + 1))
      : queue.length;
  const hasSyncedLyrics = Boolean(lyrics?.available && lyrics?.isSynced);

  const selectTab = (tab: NowPlayingTab) => {
    if (tab === "player") navigate("now-playing");
    else if (tab === "queue") navigate("queue");
    else navigate("lyrics");
  };

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (
        e.target instanceof HTMLInputElement ||
        e.target instanceof HTMLTextAreaElement
      ) {
        return;
      }
      if ((e.metaKey || e.ctrlKey) && e.key === "1") {
        e.preventDefault();
        selectTab("player");
      } else if ((e.metaKey || e.ctrlKey) && e.key === "2") {
        e.preventDefault();
        selectTab("queue");
      } else if ((e.metaKey || e.ctrlKey) && e.key === "3") {
        e.preventDefault();
        selectTab("lyrics");
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  });

  if (!track && activeTab !== "queue") {
    return (
      <div className="flex h-full flex-col items-center justify-center p-8 text-center">
        <Disc3 className="h-12 w-12 text-zinc-700" />
        <h2 className="mt-4 text-lg font-medium text-zinc-200">
          Nothing playing yet
        </h2>
        <p className="mt-1 max-w-sm text-sm text-zinc-500">
          Pick a track from Home or Search to open the Now Playing experience.
        </p>
        <div className="mt-5 flex items-center gap-2">
          <button
            type="button"
            onClick={() => navigate("home")}
            className="rounded-full bg-white px-4 py-2 text-xs font-medium text-zinc-950 transition hover:bg-zinc-200"
          >
            Browse Home
          </button>
          <NowPlayingNavigation
            activeTab={activeTab}
            onSelectTab={selectTab}
            upcomingCount={upcomingCount}
            hasSyncedLyrics={hasSyncedLyrics}
          />
        </div>
      </div>
    );
  }

  const art = track ? highResArtwork(track.artworkUrl) : "";

  return (
    <div className="relative flex min-h-full flex-col overflow-hidden">
      {/* Subtle Apple Music-inspired artwork ambient backdrop */}
      {art && (
        <div
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 overflow-hidden"
        >
          <img
            src={art}
            alt=""
            className="h-full w-full scale-125 object-cover opacity-[0.14] blur-3xl saturate-150 transition-opacity duration-700"
          />
          <div className="absolute inset-0 bg-gradient-to-b from-[var(--surface-base)]/60 via-[var(--surface-base)]/75 to-[var(--surface-base)]" />
        </div>
      )}

      {/* Unified Top Segmented Switcher */}
      <div className="relative z-10 flex items-center justify-center pt-4 pb-2">
        <NowPlayingNavigation
          activeTab={activeTab}
          onSelectTab={selectTab}
          upcomingCount={upcomingCount}
          hasSyncedLyrics={hasSyncedLyrics}
        />
      </div>

      {/* Active View */}
      <div className="relative z-10 flex-1 overflow-y-auto">
        {activeTab === "player" && <PlayerView />}
        {activeTab === "queue" && <QueueView />}
        {activeTab === "lyrics" && <LyricsView />}
      </div>
    </div>
  );
}
