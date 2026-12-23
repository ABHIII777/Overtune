import { useEffect } from "react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { AnimatePresence, MotionConfig, motion } from "framer-motion";
import { ChevronLeft, ChevronRight, Search, Settings, Sparkles } from "lucide-react";
import { Sidebar } from "./components/navigation/Sidebar";
import { PlayerBar } from "./components/player/PlayerBar";
import { HomePage } from "./pages/HomePage";
import { ExplorePage } from "./pages/ExplorePage";
import { SearchPage } from "./pages/SearchPage";
import { LibraryPage } from "./pages/LibraryPage";
import { CollectionPage } from "./pages/CollectionPage";
import { ArtistPage } from "./pages/ArtistPage";
import { NowPlayingLayout } from "./components/now-playing/NowPlayingLayout";
import { SettingsPage } from "./pages/SettingsPage";
import { useUIStore } from "./stores/uiStore";

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      refetchOnWindowFocus: false,
    },
  },
});

function MainView() {
  const activePage = useUIStore((s) => s.activePage);
  const selectedId = useUIStore((s) => s.selectedId);
  const searchQuery = useUIStore((s) => s.searchQuery);
  const theme = useUIStore((s) => s.theme);
  const historyIndex = useUIStore((s) => s.historyIndex);
  const historyLength = useUIStore((s) => s.history.length);
  const navigate = useUIStore((s) => s.navigate);
  const goBack = useUIStore((s) => s.goBack);
  const goForward = useUIStore((s) => s.goForward);
  const setSearchQuery = useUIStore((s) => s.setSearchQuery);

  useEffect(() => {
    const root = document.documentElement;
    const prefersDark =
      typeof window.matchMedia === "function" &&
      window.matchMedia("(prefers-color-scheme: dark)").matches;
    const resolved =
      theme === "system" ? (prefersDark ? "dark" : "light") : theme;
    root.classList.remove("dark", "light");
    root.classList.add(resolved);
  }, [theme]);

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        navigate("search");
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [navigate]);

  const renderPage = () => {
    switch (activePage) {
      case "home":
        return <HomePage />;
      case "explore":
        return <ExplorePage />;
      case "search":
        return <SearchPage />;
      case "library":
        return <LibraryPage mode="all" />;
      case "playlists":
        return <LibraryPage mode="playlists" />;
      case "albums":
        return <LibraryPage mode="albums" />;
      case "artists":
        return <LibraryPage mode="artists" />;
      case "liked":
        return <LibraryPage mode="liked" />;
      case "local":
        return <LibraryPage mode="local" />;
      case "album":
        return <CollectionPage kind="album" id={selectedId ?? "alb-1"} />;
      case "playlist":
        return <CollectionPage kind="playlist" id={selectedId ?? "pls-1"} />;
      case "artist":
        return <ArtistPage id={selectedId ?? "art-1"} />;
      case "now-playing":
        return <NowPlayingLayout activeTab="player" />;
      case "queue":
        return <NowPlayingLayout activeTab="queue" />;
      case "lyrics":
        return <NowPlayingLayout activeTab="lyrics" />;
      case "settings":
        return <SettingsPage />;
      default:
        return <HomePage />;
    }
  };

  const viewKey =
    activePage === "now-playing" || activePage === "queue" || activePage === "lyrics"
      ? "now-playing-shell"
      : `${activePage}-${selectedId ?? ""}`;

  return (
    <div className="flex h-screen w-screen flex-col overflow-hidden bg-[var(--surface-base)] text-[var(--text-primary)]">
      <div className="flex min-h-0 flex-1 overflow-hidden">
        <Sidebar />
        <main className="relative flex flex-1 flex-col overflow-hidden bg-[var(--surface-base)]">
          <header className="wails-drag flex h-14 w-full shrink-0 items-center justify-between gap-4 px-6">
            <div className="wails-no-drag flex items-center gap-1.5">
              <button
                type="button"
                onClick={goBack}
                disabled={historyIndex <= 0}
                aria-label="Go back"
                className="flex h-7 w-7 items-center justify-center rounded-full border border-white/[0.08] bg-[#141414] text-[#92908D] transition hover:border-white/[0.16] hover:text-[#F2E9DF] disabled:opacity-35"
              >
                <ChevronLeft className="h-4 w-4" />
              </button>
              <button
                type="button"
                onClick={goForward}
                disabled={historyIndex >= historyLength - 1}
                aria-label="Go forward"
                className="flex h-7 w-7 items-center justify-center rounded-full border border-white/[0.08] bg-[#141414] text-[#92908D] transition hover:border-white/[0.16] hover:text-[#F2E9DF] disabled:opacity-35"
              >
                <ChevronRight className="h-4 w-4" />
              </button>
            </div>

            <div className="wails-no-drag flex items-center gap-2.5">
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  navigate("search");
                }}
                className="relative hidden sm:block"
              >
                <Search className="pointer-events-none absolute top-1/2 left-3 h-3.5 w-3.5 -translate-y-1/2 text-[#686664]" />
                <input
                  type="search"
                  value={searchQuery}
                  onChange={(e) => {
                    setSearchQuery(e.target.value);
                    if (activePage !== "search" && e.target.value.trim().length > 0) {
                      navigate("search");
                    }
                  }}
                  onFocus={() => {
                    if (activePage !== "search") navigate("search");
                  }}
                  placeholder="Search songs, artists, playlists..."
                  aria-label="Quick search"
                  className="h-8 w-64 rounded-full border border-white/[0.08] bg-[#141414] pr-3 pl-8 text-xs text-[#F2E9DF] placeholder-[#686664] transition focus:w-72 focus:border-[#E9B995]/45 focus:outline-none"
                />
              </form>

              <button
                type="button"
                onClick={() => navigate("now-playing")}
                aria-label="Open Now Playing"
                title="Now Playing"
                className={`flex h-8 w-8 items-center justify-center rounded-full border transition ${
                  activePage === "now-playing" ||
                  activePage === "queue" ||
                  activePage === "lyrics"
                    ? "border-[#E9B995]/50 bg-[#E9B995]/15 text-[#E9B995]"
                    : "border-white/[0.08] bg-[#141414] text-[#92908D] hover:text-[#F2E9DF]"
                }`}
              >
                <Sparkles className="h-3.5 w-3.5" />
              </button>

              <button
                type="button"
                onClick={() => navigate("settings")}
                aria-label="Open settings"
                title="Settings"
                className={`flex h-8 w-8 items-center justify-center rounded-full border transition ${
                  activePage === "settings"
                    ? "border-[#E9B995]/50 bg-[#E9B995]/15 text-[#E9B995]"
                    : "border-white/[0.08] bg-[#141414] text-[#92908D] hover:text-[#F2E9DF]"
                }`}
              >
                <Settings className="h-3.5 w-3.5" />
              </button>
            </div>
          </header>
          <div className="min-h-0 flex-1 overflow-y-auto">
            <AnimatePresence mode="wait">
              <motion.div
                key={viewKey}
                initial={{ opacity: 0, y: 6 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: -4 }}
                transition={{ duration: 0.16, ease: "easeOut" }}
                className="h-full"
              >
                {renderPage()}
              </motion.div>
            </AnimatePresence>
          </div>
        </main>
      </div>
      <PlayerBar />
    </div>
  );
}

export function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <MotionConfig reducedMotion="user">
        <MainView />
      </MotionConfig>
    </QueryClientProvider>
  );
}

export default App;
