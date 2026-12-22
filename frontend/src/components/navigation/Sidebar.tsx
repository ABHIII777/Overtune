import {
  Disc3,
  Heart,
  Home,
  Library,
  ListMusic,
  Search,
  Settings,
  Sparkles,
} from "lucide-react";
import { useUIStore, type NavPage } from "../../stores/uiStore";

interface NavItem {
  id: NavPage;
  label: string;
  icon: typeof Home;
}

const PRIMARY_NAV: NavItem[] = [
  { id: "home", label: "Home", icon: Home },
  { id: "search", label: "Search", icon: Search },
  { id: "library", label: "Library", icon: Library },
];

const COLLECTION_NAV: NavItem[] = [
  { id: "liked", label: "Liked Songs", icon: Heart },
  { id: "queue", label: "Queue", icon: ListMusic },
  { id: "now-playing", label: "Now Playing", icon: Disc3 },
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
        className={`wails-no-drag group flex w-full items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-colors ${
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

      <div className="flex flex-1 flex-col gap-6 overflow-y-auto px-3 py-4">
        <nav aria-label="Primary" className="space-y-1">
          <p className="px-3 pb-1.5 text-[11px] font-semibold uppercase tracking-wider text-zinc-500">
            Discover
          </p>
          {PRIMARY_NAV.map(renderItem)}
        </nav>

        <nav aria-label="Collection" className="space-y-1">
          <p className="px-3 pb-1.5 text-[11px] font-semibold uppercase tracking-wider text-zinc-500">
            Collection
          </p>
          {COLLECTION_NAV.map(renderItem)}
        </nav>
      </div>

      <div className="border-t border-white/[0.07] p-3 space-y-2">
        {renderItem({ id: "settings", label: "Settings", icon: Settings })}
        <div className="rounded-lg border border-white/[0.06] bg-white/[0.02] px-3 py-2 text-[11px] leading-relaxed text-zinc-500">
          <span className="font-medium text-zinc-400">Phase 1 Foundation</span>
          <br />
          Mock catalog · Audio engine in Phase 4
        </div>
      </div>
    </aside>
  );
}
