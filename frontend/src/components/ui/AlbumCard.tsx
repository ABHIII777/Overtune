import { useState } from "react";
import { motion } from "framer-motion";
import { Disc3, Play } from "lucide-react";
import { highResArtwork } from "../../utils/format";

interface AlbumCardProps {
  title: string;
  subtitle: string;
  artworkUrl: string;
  onOpen: () => void;
  onPlay?: () => void;
}

export function AlbumCard({
  title,
  subtitle,
  artworkUrl,
  onOpen,
  onPlay,
}: AlbumCardProps) {
  const [imgError, setImgError] = useState(false);
  const resolvedArtwork = highResArtwork(artworkUrl);
  const showImage = Boolean(resolvedArtwork) && !imgError;

  return (
    <motion.div
      whileHover={{ y: -2 }}
      transition={{ duration: 0.18 }}
      className="group relative flex flex-col rounded-xl border border-white/[0.06] bg-[#141720]/80 p-3 transition-colors hover:border-white/[0.12] hover:bg-[#191d28]"
    >
      <div className="relative aspect-square w-full overflow-hidden rounded-lg bg-zinc-900">
        <button
          type="button"
          onClick={onOpen}
          className="block h-full w-full text-left"
        >
          {showImage ? (
            <img
              src={resolvedArtwork}
              alt={title}
              onError={() => setImgError(true)}
              className="h-full w-full object-cover transition-transform duration-300 group-hover:scale-[1.03]"
            />
          ) : (
            <div className="flex h-full w-full items-center justify-center bg-gradient-to-br from-sky-500/20 via-indigo-500/15 to-zinc-900">
              <Disc3 className="h-10 w-10 text-zinc-500" />
            </div>
          )}
        </button>
        {onPlay && (
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              onPlay();
            }}
            aria-label={`Play ${title}`}
            className="absolute right-2.5 bottom-2.5 flex h-9 w-9 translate-y-1 items-center justify-center rounded-full bg-white text-zinc-950 opacity-0 shadow-lg transition-all group-hover:translate-y-0 group-hover:opacity-100 hover:scale-105"
          >
            <Play className="h-4 w-4 fill-zinc-950 ml-0.5" />
          </button>
        )}
      </div>

      <button
        type="button"
        onClick={onOpen}
        className="mt-3 text-left"
      >
        <p className="truncate text-sm font-medium text-zinc-100">{title}</p>
        <p className="mt-0.5 truncate text-xs text-zinc-400">{subtitle}</p>
      </button>
    </motion.div>
  );
}
