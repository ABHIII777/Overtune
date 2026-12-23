import { useLayoutEffect, useRef, useState } from "react";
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
  const imgRef = useRef<HTMLImageElement | null>(null);
  const [loaded, setLoaded] = useState(false);
  const [errored, setErrored] = useState(false);

  useLayoutEffect(() => {
    setErrored(false);
    const img = imgRef.current;
    if (img && img.complete && img.naturalWidth > 0) {
      setLoaded(true);
    } else {
      setLoaded(false);
    }
  }, [resolved]);

  const dimClass =
    size === "lg"
      ? "h-64 w-64 sm:h-72 sm:w-72 lg:h-80 lg:w-80 rounded-2xl"
      : "h-14 w-14 rounded-xl";

  return (
    <div
      className={`relative shrink-0 overflow-hidden bg-black ring-1 ring-white/10 transition-transform duration-500 ease-out ${dimClass} ${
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
            <div className="absolute inset-0 animate-pulse bg-white/[0.04]" />
          )}
          <img
            ref={imgRef}
            key={resolved}
            src={resolved}
            alt={albumTitle || title}
            onLoad={() => setLoaded(true)}
            onError={() => setErrored(true)}
            className={`h-full w-full object-contain transition-opacity duration-300 ${
              loaded ? "opacity-100" : "opacity-0"
            }`}
          />
        </>
      ) : (
        <div className="flex h-full w-full items-center justify-center bg-black">
          <Disc3 className={size === "lg" ? "h-16 w-16 text-[#686664]" : "h-6 w-6 text-[#686664]"} />
        </div>
      )}
    </div>
  );
}
