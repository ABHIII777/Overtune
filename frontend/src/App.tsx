import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { AnimatePresence, MotionConfig, motion } from "framer-motion";
import { Sidebar } from "./components/navigation/Sidebar";
import { PlayerBar } from "./components/player/PlayerBar";
import { HomePage } from "./pages/HomePage";
import { SearchPage } from "./pages/SearchPage";
import { LibraryPage } from "./pages/LibraryPage";
import { CollectionPage } from "./pages/CollectionPage";
import { NowPlayingPage } from "./pages/NowPlayingPage";
import { QueuePage } from "./pages/QueuePage";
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

  const renderPage = () => {
    switch (activePage) {
      case "home":
        return <HomePage />;
      case "search":
        return <SearchPage />;
      case "library":
        return <LibraryPage />;
      case "liked":
        return <LibraryPage likedOnly />;
      case "album":
        return <CollectionPage kind="album" id={selectedId ?? "alb-1"} />;
      case "playlist":
        return <CollectionPage kind="playlist" id={selectedId ?? "pls-1"} />;
      case "now-playing":
        return <NowPlayingPage />;
      case "queue":
        return <QueuePage />;
      case "settings":
        return <SettingsPage />;
      default:
        return <HomePage />;
    }
  };

  return (
    <div className="flex h-screen w-screen flex-col overflow-hidden bg-[#0a0b0f] text-zinc-100">
      <div className="flex min-h-0 flex-1 overflow-hidden">
        <Sidebar />
        <main className="relative flex flex-1 flex-col overflow-hidden">
          {/* Draggable macOS top bar region */}
          <div className="wails-drag h-11 w-full shrink-0 border-b border-white/[0.04] bg-[#0a0b0f]/80 backdrop-blur-md" />
          <div className="min-h-0 flex-1 overflow-y-auto">
            <AnimatePresence mode="wait">
              <motion.div
                key={`${activePage}-${selectedId ?? ""}`}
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
