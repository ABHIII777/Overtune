import { useState } from "react";
import { motion } from "framer-motion";
import { Bookmark, Check, Disc3, Play } from "lucide-react";
import { highResArtwork } from "../../utils/format";

interface AlbumCardProps {
  title: string;
  subtitle: string;
  subtitleNode?: React.ReactNode;
  artworkUrl: string;
  onOpen: () => void;
  onPlay?: () => void;
  isSaved?: boolean;
  onToggleSave?: () => void;
}

export function AlbumCard({
  title,
  subtitle,
  subtitleNode,
  artworkUrl,
  onOpen,
  onPlay,
  isSaved = false,
  onToggleSave,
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
      <div className="relative aspect-square w-full overflow-hidden rounded-lg bg-black">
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
              className="h-full w-full object-contain transition-transform duration-300 group-hover:scale-[1.02]"
            />
          ) : (
            <div className="flex h-full w-full items-center justify-center bg-black">
              <Disc3 className="h-10 w-10 text-[#686664]" />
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

      <div className="mt-3 flex flex-1 flex-col justify-between text-left">
        <div>
          <button
            type="button"
            onClick={onOpen}
            className="block w-full truncate text-left text-sm font-medium text-zinc-100 hover:underline"
          >
            {title}
          </button>
          {subtitleNode ? (
            <div className="mt-0.5 truncate text-xs text-zinc-400">
              {subtitleNode}
            </div>
          ) : (
            <p className="mt-0.5 truncate text-xs text-zinc-400">{subtitle}</p>
          )}
        </div>

        {onToggleSave && (
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              onToggleSave();
            }}
            aria-label={isSaved ? `Remove ${title} from Library` : `Save ${title} to Library`}
            aria-pressed={isSaved}
            className={`mt-2.5 inline-flex w-fit items-center gap-1.5 rounded-full border px-2.5 py-1 text-[11px] font-medium transition ${
              isSaved
                ? "border-[#E9B995]/45 bg-[#E9B995]/12 text-[#E9B995] hover:bg-[#E9B995]/20"
                : "border-white/[0.1] bg-white/[0.03] text-[#A39891] hover:border-[#E9B995]/35 hover:text-[#F5EDE7]"
            }`}
          >
            {isSaved ? (
              <>
                <Check className="h-3 w-3" />
                Saved
              </>
            ) : (
              <>
                <Bookmark className="h-3 w-3" />
                Save Album
              </>
            )}
          </button>
        )}
      </div>
    </motion.div>
  );
}
