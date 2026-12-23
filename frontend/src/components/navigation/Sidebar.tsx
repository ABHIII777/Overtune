import { useQuery } from "@tanstack/react-query";
import {
  Compass,
  Disc3,
  FileMusic,
  Heart,
  Home,
  Library,
  ListMusic,
  ListVideo,
  MessageSquareQuote,
  Mic2,
  Plus,
  Search,
  Settings,
  Sparkles,
} from "lucide-react";
import { overtuneClient } from "../../services/overtuneClient";
import { useUIStore, type NavPage } from "../../stores/uiStore";
import { highResArtwork } from "../../utils/format";

interface NavItem {
  id: NavPage;
  label: string;
  icon: typeof Home;
}

const PRIMARY_NAV: NavItem[] = [
  { id: "home", label: "Home", icon: Home },
  { id: "explore", label: "Explore", icon: Compass },
  { id: "search", label: "Search", icon: Search },
  { id: "library", label: "Your Library", icon: Library },
  { id: "liked", label: "Liked Songs", icon: Heart },
  { id: "playlists", label: "Playlists", icon: ListVideo },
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
  const selectedId = useUIStore((s) => s.selectedId);
  const navigate = useUIStore((s) => s.navigate);

  const { data: userPlaylistsRaw } = useQuery({
    queryKey: ["library", "playlists"],
    queryFn: () => overtuneClient.listUserPlaylists(),
  });
  const userPlaylists = userPlaylistsRaw ?? [];

  const renderItem = (item: NavItem) => {
    const Icon = item.icon;
    const isActive = activePage === item.id;
    return (
      <button
        key={item.id}
        type="button"
        onClick={() => navigate(item.id)}
        className={`wails-no-drag group flex w-full items-center gap-3 rounded-lg px-3 py-1.5 text-[13px] font-medium transition-colors ${
          isActive
            ? "bg-[#201A15] text-[#F2E9DF]"
            : "text-[#92908D] hover:bg-white/[0.04] hover:text-[#F2E9DF]"
        }`}
      >
        <Icon
          className={`h-4 w-4 shrink-0 transition-colors ${
            isActive
              ? "text-[#E9B995]"
              : "text-[#686664] group-hover:text-[#F2E9DF]"
          }`}
        />
        <span className="truncate">{item.label}</span>
      </button>
    );
  };

  return (
    <aside className="flex h-full w-60 shrink-0 flex-col border-r border-[var(--border-subtle)] bg-[#0D0D0D] select-none">
      {/* macOS traffic-light safe area + Midnight-style Overtune brand */}
      <div className="wails-drag flex h-14 items-center justify-end px-4 pt-2">
        <button
          type="button"
          onClick={() => navigate("home")}
          className="wails-no-drag flex items-center gap-2 text-[#F2E9DF] transition hover:opacity-85"
        >
          <Sparkles className="h-3.5 w-3.5 text-[#E9B995]" />
          <span className="text-[11px] font-semibold tracking-[0.28em] text-[#F2E9DF]">
            OVERTUNE
          </span>
        </button>
      </div>

      <div className="flex flex-1 flex-col gap-5 overflow-y-auto px-3 py-2">
        <nav aria-label="Primary" className="space-y-0.5">
          {PRIMARY_NAV.map(renderItem)}
        </nav>

        <nav aria-label="Playback" className="space-y-0.5">
          <p className="px-3 pb-1 text-[10px] font-semibold uppercase tracking-[0.16em] text-[#686664]">
            Playback
          </p>
          {PLAYER_NAV.map(renderItem)}
        </nav>

        {/* Your Playlists section matching Midnight sidebar */}
        <section aria-label="Your Playlists" className="space-y-1.5">
          <div className="flex items-center justify-between px-3">
            <p className="text-[10px] font-semibold uppercase tracking-[0.16em] text-[#686664]">
              Your Playlists
            </p>
            <button
              type="button"
              onClick={() => navigate("playlists")}
              aria-label="Manage playlists"
              className="wails-no-drag rounded p-0.5 text-[#686664] transition hover:bg-white/[0.06] hover:text-[#E9B995]"
            >
              <Plus className="h-3.5 w-3.5" />
            </button>
          </div>

          {userPlaylists.length > 0 ? (
            <div className="space-y-0.5">
              {userPlaylists.slice(0, 6).map((playlist) => {
                const isSelected =
                  activePage === "playlist" && selectedId === playlist.id;
                const art = highResArtwork(playlist.artworkUrl);
                return (
                  <button
                    key={playlist.id}
                    type="button"
                    onClick={() => navigate("playlist", playlist.id)}
                    className={`wails-no-drag group flex w-full items-center gap-2.5 rounded-lg px-2.5 py-1.5 text-left text-[12.5px] transition-colors ${
                      isSelected
                        ? "bg-[#201A15] text-[#F2E9DF]"
                        : "text-[#92908D] hover:bg-white/[0.04] hover:text-[#F2E9DF]"
                    }`}
                  >
                    <div className="h-7 w-7 shrink-0 overflow-hidden rounded bg-[#171717] ring-1 ring-white/[0.06]">
                      {art ? (
                        <img
                          src={art}
                          alt={playlist.title}
                          className="h-full w-full object-cover"
                        />
                      ) : (
                        <div className="flex h-full w-full items-center justify-center text-[#686664]">
                          <ListVideo className="h-3.5 w-3.5" />
                        </div>
                      )}
                    </div>
                    <span className="truncate font-medium">
                      {playlist.title}
                    </span>
                  </button>
                );
              })}
            </div>
          ) : (
            <button
              type="button"
              onClick={() => navigate("playlists")}
              className="wails-no-drag mx-2 flex w-[calc(100%-1rem)] items-center gap-2 rounded-lg border border-dashed border-white/[0.08] px-3 py-2 text-xs text-[#686664] transition hover:border-[#E9B995]/40 hover:text-[#92908D]"
            >
              <Plus className="h-3.5 w-3.5" />
              <span>Create a playlist</span>
            </button>
          )}
        </section>
      </div>

      <div className="border-t border-[var(--border-subtle)] p-3">
        {renderItem({ id: "settings", label: "Settings", icon: Settings })}
      </div>
    </aside>
  );
}
