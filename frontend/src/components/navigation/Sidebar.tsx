import {
  Compass,
  Disc3,
  FileMusic,
  Heart,
  Home,
  Library,
  ListMusic,
  MessageSquareQuote,
  Mic2,
  Search,
  Settings,
  Sparkles,
  ListVideo,
} from "lucide-react";
import { useUIStore, type NavPage } from "../../stores/uiStore";

interface NavItem {
  id: NavPage;
  label: string;
  icon: typeof Home;
}

const DISCOVER_NAV: NavItem[] = [
  { id: "home", label: "Home", icon: Home },
  { id: "explore", label: "Explore", icon: Compass },
  { id: "search", label: "Search", icon: Search },
];

const LIBRARY_NAV: NavItem[] = [
  { id: "library", label: "Library", icon: Library },
  { id: "playlists", label: "Playlists", icon: ListVideo },
  { id: "liked", label: "Liked Songs", icon: Heart },
  { id: "albums", label: "Albums", icon: Disc3 },
  { id: "artists", label: "Artists", icon: Mic2 },
  { id: "local", label: "Local Music", icon: FileMusic },
];

const PLAYER_NAV: NavItem[] = [
  { id: "now-playing", label: "Now Playing", icon: Sparkles },
  { id: "queue", label: "Queue", icon: ListMusic },
  { id: "lyrics", label: "Lyrics", icon: MessageSquareQuote },
];

export function Sidebar() {
  const activePage = useUIStore((s) => s.activePage);
  const navigate = useUIStore((s) => s.navigate);

  const renderItem = (item: NavItem) => {
    const Icon = item.icon;
    const isActive = activePage === item.id;
    return (
      <button
        key={item.id}
        type="button"
        onClick={() => navigate(item.id)}
        className={`wails-no-drag group flex w-full items-center gap-3 rounded-lg px-3 py-1.5 text-sm font-medium transition-colors ${
          isActive
            ? "bg-white/10 text-white"
            : "text-zinc-400 hover:bg-white/[0.05] hover:text-zinc-200"
        }`}
      >
        <Icon
          className={`h-4 w-4 transition-colors ${
            isActive ? "text-sky-400" : "text-zinc-500 group-hover:text-zinc-300"
          }`}
        />
        <span>{item.label}</span>
      </button>
    );
  };

  return (
    <aside className="flex h-full w-60 shrink-0 flex-col border-r border-white/[0.07] bg-[#0d0f15]/90 select-none">
      {/* macOS traffic-light safe area + draggable header */}
      <div className="wails-drag flex h-12 items-center justify-end px-4 pt-2">
        <span className="inline-flex items-center gap-1.5 rounded-full border border-white/[0.08] bg-white/[0.03] px-2.5 py-0.5 text-[11px] font-medium tracking-wide text-zinc-400">
          <Sparkles className="h-3 w-3 text-sky-400" />
          OVERTUNE
        </span>
      </div>

      <div className="flex flex-1 flex-col gap-5 overflow-y-auto px-3 py-3">
        <nav aria-label="Discover" className="space-y-0.5">
          <p className="px-3 pb-1 text-[11px] font-semibold uppercase tracking-wider text-zinc-500">
            Discover
          </p>
          {DISCOVER_NAV.map(renderItem)}
        </nav>

        <nav aria-label="Library" className="space-y-0.5">
          <p className="px-3 pb-1 text-[11px] font-semibold uppercase tracking-wider text-zinc-500">
            Library
          </p>
          {LIBRARY_NAV.map(renderItem)}
        </nav>

        <nav aria-label="Player" className="space-y-0.5">
          <p className="px-3 pb-1 text-[11px] font-semibold uppercase tracking-wider text-zinc-500">
            Playback
          </p>
          {PLAYER_NAV.map(renderItem)}
        </nav>
      </div>

      <div className="border-t border-white/[0.07] p-3 space-y-2">
        {renderItem({ id: "settings", label: "Settings", icon: Settings })}
      </div>
    </aside>
  );
}
