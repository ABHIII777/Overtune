import { useEffect } from "react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { AnimatePresence, MotionConfig, motion } from "framer-motion";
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
  const theme = useUIStore((s) => s.theme);
  const navigate = useUIStore((s) => s.navigate);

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
        <main className="relative flex flex-1 flex-col overflow-hidden">
          <div className="wails-drag h-11 w-full shrink-0 border-b border-[var(--border-subtle)] bg-[var(--surface-base)]/80 backdrop-blur-md" />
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
