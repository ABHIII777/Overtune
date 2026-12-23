import { Disc3, ListMusic, MessageSquareQuote } from "lucide-react";

export type NowPlayingTab = "player" | "queue" | "lyrics";

interface NowPlayingNavigationProps {
  activeTab: NowPlayingTab;
  onSelectTab: (tab: NowPlayingTab) => void;
  upcomingCount: number;
  hasSyncedLyrics: boolean;
}

const TABS: Array<{
  id: NowPlayingTab;
  label: string;
  icon: typeof Disc3;
}> = [
  { id: "player", label: "Player", icon: Disc3 },
  { id: "queue", label: "Queue", icon: ListMusic },
  { id: "lyrics", label: "Lyrics", icon: MessageSquareQuote },
];

export function NowPlayingNavigation({
  activeTab,
  onSelectTab,
  upcomingCount,
  hasSyncedLyrics,
}: NowPlayingNavigationProps) {
  return (
    <nav
      aria-label="Now Playing views"
      role="tablist"
      className="inline-flex items-center gap-1 rounded-full border border-white/10 bg-white/[0.04] p-1 backdrop-blur-md"
    >
      {TABS.map((tab) => {
        const Icon = tab.icon;
        const isActive = activeTab === tab.id;
        return (
          <button
            key={tab.id}
            type="button"
            role="tab"
            aria-selected={isActive}
            onClick={() => onSelectTab(tab.id)}
            className={`inline-flex items-center gap-1.5 rounded-full px-3.5 py-1.5 text-xs font-medium transition-all focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-400 ${
              isActive
                ? "bg-white text-zinc-950 shadow-sm"
                : "text-zinc-400 hover:text-zinc-100"
            }`}
          >
            <Icon className="h-3.5 w-3.5" />
            <span>{tab.label}</span>
            {tab.id === "queue" && upcomingCount > 0 && (
              <span
                className={`rounded-full px-1.5 py-0.2 text-[10px] tabular-nums ${
                  isActive
                    ? "bg-zinc-950/10 text-zinc-800"
                    : "bg-white/10 text-zinc-300"
                }`}
              >
                {upcomingCount}
              </span>
            )}
            {tab.id === "lyrics" && hasSyncedLyrics && (
              <span
                aria-hidden="true"
                className={`h-1.5 w-1.5 rounded-full ${
                  isActive ? "bg-sky-500" : "bg-sky-400/80"
                }`}
              />
            )}
          </button>
        );
      })}
    </nav>
  );
}
