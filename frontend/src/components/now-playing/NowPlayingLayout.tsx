import { useEffect, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { AnimatePresence, motion } from "framer-motion";
import { Disc3 } from "lucide-react";
import { NowPlayingNavigation, type NowPlayingTab } from "./NowPlayingNavigation";
import { PlayerView } from "./PlayerView/PlayerView";
import { QueueView } from "./QueueView/QueueView";
import { LyricsView } from "./LyricsView/LyricsView";
import { usePlayback } from "../../hooks/usePlayback";
import { useUIStore } from "../../stores/uiStore";
import { overtuneClient } from "../../services/overtuneClient";
import { highResArtwork } from "../../utils/format";
import { extractArtworkPalette, type ArtworkPalette } from "../../utils/artworkPalette";

interface NowPlayingLayoutProps {
  activeTab: NowPlayingTab;
}

export function NowPlayingLayout({ activeTab }: NowPlayingLayoutProps) {
  const { state } = usePlayback();
  const navigate = useUIStore((s) => s.navigate);
  const theme = useUIStore((s) => s.theme);
  const track = state.currentTrack;

  const { data: lyrics } = useQuery({
    queryKey: ["lyrics", track?.id],
    queryFn: () => overtuneClient.getLyrics(track!.id),
    enabled: Boolean(track?.id),
  });

  const queue = state.queue ?? [];
  const upcomingCount =
    state.queueIndex >= 0
      ? Math.max(0, queue.length - (state.queueIndex + 1))
      : queue.length;
  const hasSyncedLyrics = Boolean(lyrics?.available && lyrics?.isSynced);

  const selectTab = (tab: NowPlayingTab) => {
    if (tab === "player") navigate("now-playing");
    else if (tab === "queue") navigate("queue");
    else navigate("lyrics");
  };

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (
        e.target instanceof HTMLInputElement ||
        e.target instanceof HTMLTextAreaElement
      ) {
        return;
      }
      if ((e.metaKey || e.ctrlKey) && e.key === "1") {
        e.preventDefault();
        selectTab("player");
      } else if ((e.metaKey || e.ctrlKey) && e.key === "2") {
        e.preventDefault();
        selectTab("queue");
      } else if ((e.metaKey || e.ctrlKey) && e.key === "3") {
        e.preventDefault();
        selectTab("lyrics");
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  });

  const art = track ? highResArtwork(track.artworkUrl) : "";
  const [palette, setPalette] = useState<ArtworkPalette>({
    primary: "rgba(240, 185, 148, 0.24)",
    secondary: "rgba(92, 54, 38, 0.28)",
    glow: "rgba(240, 185, 148, 0.18)",
  });

  useEffect(() => {
    if (!art) return;
    let cancelled = false;
    void extractArtworkPalette(art, track?.accentColor).then((next) => {
      if (!cancelled) {
        setPalette(next);
      }
    });
    return () => {
      cancelled = true;
    };
  }, [art, track?.accentColor]);

  if (!track && activeTab !== "queue") {
    return (
      <div className="flex h-full flex-col items-center justify-center p-8 text-center">
        <Disc3 className="h-12 w-12 text-zinc-700" />
        <h2 className="mt-4 text-lg font-medium text-zinc-200">
          Nothing playing yet
        </h2>
        <p className="mt-1 max-w-sm text-sm text-zinc-500">
          Pick a track from Home or Search to open the Now Playing experience.
        </p>
        <div className="mt-5 flex items-center gap-2">
          <button
            type="button"
            onClick={() => navigate("home")}
            className="rounded-full bg-white px-4 py-2 text-xs font-medium text-zinc-950 transition hover:bg-zinc-200"
          >
            Browse Home
          </button>
          <NowPlayingNavigation
            activeTab={activeTab}
            onSelectTab={selectTab}
            upcomingCount={upcomingCount}
            hasSyncedLyrics={hasSyncedLyrics}
          />
        </div>
      </div>
    );
  }

  return (
    <div
      className={`relative flex flex-col overflow-hidden bg-[var(--surface-base)] ${
        activeTab === "lyrics" ? "h-full min-h-0" : "min-h-full"
      }`}
    >
      {/* Artwork-driven atmospheric environment (Glassmorphism & Cinematic; Material & Neumorphism use their clean theme canvas) */}
      {(theme === "glassmorphism" || theme === "cinematic") && (
        <div
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 overflow-hidden"
        >
          <AnimatePresence mode="sync">
            {art && (
              <motion.img
                key={art}
                src={art}
                alt=""
                initial={{ opacity: 0 }}
                animate={{ opacity: 0.34 }}
                exit={{ opacity: 0 }}
                transition={{ duration: 0.85, ease: "easeOut" }}
                className="absolute inset-0 h-full w-full scale-125 object-cover blur-[90px] saturate-150"
              />
            )}
          </AnimatePresence>

          {/* Extracted dominant & secondary ambient lighting pools */}
          <div
            className="absolute inset-0 transition-all duration-1000 ease-out"
            style={{
              background: `radial-gradient(circle at 28% 45%, ${palette.primary} 0%, transparent 56%), radial-gradient(circle at 76% 62%, ${palette.secondary} 0%, transparent 60%)`,
            }}
          />

          {/* Dark atmospheric vignette for guaranteed legibility */}
          <div
            className="absolute inset-0"
            style={{
              background:
                "radial-gradient(circle at 50% 42%, rgba(11, 9, 8, 0.38) 0%, rgba(11, 9, 8, 0.78) 68%, rgba(11, 9, 8, 0.96) 100%)",
            }}
          />
          <div className="absolute inset-0 bg-gradient-to-b from-[#0B0908]/55 via-transparent to-[#0B0908]/95" />
        </div>
      )}

      {/* Unified Top Segmented Switcher */}
      <div className="relative z-10 flex items-center justify-center pt-4 pb-2">
        <NowPlayingNavigation
          activeTab={activeTab}
          onSelectTab={selectTab}
          upcomingCount={upcomingCount}
          hasSyncedLyrics={hasSyncedLyrics}
        />
      </div>

      {/* Active View */}
      <div
        className={`relative z-10 min-h-0 flex-1 ${
          activeTab === "lyrics" ? "overflow-hidden" : "overflow-y-auto"
        }`}
      >
        <AnimatePresence mode="wait">
          <motion.div
            key={activeTab}
            initial={{ opacity: 0, y: 6 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -4 }}
            transition={{ duration: 0.18, ease: "easeOut" }}
            className="h-full"
          >
            {activeTab === "player" && <PlayerView ambientGlow={palette.glow} />}
            {activeTab === "queue" && <QueueView />}
            {activeTab === "lyrics" && <LyricsView />}
          </motion.div>
        </AnimatePresence>
      </div>
    </div>
  );
}
