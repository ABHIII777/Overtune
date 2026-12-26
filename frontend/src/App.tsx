import { useEffect, useState } from "react";
import { QueryClient, QueryClientProvider, useQuery } from "@tanstack/react-query";
import { AnimatePresence, MotionConfig, motion } from "framer-motion";
import { Bell, ChevronLeft, ChevronRight, Search, Sparkles } from "lucide-react";
import { Sidebar } from "./components/navigation/Sidebar";
import { PlayerBar } from "./components/player/PlayerBar";
import { CinematicLaunch } from "./components/launch/CinematicLaunch";
import { overtuneClient, UpdatePhase } from "./services/overtuneClient";
import { useUpdater } from "./hooks/useUpdater";
import { UpdateNotificationBanner } from "./components/updater/UpdateNotificationBanner";
import { HomePage } from "./pages/HomePage";
import { ExplorePage } from "./pages/ExplorePage";
import { SearchPage } from "./pages/SearchPage";
import { LibraryPage } from "./pages/LibraryPage";
import { CollectionPage } from "./pages/CollectionPage";
import { ArtistPage } from "./pages/ArtistPage";
import { NowPlayingLayout } from "./components/now-playing/NowPlayingLayout";
import { SettingsPage } from "./pages/SettingsPage";
import { useUIStore, applyThemeToDocument } from "./stores/uiStore";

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
  const [notificationsOpen, setNotificationsOpen] = useState(false);
  const { status: updateStatus, checkForUpdates, downloadUpdate, installStagedUpdate } =
    useUpdater();

  useEffect(() => {
    return overtuneClient.subscribeUpdaterOpen(() => {
      navigate("settings");
    });
  }, [navigate]);

  useEffect(() => {
    if (import.meta.env.MODE === "test") return;
    const timer = window.setTimeout(() => {
      void checkForUpdates(false);
    }, 5000);
    return () => window.clearTimeout(timer);
    // Run once on startup; backend enforces 12-hour throttle.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const hasUpdateNotification =
    updateStatus.phase === UpdatePhase.PhaseAvailable ||
    updateStatus.phase === UpdatePhase.PhaseDownloading ||
    updateStatus.phase === UpdatePhase.PhaseVerifying ||
    updateStatus.phase === UpdatePhase.PhaseReady;

  useEffect(() => {
    applyThemeToDocument(theme);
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

  const isNowPlayingActive =
    activePage === "now-playing" ||
    activePage === "queue" ||
    activePage === "lyrics";

  return (
    <div className="flex h-screen w-screen overflow-hidden bg-[var(--surface-base)] text-[var(--text-primary)]">
      <Sidebar />
      <main className="m-app-bg relative flex min-w-0 flex-1 flex-col overflow-hidden">
        <header className="wails-drag relative z-30 flex h-[76px] w-full shrink-0 items-center justify-between gap-4 px-5 pt-[6px] min-[900px]:h-[84px] min-[900px]:px-7 min-[1200px]:h-[92px] min-[1200px]:pr-[52px] min-[1200px]:pl-[37px] min-[1200px]:pt-[8px]">
          <div className="wails-no-drag flex -translate-y-[2px] items-center gap-[10px]">
            <button
              type="button"
              onClick={goBack}
              disabled={historyIndex <= 0}
              aria-label="Go back"
              className="flex h-9 w-9 items-center justify-center rounded-full border border-white/[0.05] bg-white/[0.015] text-[#A69D97] transition hover:border-[var(--border-strong)] hover:bg-white/[0.05] hover:text-[var(--text-primary)] disabled:opacity-50"
            >
              <ChevronLeft strokeWidth={1.7} className="h-[23px] w-[23px]" />
            </button>
            <button
              type="button"
              onClick={goForward}
              disabled={historyIndex >= historyLength - 1}
              aria-label="Go forward"
              className="flex h-9 w-9 items-center justify-center rounded-full border border-white/[0.05] bg-white/[0.015] text-[#A69D97] transition hover:border-[var(--border-strong)] hover:bg-white/[0.05] hover:text-[var(--text-primary)] disabled:opacity-50"
            >
              <ChevronRight strokeWidth={1.7} className="h-[23px] w-[23px]" />
            </button>
          </div>

          <div className="wails-no-drag flex min-w-0 flex-1 items-center justify-end gap-3 min-[900px]:gap-5 min-[1200px]:gap-[27px]">
            <form
              onSubmit={(e) => {
                e.preventDefault();
                navigate("search");
              }}
              className="relative min-w-0 flex-1 max-w-[220px] sm:max-w-[270px] min-[1200px]:w-[318px] min-[1200px]:max-w-none min-[1200px]:flex-none"
            >
              <Search
                strokeWidth={1.6}
                className="pointer-events-none absolute top-1/2 left-[16px] h-[20px] w-[20px] -translate-y-[calc(50%+1px)] text-[#817974] min-[1200px]:left-[18px] min-[1200px]:h-[22px] min-[1200px]:w-[22px]"
              />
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
                className="ot-input h-10 w-full rounded-full pr-4 pb-[2px] pl-[44px] text-[13px] text-[var(--text-primary)] transition placeholder:text-[var(--text-muted)] focus:border-[var(--accent-primary)]/45 focus:outline-none min-[1200px]:h-11 min-[1200px]:pl-[49px]"
              />
            </form>

            <div className="relative">
              <button
                type="button"
                onClick={() => setNotificationsOpen((open) => !open)}
                aria-label="Notifications"
                aria-expanded={notificationsOpen}
                title="Notifications"
                className="relative flex h-9 w-9 items-center justify-center rounded-full text-[#A69C96] transition hover:bg-white/[0.045] hover:text-[var(--text-primary)]"
              >
                <Bell strokeWidth={1.6} className="h-[24px] w-[24px]" />
                {hasUpdateNotification && (
                  <span
                    aria-label="Update available"
                    className="absolute top-1.5 right-1.5 h-2 w-2 rounded-full bg-[var(--accent-primary)] ring-2 ring-[var(--surface-base)]"
                  />
                )}
              </button>
              {notificationsOpen && (
                <div className="m-anim-in ot-popover absolute top-[46px] right-0 z-50 w-[280px] rounded-[12px] p-4">
                  <p className="text-[12.5px] font-semibold text-[var(--text-primary)]">
                    Notifications
                  </p>
                  {hasUpdateNotification ? (
                    <div className="mt-2.5 space-y-2.5">
                      <p className="text-[12px] font-medium text-[var(--accent-primary)]">
                        Overtune v{updateStatus.latestVersion} is available
                      </p>
                      <p className="text-[11.5px] leading-relaxed text-[var(--text-secondary)]">
                        {updateStatus.phase === UpdatePhase.PhaseReady
                          ? "Update verified and ready. Restart Overtune to finish installing."
                          : updateStatus.phase === UpdatePhase.PhaseDownloading ||
                              updateStatus.phase === UpdatePhase.PhaseVerifying
                            ? `Preparing update (${updateStatus.progressPct}%)...`
                            : "A newer stable version can be installed safely without losing your library."}
                      </p>
                      <div className="flex items-center gap-2 pt-0.5">
                        {updateStatus.phase === UpdatePhase.PhaseReady ? (
                          <button
                            type="button"
                            onClick={() => void installStagedUpdate()}
                            className="rounded-lg bg-[var(--accent-primary)] px-3 py-1.5 text-[11.5px] font-semibold text-[var(--accent-foreground)] transition hover:bg-[var(--accent-strong)]"
                          >
                            Restart &amp; Update
                          </button>
                        ) : updateStatus.phase === UpdatePhase.PhaseAvailable ? (
                          <button
                            type="button"
                            onClick={() => void downloadUpdate()}
                            className="rounded-lg bg-[var(--accent-primary)] px-3 py-1.5 text-[11.5px] font-semibold text-[var(--accent-foreground)] transition hover:bg-[var(--accent-strong)]"
                          >
                            Download Update
                          </button>
                        ) : null}
                        <button
                          type="button"
                          onClick={() => {
                            setNotificationsOpen(false);
                            navigate("settings");
                          }}
                          className="rounded-lg border border-white/[0.08] px-2.5 py-1.5 text-[11.5px] text-[var(--text-secondary)] transition hover:text-[var(--text-primary)]"
                        >
                          Details
                        </button>
                      </div>
                    </div>
                  ) : (
                    <p className="mt-1.5 text-[12px] leading-relaxed text-[var(--text-secondary)]">
                      You&apos;re all caught up. Stable Overtune updates and new releases will show up here.
                    </p>
                  )}
                </div>
              )}
            </div>

            <button
              type="button"
              onClick={() => navigate("now-playing")}
              aria-label="Open Now Playing"
              title="Now Playing"
              className={`flex h-10 w-10 items-center justify-center rounded-full border transition ${
                isNowPlayingActive
                  ? "border-[var(--accent-primary)] bg-[var(--accent-primary)]/15 text-[var(--accent-primary)]"
                  : "border-[var(--accent-primary)]/60 text-[var(--accent-primary)] hover:border-[var(--accent-primary)] hover:bg-[var(--accent-primary)]/10"
              }`}
            >
              <Sparkles strokeWidth={1.6} className="h-[18px] w-[18px]" />
            </button>
          </div>
        </header>

        <div
          className={`relative min-h-0 flex-1 overflow-x-hidden ${
            activePage === "lyrics" ? "overflow-hidden" : "overflow-y-auto"
          }`}
        >
          <AnimatePresence mode="wait">
            <motion.div
              key={viewKey}
              initial={{ opacity: 0, y: 6 }}
              animate={{ opacity: 1, y: 0 }}
              exit={{ opacity: 0, y: -4 }}
              transition={{ duration: 0.16, ease: "easeOut" }}
              className={activePage === "lyrics" ? "h-full" : "min-h-full"}
            >
              {renderPage()}
            </motion.div>
          </AnimatePresence>
        </div>

        <UpdateNotificationBanner />

        <PlayerBar />
      </main>
    </div>
  );
}

let hasCompletedLaunchIntro = import.meta.env.MODE === "test";

function AppShellWithLaunch() {
  const [showLaunch, setShowLaunch] = useState(!hasCompletedLaunchIntro);
  const [launchSafetyReady, setLaunchSafetyReady] = useState(false);

  const { isFetched: homeFetched } = useQuery({
    queryKey: ["catalog", "home"],
    queryFn: () => overtuneClient.getHome(),
    enabled: showLaunch,
  });

  useEffect(() => {
    if (!showLaunch) return;
    const timer = window.setTimeout(() => setLaunchSafetyReady(true), 5000);
    return () => window.clearTimeout(timer);
  }, [showLaunch]);

  const handleLaunchComplete = () => {
    hasCompletedLaunchIntro = true;
    setShowLaunch(false);
  };

  return (
    <>
      <MainView />
      {showLaunch && (
        <CinematicLaunch
          isAppReady={homeFetched || launchSafetyReady}
          onComplete={handleLaunchComplete}
        />
      )}
    </>
  );
}

export function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <MotionConfig reducedMotion="user">
        <AppShellWithLaunch />
      </MotionConfig>
    </QueryClientProvider>
  );
}

export default App;
