import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Disc3, Globe2, Play, RotateCcw } from "lucide-react";
import { overtuneClient, type Track } from "../../services/overtuneClient";
import { useUIStore } from "../../stores/uiStore";
import { highResArtwork } from "../../utils/format";

interface GlobalDiscoverySectionProps {
  onPlayPlaylistTracks: (tracks: Track[]) => void;
}

export function GlobalDiscoverySection({
  onPlayPlaylistTracks,
}: GlobalDiscoverySectionProps) {
  const navigate = useUIStore((s) => s.navigate);
  const [language, setLanguage] = useState("all");
  const [mood, setMood] = useState("all");
  const [genre, setGenre] = useState("all");

  const { data: taxonomy } = useQuery({
    queryKey: ["discovery", "taxonomy"],
    queryFn: () => overtuneClient.getDiscoveryTaxonomy(),
    staleTime: 60 * 60 * 1000,
  });

  const {
    data: discovery,
    isLoading,
    isError,
    refetch,
  } = useQuery({
    queryKey: ["discovery", "global", language, mood, genre],
    queryFn: () => overtuneClient.discoverGlobal(language, mood, genre),
    staleTime: 10 * 60 * 1000,
    retry: 1,
  });

  const languages = taxonomy?.languages ?? [];
  const moods = taxonomy?.moods ?? [];
  const genres = taxonomy?.genres ?? [];
  const collections = discovery?.collections ?? [];
  const hasActiveFilter =
    language !== "all" || mood !== "all" || genre !== "all";

  const handlePlayCollection = async (
    playlistId: string,
    embeddedTracks: Track[] | null
  ) => {
    if (embeddedTracks && embeddedTracks.length > 0) {
      onPlayPlaylistTracks(embeddedTracks);
      return;
    }
    try {
      const full = await overtuneClient.getPlaylist(playlistId);
      const tracks = full.tracks ?? [];
      if (tracks.length > 0) {
        onPlayPlaylistTracks(tracks);
        return;
      }
    } catch {
      // Fallback to opening playlist detail page
    }
    navigate("playlist", playlistId);
  };

  return (
    <section
      aria-label="Global Mood Discovery"
      className="mt-[34px] space-y-4"
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-2.5">
          <Globe2 className="h-4 w-4 text-[#F0B994]" />
          <h2 className="m-section-title">Explore by Mood & Culture</h2>
          <span className="hidden text-[11px] text-[#7B7470] sm:inline">
            Languages, moods &amp; genres worldwide
          </span>
        </div>

        <div className="flex items-center gap-2">
          {genres.length > 0 && (
            <select
              aria-label="Filter by genre or culture"
              value={genre}
              onChange={(e) => setGenre(e.target.value)}
              className="rounded-full border border-white/[0.08] bg-[#121212] px-3 py-1 text-[11.5px] font-medium text-[#D8D0CA] outline-none transition hover:border-[#F0B994]/35 focus:border-[#F0B994]/50"
            >
              {genres.map((g) => (
                <option key={g.id} value={g.id} className="bg-[#120F0E]">
                  {g.label}
                </option>
              ))}
            </select>
          )}

          {hasActiveFilter && (
            <button
              type="button"
              onClick={() => {
                setLanguage("all");
                setMood("all");
                setGenre("all");
              }}
              className="inline-flex items-center gap-1 rounded-full border border-white/[0.08] bg-[#121212] px-2.5 py-1 text-[11px] text-[#A39891] transition hover:border-[#F0B994]/35 hover:text-[#F5EDE7]"
            >
              <RotateCcw className="h-3 w-3" />
              Reset
            </button>
          )}
        </div>
      </div>

      {/* Language Filter Strip */}
      {languages.length > 0 && (
        <div
          aria-label="Languages"
          className="flex items-center gap-1.5 overflow-x-auto pb-1"
        >
          {languages.map((lang) => {
            const active = language === lang.id;
            return (
              <button
                key={lang.id}
                type="button"
                aria-pressed={active}
                onClick={() => setLanguage(lang.id)}
                className={`shrink-0 rounded-full border px-3 py-1 text-[11.5px] font-medium transition ${
                  active
                    ? "border-[#F0B994]/50 bg-[#F0B994]/15 text-[#F0B994]"
                    : "border-white/[0.07] bg-[#121212] text-[#9E948E] hover:border-white/[0.14] hover:text-[#F5EDE7]"
                }`}
              >
                {lang.label}
              </button>
            );
          })}
        </div>
      )}

      {/* Mood Filter Strip */}
      {moods.length > 0 && (
        <div
          aria-label="Moods"
          className="flex items-center gap-1.5 overflow-x-auto pb-1"
        >
          {moods.map((m) => {
            const active = mood === m.id;
            return (
              <button
                key={m.id}
                type="button"
                aria-pressed={active}
                onClick={() => setMood(m.id)}
                className={`shrink-0 rounded-full border px-2.5 py-1 text-[11px] font-medium transition ${
                  active
                    ? "border-[#F0B994]/45 bg-[#F0B994] text-[#1A120D]"
                    : "border-white/[0.06] bg-white/[0.025] text-[#8E857F] hover:border-white/[0.12] hover:text-[#F5EDE7]"
                }`}
              >
                {m.label}
              </button>
            );
          })}
        </div>
      )}

      {/* Results */}
      {isLoading ? (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
          {Array.from({ length: 5 }).map((_, i) => (
            <div
              key={i}
              className="aspect-square animate-pulse rounded-[12px] bg-[#121212]"
            />
          ))}
        </div>
      ) : isError ? (
        <div className="flex items-center justify-between rounded-[12px] border border-white/[0.06] bg-[#121212] px-5 py-4 text-xs text-[#A39891]">
          <span>Unable to load global discovery playlists right now.</span>
          <button
            type="button"
            onClick={() => void refetch()}
            className="rounded-full bg-[#F0B994] px-3.5 py-1 font-semibold text-[#1A120D] hover:bg-[#F7C9A6]"
          >
            Retry
          </button>
        </div>
      ) : collections.length === 0 ? (
        <div className="rounded-[12px] border border-white/[0.06] bg-[#121212] px-6 py-8 text-center">
          <p className="text-sm font-medium text-[#F5EDE7]">
            No playlists found for this combination
          </p>
          <p className="mt-1 text-xs text-[#9E948E]">
            Try broadening your language, mood, or genre filter to discover more
            music.
          </p>
        </div>
      ) : (
        <div className="space-y-2">
          {discovery?.usedFallback && (
            <p className="text-[11px] text-[#9E948E]">
              Showing closely related playlists alongside exact matches.
            </p>
          )}
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
            {collections.slice(0, 10).map((col) => {
              const art = highResArtwork(col.artworkUrl);
              const badges = [
                ...(col.languages ?? []),
                ...(col.moods ?? []),
                ...(col.genres ?? []),
              ].slice(0, 2);

              return (
                <div
                  key={col.id}
                  role="button"
                  tabIndex={0}
                  onClick={() => navigate("playlist", col.id)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" || e.key === " ") {
                      e.preventDefault();
                      navigate("playlist", col.id);
                    }
                  }}
                  className="group relative flex cursor-pointer flex-col overflow-hidden rounded-[12px] bg-[#121212] ring-1 ring-white/[0.06] transition duration-300 hover:-translate-y-0.5 hover:ring-[#F0B994]/35"
                >
                  <div className="relative aspect-square w-full overflow-hidden bg-black">
                    {art ? (
                      <img
                        src={art}
                        alt={col.title}
                        loading="lazy"
                        className="h-full w-full object-contain transition-transform duration-500 group-hover:scale-[1.03]"
                      />
                    ) : (
                      <div className="flex h-full w-full items-center justify-center text-[#6F6661]">
                        <Disc3 strokeWidth={1.2} className="h-9 w-9" />
                      </div>
                    )}
                    <button
                      type="button"
                      aria-label={`Play ${col.title}`}
                      onClick={(e) => {
                        e.stopPropagation();
                        void handlePlayCollection(
                          col.id,
                          col.playlist?.tracks ?? null
                        );
                      }}
                      className="absolute right-2.5 bottom-2.5 flex h-8 w-8 items-center justify-center rounded-full bg-[#F2E6DA] text-[#1A120D] opacity-90 shadow-lg transition hover:scale-105 hover:bg-white group-hover:opacity-100"
                    >
                      <Play className="ml-0.5 h-3.5 w-3.5 fill-current" />
                    </button>
                  </div>

                  <div className="flex flex-1 flex-col justify-between gap-1.5 px-3.5 py-2.5">
                    <div className="min-w-0">
                      <p className="truncate text-[13.5px] font-semibold text-[#F5EDE7] group-hover:text-[#F0B994]">
                        {col.title}
                      </p>
                      {col.subtitle && (
                        <p className="mt-0.5 truncate text-[11px] text-[#9E948E]">
                          {col.subtitle}
                        </p>
                      )}
                    </div>
                    {badges.length > 0 && (
                      <div className="flex flex-wrap gap-1 pt-0.5">
                        {badges.map((tag) => (
                          <span
                            key={tag}
                            className="rounded-full bg-white/[0.05] px-2 py-0.5 text-[10px] text-[#A39891]"
                          >
                            {tag}
                          </span>
                        ))}
                      </div>
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        </div>
      )}
    </section>
  );
}
