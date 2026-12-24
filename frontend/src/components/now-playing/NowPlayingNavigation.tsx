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
      className="inline-flex items-center gap-1 rounded-full border border-white/[0.08] bg-[#120F0E]/75 p-1 shadow-[0_8px_24px_rgba(0,0,0,0.4)] backdrop-blur-xl"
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
            className={`inline-flex items-center gap-1.5 rounded-full px-3.5 py-1.5 text-xs font-medium transition-all focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#E9B995] ${
              isActive
                ? "bg-[#E9B995] text-[#090909] shadow-sm"
                : "text-[#92908D] hover:text-[#F2E9DF]"
            }`}
          >
            <Icon className="h-3.5 w-3.5" />
            <span>{tab.label}</span>
            {tab.id === "queue" && upcomingCount > 0 && (
              <span
                className={`rounded-full px-1.5 py-0.2 text-[10px] tabular-nums ${
                  isActive
                    ? "bg-[#090909]/15 text-[#090909]"
                    : "bg-white/[0.08] text-[#F2E9DF]"
                }`}
              >
                {upcomingCount}
              </span>
            )}
            {tab.id === "lyrics" && hasSyncedLyrics && (
              <span
                aria-hidden="true"
                className={`h-1.5 w-1.5 rounded-full ${
                  isActive ? "bg-[#090909]" : "bg-[#E9B995]"
                }`}
              />
            )}
          </button>
        );
      })}
    </nav>
  );
}
