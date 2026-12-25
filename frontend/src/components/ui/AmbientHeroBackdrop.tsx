import { useEffect, useState } from "react";
import { highResArtwork } from "../../utils/format";
import {
  extractArtworkPalette,
  type ArtworkPalette,
} from "../../utils/artworkPalette";
import { useUIStore } from "../../stores/uiStore";

interface AmbientHeroBackdropProps {
  artworkUrl?: string | null;
  accentColor?: string;
}

/**
 * Shared artwork-driven ambient backdrop for Liked Songs, Playlist, and Album
 * hero sections. Reuses extractArtworkPalette's cached color extraction.
 */
export function AmbientHeroBackdrop({
  artworkUrl,
  accentColor,
}: AmbientHeroBackdropProps) {
  const theme = useUIStore((s) => s.theme);
  const art = highResArtwork(artworkUrl);
  const [palette, setPalette] = useState<ArtworkPalette>({
    primary: "rgba(240, 185, 148, 0.22)",
    secondary: "rgba(92, 54, 38, 0.24)",
    glow: "rgba(240, 185, 148, 0.16)",
  });

  useEffect(() => {
    if (theme !== "glassmorphism" && theme !== "cinematic") return;
    let cancelled = false;
    void extractArtworkPalette(art, accentColor).then((next) => {
      if (!cancelled) setPalette(next);
    });
    return () => {
      cancelled = true;
    };
  }, [art, accentColor, theme]);

  if (theme !== "glassmorphism" && theme !== "cinematic") {
    return null;
  }

  return (
    <div
      aria-hidden="true"
      className="pointer-events-none absolute inset-0 overflow-hidden"
    >
      {art && (
        <img
          src={art}
          alt=""
          className="absolute inset-0 h-full w-full scale-125 object-cover opacity-25 blur-[80px] saturate-150 transition-opacity duration-700"
        />
      )}
      <div
        className="absolute inset-0 transition-all duration-1000 ease-out"
        style={{
          background: `radial-gradient(circle at 20% 40%, ${palette.primary} 0%, transparent 58%), radial-gradient(circle at 80% 70%, ${palette.secondary} 0%, transparent 60%)`,
        }}
      />
      <div className="absolute inset-0 bg-gradient-to-b from-[#0B0908]/45 via-[#0B0908]/75 to-[#0B0908]" />
    </div>
  );
}
