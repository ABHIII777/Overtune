import { useLayoutEffect, useRef, useState } from "react";
import { Disc3 } from "lucide-react";
import { highResArtwork } from "../../../utils/format";

interface AlbumArtworkProps {
  artworkUrl?: string;
  title: string;
  albumTitle: string;
  isPlaying: boolean;
  size?: "lg" | "sm";
  ambientGlow?: string;
}

export function AlbumArtwork({
  artworkUrl,
  title,
  albumTitle,
  isPlaying,
  size = "lg",
  ambientGlow = "rgba(240, 185, 148, 0.2)",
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
      ? "w-[clamp(230px,33vw,430px)] aspect-square rounded-2xl"
      : "h-14 w-14 rounded-xl";

  return (
    <div className="relative flex shrink-0 items-center justify-center">
      {size === "lg" && (
        <div
          aria-hidden="true"
          className="pointer-events-none absolute -inset-6 rounded-full blur-3xl transition-all duration-1000"
          style={{
            background: `radial-gradient(circle, ${ambientGlow} 0%, transparent 72%)`,
            opacity: isPlaying ? 0.95 : 0.6,
          }}
        />
      )}
      <div
        className={`relative shrink-0 overflow-hidden bg-black/90 transition-transform duration-500 ease-out ${dimClass} ${
          size === "lg"
            ? isPlaying
              ? "scale-100 shadow-[0_32px_90px_-16px_rgba(0,0,0,0.85)]"
              : "scale-[0.97] shadow-[0_18px_50px_-14px_rgba(0,0,0,0.7)]"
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
        <div className="flex h-full w-full items-center justify-center bg-black/90">
          <Disc3 className={size === "lg" ? "h-16 w-16 text-[#686664]" : "h-6 w-6 text-[#686664]"} />
        </div>
      )}
      </div>
    </div>
  );
}
