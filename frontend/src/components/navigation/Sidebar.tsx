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

  const { data: homeFeed } = useQuery({
    queryKey: ["catalog", "home"],
    queryFn: () => overtuneClient.getHome(),
  });

  const playlists = useMemo<SidebarPlaylist[]>(() => {
    const live: SidebarPlaylist[] = (userPlaylistsRaw ?? []).map((playlist) => ({
      id: playlist.id,
      title: playlist.title,
      artworkUrl: playlist.artworkUrl ?? "",
    }));
    if (live.length >= 4) return live.slice(0, 4);
    const seen = new Set(live.map((item) => item.id));
    const moodFiller: SidebarPlaylist[] = (homeFeed?.moodPlaylists ?? [])
      .filter((item) => !seen.has(item.id))
      .map((item) => ({
        id: item.id,
        title: item.title,
        artworkUrl: item.artworkUrl ?? "",
      }));
    return [...live, ...moodFiller].slice(0, 4);
  }, [userPlaylistsRaw, homeFeed?.moodPlaylists]);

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
        className={`wails-no-drag group flex h-[44px] w-full items-center gap-[13px] rounded-[8px] pl-[12px] pr-[8px] text-left text-[14px] transition-colors ${
          isActive
            ? "bg-[var(--accent-active-bg)] font-semibold text-[#D7C9C0]"
            : "font-medium text-[#8D837D] hover:bg-white/[0.035] hover:text-[var(--text-primary)]"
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
        <span className="truncate">{item.label}</span>
      </button>
    );
  };

  const avatarSrc = highResArtwork(IMAGES.avatar) || IMAGES.avatar;

  return (
    <aside className="m-sidebar-bg wails-drag relative z-40 flex h-full w-[242px] shrink-0 flex-col border-r border-[var(--border-subtle)] select-none">
      {/* Centered brand lockup */}
      <button
        type="button"
        onClick={() => navigate("home")}
        aria-label="Overtune home"
        className="wails-no-drag mx-auto mt-[44px] flex -translate-x-[2px] flex-col items-center gap-[10px] transition hover:opacity-90"
      >
        <SparkleIcon className="h-[22px] w-[22px] text-[#F4EAE2]" />
        <span className="pl-[0.35em] text-[19px] leading-none font-medium tracking-[0.35em] text-[#EFE5DD]">
          OVERTUNE
        </span>
      </button>

      <nav aria-label="Primary" className="mt-[46px] space-y-[1px] pr-[26px] pl-[32px]">
        {PRIMARY_NAV.map(renderItem)}
      </nav>

      {/* Your Playlists */}
      <section aria-label="Your Playlists" className="mt-[45px] px-[22px]">
        <div className="mb-[8px] flex items-center justify-between px-[12px]">
          <p className="text-[10px] font-semibold tracking-[0.2em] text-[#77726F] uppercase">
            Your Playlists
          </p>
          <button
            type="button"
            onClick={() => navigate("playlists")}
            aria-label="New playlist"
            title="New playlist"
            className="wails-no-drag -mr-[2px] flex h-[22px] w-[22px] items-center justify-center rounded-full text-[#8A7F78] transition hover:bg-white/[0.06] hover:text-[var(--accent-primary)]"
          >
            <Plus strokeWidth={1.5} className="h-[15px] w-[15px]" />
          </button>
        </div>

        <div className="space-y-0">
          {playlists.map((playlist) => {
            const isSelected =
              activePage === "playlist" && selectedId === playlist.id;
            const art = highResArtwork(playlist.artworkUrl);
            return (
              <button
                key={playlist.id}
                type="button"
                onClick={() => navigate("playlist", playlist.id)}
                className={`wails-no-drag group flex h-[58px] w-full items-center gap-[14px] rounded-[8px] pr-[6px] pl-[14px] text-left text-[13px] font-medium transition-colors ${
                  isSelected
                    ? "bg-white/[0.045] text-[var(--text-primary)]"
                    : "text-[#9E948E] hover:bg-white/[0.03] hover:text-[var(--text-primary)]"
                }`}
              >
                <span className="h-[44px] w-[44px] shrink-0 overflow-hidden rounded-[6px] bg-black ring-1 ring-white/[0.05]">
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
                <span className="truncate">{playlist.title}</span>
              </button>
            );
          })}
        </div>
      </section>

      {/* Account row pinned to the bottom */}
      <div ref={menuRef} className="relative mt-auto mb-[38px] pr-[22px] pl-[38px]">
        {menuOpen && (
          <div className="m-anim-in wails-no-drag absolute right-[14px] bottom-[62px] left-[14px] z-50 rounded-[12px] border border-[var(--border-subtle)] bg-[#151110] p-1.5 shadow-[0_18px_45px_rgba(0,0,0,0.55)]">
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
          className="wails-no-drag group flex w-full items-center gap-[9px] rounded-[10px] text-left"
        >
          <span className="h-[46px] w-[46px] shrink-0 overflow-hidden rounded-full bg-black ring-1 ring-white/[0.1]">
            <img
              src={avatarSrc}
              alt="madebyadah"
              className="h-full w-full object-contain"
            />
          </span>
          <span className="min-w-0 flex-1 truncate pr-[6px] text-[14px] font-semibold text-[#D8CDC6] transition group-hover:text-[var(--text-primary)]">
            madebyadah
          </span>
          <ChevronDown
            strokeWidth={1.5}
            className={`h-[16px] w-[16px] shrink-0 text-[#7E7671] transition-transform ${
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
