import { useEffect, useState } from "react";
import { Disc3 } from "lucide-react";
import { highResArtwork } from "../../../utils/format";

interface AlbumArtworkProps {
  artworkUrl?: string;
  title: string;
  albumTitle: string;
  isPlaying: boolean;
  size?: "lg" | "sm";
}

export function AlbumArtwork({
  artworkUrl,
  title,
  albumTitle,
  isPlaying,
  size = "lg",
}: AlbumArtworkProps) {
  const resolved = highResArtwork(artworkUrl);
  const [loaded, setLoaded] = useState(false);
  const [errored, setErrored] = useState(false);

  useEffect(() => {
    setLoaded(false);
    setErrored(false);
  }, [resolved]);

  const dimClass =
    size === "lg"
      ? "h-64 w-64 sm:h-72 sm:w-72 lg:h-80 lg:w-80 rounded-2xl"
      : "h-14 w-14 rounded-xl";

  return (
    <div
      className={`relative shrink-0 overflow-hidden bg-zinc-900/90 ring-1 ring-white/15 transition-transform duration-500 ease-out ${dimClass} ${
        size === "lg"
          ? isPlaying
            ? "scale-100 shadow-[0_24px_70px_-15px_rgba(0,0,0,0.75)]"
            : "scale-[0.96] shadow-[0_14px_40px_-12px_rgba(0,0,0,0.6)]"
          : "shadow-lg"
      }`}
    >
      {resolved && !errored ? (
        <>
          {!loaded && (
            <div className="absolute inset-0 animate-pulse bg-white/[0.06]" />
          )}
          <img
            src={resolved}
            alt={albumTitle || title}
            onLoad={() => setLoaded(true)}
            onError={() => setErrored(true)}
            className={`h-full w-full object-cover transition-opacity duration-300 ${
              loaded ? "opacity-100" : "opacity-0"
            }`}
          />
        </>
      ) : (
        <div className="flex h-full w-full items-center justify-center bg-gradient-to-br from-sky-500/20 via-indigo-500/15 to-zinc-900">
          <Disc3 className={size === "lg" ? "h-16 w-16 text-zinc-500" : "h-6 w-6 text-zinc-500"} />
        </div>
      )}
    </div>
  );
}
