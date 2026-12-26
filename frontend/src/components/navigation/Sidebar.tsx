import { useEffect, useMemo, useRef, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import {
  ChevronDown,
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
import { IMAGES } from "../../data/midnightCatalog";
import { SparkleIcon } from "../ui/SparkleIcon";

interface NavItem {
  id: NavPage;
  label: string;
  icon: typeof Home;
}

const PRIMARY_NAV: NavItem[] = [
  { id: "home", label: "Home", icon: Home },
  { id: "search", label: "Search", icon: Search },
  { id: "library", label: "Your Library", icon: Library },
  { id: "liked", label: "Liked Songs", icon: Heart },
  { id: "playlists", label: "Playlists", icon: ListMusic },
  { id: "albums", label: "Albums", icon: Disc3 },
  { id: "artists", label: "Artists", icon: Mic2 },
];

const ACCOUNT_MENU: Array<{ id: NavPage; label: string; icon: typeof Home }> = [
  { id: "explore", label: "Explore", icon: Compass },
  { id: "local", label: "Local Music", icon: FileMusic },
  { id: "now-playing", label: "Now Playing", icon: Sparkles },
  { id: "queue", label: "Queue", icon: ListMusic },
  { id: "lyrics", label: "Lyrics", icon: MessageSquareQuote },
  { id: "settings", label: "Settings", icon: Settings },
];

interface SidebarPlaylist {
  id: string;
  title: string;
  artworkUrl: string;
}

export function Sidebar() {
  const activePage = useUIStore((s) => s.activePage);
  const selectedId = useUIStore((s) => s.selectedId);
  const navigate = useUIStore((s) => s.navigate);
  const [menuOpen, setMenuOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement | null>(null);

  const { data: userPlaylistsRaw } = useQuery({
    queryKey: ["library", "playlists"],
    queryFn: () => overtuneClient.listUserPlaylists(),
  });
  const { data: accountStatus } = useQuery({
    queryKey: ["account", "status"],
    queryFn: () => overtuneClient.getAccountStatus(),
  });
  const accountName =
    accountStatus?.signedIn && accountStatus.user?.displayName
      ? accountStatus.user.displayName
      : "Local Listener";

  const playlists = useMemo<SidebarPlaylist[]>(() => {
    return (userPlaylistsRaw ?? []).slice(0, 4).map((playlist) => ({
      id: playlist.id,
      title: playlist.title,
      artworkUrl: playlist.artworkUrl ?? "",
    }));
  }, [userPlaylistsRaw]);

  useEffect(() => {
    if (!menuOpen) return;
    const onPointerDown = (event: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(event.target as Node)) {
        setMenuOpen(false);
      }
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setMenuOpen(false);
    };
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [menuOpen]);

  const renderItem = (item: NavItem) => {
    const Icon = item.icon;
    const isActive = activePage === item.id;
    return (
      <button
        key={item.id}
        type="button"
        onClick={() => navigate(item.id)}
        title={item.label}
        aria-label={item.label}
        aria-current={isActive ? "page" : undefined}
        className={`wails-no-drag group flex h-[44px] w-full items-center justify-center gap-[13px] rounded-[8px] px-2 min-[900px]:justify-start min-[900px]:pl-[12px] min-[900px]:pr-[8px] text-left text-[14px] transition-colors ${
          isActive
            ? "ot-nav-active bg-[var(--accent-active-bg)] font-semibold text-[#EADFD6]"
            : "font-medium text-[var(--text-secondary)] hover:bg-white/[0.035] hover:text-[var(--text-primary)]"
        }`}
      >
        <Icon
          strokeWidth={1.6}
          fill={isActive ? "currentColor" : "none"}
          className={`h-[23px] w-[23px] shrink-0 transition-colors ${
            isActive
              ? "text-[#EADFD6]"
              : "text-[#7E7671] group-hover:text-[var(--text-primary)]"
          }`}
        />
        <span className="hidden truncate min-[900px]:inline">{item.label}</span>
      </button>
    );
  };

  const avatarSrc = highResArtwork(IMAGES.avatar) || IMAGES.avatar;

  return (
    <aside className="m-sidebar-bg wails-drag relative z-40 flex h-full w-[72px] shrink-0 flex-col border-r border-[var(--border-subtle)] select-none transition-[width] duration-200 min-[900px]:w-[208px] min-[1200px]:w-[242px]">
      {/* Centered brand lockup */}
      <button
        type="button"
        onClick={() => navigate("home")}
        aria-label="Overtune home"
        className="wails-no-drag mx-auto mt-[28px] flex flex-col items-center gap-[10px] transition hover:opacity-90 min-[900px]:mt-[44px] min-[900px]:-translate-x-[2px]"
      >
        <img
          src="/logo.jpg"
          alt="Overtune"
          className="h-9 w-9 rounded-lg object-contain"
        />
        <span className="hidden pl-[0.35em] text-[19px] leading-none font-medium tracking-[0.35em] text-[#EFE5DD] min-[900px]:inline">
          OVERTUNE
        </span>
      </button>

      <nav aria-label="Primary" className="mt-[28px] space-y-[1px] px-2.5 min-[900px]:mt-[46px] min-[900px]:pr-[20px] min-[900px]:pl-[22px] min-[1200px]:pr-[26px] min-[1200px]:pl-[32px]">
        {PRIMARY_NAV.map(renderItem)}
      </nav>

      {/* Your Playlists */}
      <section aria-label="Your Playlists" className="mt-[28px] px-2.5 min-[900px]:mt-[45px] min-[900px]:px-[16px] min-[1200px]:px-[22px]">
        <div className="mb-[8px] flex items-center justify-center min-[900px]:justify-between min-[900px]:px-[12px]">
          <p className="hidden text-[10px] font-semibold tracking-[0.2em] text-[#77726F] uppercase min-[900px]:block">
            Your Playlists
          </p>
          <button
            type="button"
            onClick={() => navigate("playlists")}
            aria-label="New playlist"
            title="New playlist"
            className="wails-no-drag flex h-[28px] w-[28px] items-center justify-center rounded-full text-[#8A7F78] transition hover:bg-white/[0.06] hover:text-[var(--accent-primary)] min-[900px]:-mr-[2px] min-[900px]:h-[22px] min-[900px]:w-[22px]"
          >
            <Plus strokeWidth={1.5} className="h-[15px] w-[15px]" />
          </button>
        </div>

        <div className="space-y-0">
          {playlists.length === 0 ? (
            <p className="hidden px-[14px] py-2 text-[12px] text-[#77726F] min-[900px]:block">
              No playlist
            </p>
          ) : (
            playlists.map((playlist) => {
              const isSelected =
                activePage === "playlist" && selectedId === playlist.id;
              const art = highResArtwork(playlist.artworkUrl);
              return (
                <button
                  key={playlist.id}
                  type="button"
                  onClick={() => navigate("playlist", playlist.id)}
                  title={playlist.title}
                  className={`wails-no-drag group flex h-[52px] w-full items-center justify-center gap-[14px] rounded-[8px] px-1 text-left text-[13px] font-medium transition-colors min-[900px]:h-[58px] min-[900px]:justify-start min-[900px]:pr-[6px] min-[900px]:pl-[14px] ${
                    isSelected
                      ? "bg-white/[0.045] text-[var(--text-primary)]"
                      : "text-[#9E948E] hover:bg-white/[0.03] hover:text-[var(--text-primary)]"
                  }`}
                >
                  <span className="h-[40px] w-[40px] shrink-0 overflow-hidden rounded-[6px] bg-black ring-1 ring-white/[0.05] min-[900px]:h-[44px] min-[900px]:w-[44px]">
                    {art ? (
                      <img
                        src={art}
                        alt=""
                        className="h-full w-full object-contain transition-transform duration-300 group-hover:scale-105"
                      />
                    ) : (
                      <span className="flex h-full w-full items-center justify-center text-[var(--text-muted)]">
                        <ListVideo strokeWidth={1.5} className="h-4 w-4" />
                      </span>
                    )}
                  </span>
                  <span className="hidden truncate min-[900px]:inline">{playlist.title}</span>
                </button>
              );
            })
          )}
        </div>
      </section>

      {/* Account row pinned to the bottom */}
      <div ref={menuRef} className="relative mt-auto mb-[24px] flex justify-center px-2 min-[900px]:mb-[38px] min-[900px]:block min-[900px]:pr-[18px] min-[900px]:pl-[26px] min-[1200px]:pr-[22px] min-[1200px]:pl-[38px]">
        {menuOpen && (
          <div className="m-anim-in ot-popover wails-no-drag absolute bottom-[58px] left-3 z-50 w-[196px] rounded-[12px] p-1.5 min-[900px]:right-[14px] min-[900px]:bottom-[62px] min-[900px]:left-[14px] min-[900px]:w-auto">
            {ACCOUNT_MENU.map((item) => {
              const Icon = item.icon;
              return (
                <button
                  key={item.id}
                  type="button"
                  onClick={() => {
                    setMenuOpen(false);
                    navigate(item.id);
                  }}
                  className="flex h-9 w-full items-center gap-2.5 rounded-[8px] px-2.5 text-left text-[12.5px] text-[#A39891] transition hover:bg-white/[0.05] hover:text-[var(--text-primary)]"
                >
                  <Icon strokeWidth={1.5} className="h-4 w-4 text-[#8A7F78]" />
                  <span>{item.label}</span>
                </button>
              );
            })}
          </div>
        )}

        <button
          type="button"
          onClick={() => setMenuOpen((open) => !open)}
          aria-label="Account menu"
          aria-expanded={menuOpen}
          className="wails-no-drag group flex items-center gap-[9px] rounded-[10px] text-left min-[900px]:w-full"
        >
          <span className="h-[42px] w-[42px] shrink-0 overflow-hidden rounded-full bg-black ring-1 ring-white/[0.1] min-[900px]:h-[46px] min-[900px]:w-[46px]">
            <img
              src={
                accountStatus?.signedIn && accountStatus.user?.avatarUrl
                  ? accountStatus.user.avatarUrl
                  : avatarSrc
              }
              alt={accountName}
              className="h-full w-full object-cover"
            />
          </span>
          <span className="hidden min-w-0 flex-1 truncate pr-[6px] text-[14px] font-semibold text-[#D8CDC6] transition group-hover:text-[var(--text-primary)] min-[900px]:inline">
            {accountName}
          </span>
          <ChevronDown
            strokeWidth={1.5}
            className={`hidden h-[16px] w-[16px] shrink-0 text-[#7E7671] transition-transform min-[900px]:block ${
              menuOpen ? "rotate-180" : ""
            }`}
          />
        </button>
      </div>

      {/* Secondary destinations (Explore, Settings, playback views) remain
          reachable via the account menu; these screen-reader shortcuts mirror
          the primary shell destinations for keyboard/assistive navigation. */}
      <nav aria-label="Additional destinations" className="sr-only">
        <button type="button" onClick={() => navigate("explore")}>
          Explore
        </button>
        <button type="button" onClick={() => navigate("settings")}>
          Settings
        </button>
      </nav>
    </aside>
  );
}
