import { useRef } from "react";
import { Search as SearchIcon, X } from "lucide-react";

const CURATED_SUGGESTIONS = [
  "Kiasmos",
  "Nils Frahm",
  "Bicep",
  "Khruangbin",
  "The Weeknd",
  "Radiohead",
];

interface SearchHeroProps {
  query: string;
  isCompact: boolean;
  onQueryChange: (q: string) => void;
  onSubmit: (q: string) => void;
  onClear: () => void;
  onKeyDown?: (e: React.KeyboardEvent<HTMLInputElement>) => void;
}

export function SearchHero({
  query,
  isCompact,
  onQueryChange,
  onSubmit,
  onClear,
  onKeyDown,
}: SearchHeroProps) {
  const inputRef = useRef<HTMLInputElement | null>(null);

  return (
    <section
      aria-label="Search header"
      className={`transition-all duration-300 ${isCompact ? "space-y-4" : "space-y-6"}`}
    >
      {!isCompact && (
        <div className="space-y-2">
          <p className="type-eyebrow text-[#F0B994]">Discover</p>
          <h1 className="font-editorial text-4xl font-medium tracking-[-0.02em] text-[#F5EDE7] sm:text-[44px] sm:leading-[1.08]">
            Where will the music take you?
          </h1>
          <p className="max-w-xl text-sm leading-relaxed text-[#A39891]">
            Search across songs, artists, albums, and playlists, or drift into a
            mood.
          </p>
        </div>
      )}

      <div className="space-y-3">
        <div className="relative max-w-2xl">
          <div className="group relative flex items-center rounded-2xl border border-white/[0.08] bg-[#120F0E] transition-all duration-200 focus-within:border-[#F0B994]/45 focus-within:bg-[#16110F] focus-within:shadow-[0_0_0_3px_rgba(240,185,148,0.08),0_16px_40px_rgba(0,0,0,0.45)]">
            <SearchIcon className="pointer-events-none ml-4 h-4 w-4 shrink-0 text-[#6F6661] transition-colors group-focus-within:text-[#F0B994]" />
            <input
              ref={inputRef}
              type="search"
              value={query}
              onChange={(e) => onQueryChange(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Escape" && query) {
                  e.preventDefault();
                  onClear();
                  return;
                }
                if (e.key === "Enter") {
                  const trimmed = query.trim();
                  if (trimmed.length >= 2) {
                    onSubmit(trimmed);
                  }
                }
                onKeyDown?.(e);
              }}
              placeholder="Search tracks, artists, albums, or moods..."
              aria-label="Search catalog"
              className="w-full bg-transparent py-3.5 pr-11 pl-3.5 text-[15px] text-[#F5EDE7] placeholder-[#6F6661] outline-none"
            />
            {query && (
              <button
                type="button"
                onClick={() => {
                  onClear();
                  inputRef.current?.focus();
                }}
                aria-label="Clear search"
                className="mr-3 flex h-7 w-7 items-center justify-center rounded-full text-[#6F6661] transition hover:bg-white/[0.06] hover:text-[#F5EDE7]"
              >
                <X className="h-4 w-4" />
              </button>
            )}
          </div>
        </div>

        {!isCompact && (
          <div className="flex flex-wrap items-center gap-2">
            <span className="text-xs text-[#6F6661]">Try:</span>
            {CURATED_SUGGESTIONS.map((term) => (
              <button
                key={term}
                type="button"
                onClick={() => onSubmit(term)}
                className="rounded-full border border-white/[0.08] bg-[#120F0E] px-3 py-1 text-xs font-medium text-[#A39891] transition hover:border-[#F0B994]/35 hover:bg-[#1B1411] hover:text-[#F5EDE7]"
              >
                {term}
              </button>
            ))}
          </div>
        )}
      </div>
    </section>
  );
}
