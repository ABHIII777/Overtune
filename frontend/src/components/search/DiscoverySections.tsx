import { Clock, Disc3, Search as SearchIcon, X } from "lucide-react";
import { IMAGES } from "../../data/midnightCatalog";
import type { Playlist } from "../../services/overtuneClient";
import type { RecentSearchItem } from "../../stores/uiStore";
import { highResArtwork } from "../../utils/format";

interface DiscoveryTile {
  id: string;
  label: string;
  subtitle: string;
  query: string;
  artworkUrl: string;
}

const MOOD_TILES: DiscoveryTile[] = [
  {
    id: "mood-late-night",
    label: "Late Night",
    subtitle: "Nocturnal grooves & city lights",
    query: "late night chill electronic",
    artworkUrl: IMAGES.cardLateNightDrive,
  },
  {
    id: "mood-deep-focus",
    label: "Deep Focus",
    subtitle: "Minimalist & instrumental",
    query: "deep focus ambient piano",
    artworkUrl: IMAGES.tileEverythingIWanted,
  },
  {
    id: "mood-slow-mornings",
    label: "Slow Mornings",
    subtitle: "Warm acoustic & soft indie",
    query: "acoustic morning folk",
    artworkUrl: IMAGES.cardAcousticMornings,
  },
  {
    id: "mood-dreamy",
    label: "Dreamy",
    subtitle: "Lush textures & reverb",
    query: "dream pop shoegaze",
    artworkUrl: IMAGES.cardFallingInLove,
  },
  {
    id: "mood-melancholic",
    label: "Melancholic",
    subtitle: "Reflective & intimate",
    query: "melancholic indie ballad",
    artworkUrl: IMAGES.tileItWillBeOkay,
  },
  {
    id: "mood-high-energy",
    label: "High Energy",
    subtitle: "Driving beats & euphoria",
    query: "melodic house dance",
    artworkUrl: IMAGES.cardGoodVibes,
  },
  {
    id: "mood-nostalgic",
    label: "Warm & Nostalgic",
    subtitle: "Golden hour memories",
    query: "indie soul nostalgic",
    artworkUrl: IMAGES.tileGoldenHour,
  },
  {
    id: "mood-after-hours",
    label: "After Hours",
    subtitle: "Dark synth & R&B",
    query: "after hours dark rnb",
    artworkUrl: IMAGES.cardMidnightMemories,
  },
];

const GENRE_TILES: DiscoveryTile[] = [
  {
    id: "genre-electronic",
    label: "Electronic",
    subtitle: "Deep house, downtempo & IDM",
    query: "electronic downtempo",
    artworkUrl: IMAGES.tileDuskTillDawn,
  },
  {
    id: "genre-indie",
    label: "Indie",
    subtitle: "Modern indie & alt-pop",
    query: "indie pop alternative",
    artworkUrl: IMAGES.heroPerfect,
  },
  {
    id: "genre-ambient",
    label: "Ambient",
    subtitle: "Neo-classical & soundscapes",
    query: "ambient neo classical",
    artworkUrl: IMAGES.tileSomeoneLikeYou,
  },
  {
    id: "genre-jazz",
    label: "Jazz",
    subtitle: "Contemporary & nu-jazz",
    query: "modern jazz instrumental",
    artworkUrl: IMAGES.tileBetterWithYou,
  },
  {
    id: "genre-rnb",
    label: "R&B",
    subtitle: "Soulful & atmospheric R&B",
    query: "alternative rnb soul",
    artworkUrl: IMAGES.sidebarHeartbreakDiaries,
  },
  {
    id: "genre-rock",
    label: "Rock",
    subtitle: "Alt-rock & post-rock",
    query: "alternative rock",
    artworkUrl: IMAGES.cardMidnightMemories,
  },
];

interface DiscoverySectionsProps {
  recentSearches: RecentSearchItem[];
  moodPlaylists?: Playlist[];
  onSelectQuery: (query: string) => void;
  onOpenPlaylist?: (playlistId: string) => void;
  onRemoveRecent: (query: string) => void;
  onClearRecent: () => void;
}

export function DiscoverySections({
  recentSearches,
  moodPlaylists = [],
  onSelectQuery,
  onOpenPlaylist,
  onRemoveRecent,
  onClearRecent,
}: DiscoverySectionsProps) {
  return (
    <div className="space-y-10">
      {/* Recent Searches (only rendered when user has history) */}
      {recentSearches.length > 0 && (
        <section aria-label="Recent searches" className="space-y-3.5">
          <div className="flex items-center justify-between">
            <h2 className="type-section-heading text-[#F5EDE7]">
              Recent searches
            </h2>
            <button
              type="button"
              onClick={onClearRecent}
              className="text-xs text-[#A39891] transition hover:text-[#F0B994]"
            >
              Clear all
            </button>
          </div>

          <div className="grid grid-cols-1 gap-2 sm:grid-cols-2 lg:grid-cols-4">
            {recentSearches.map((item) => {
              const art = item.artworkUrl ? highResArtwork(item.artworkUrl) : "";
              return (
                <div
                  key={item.query}
                  className="group flex items-center gap-3 rounded-xl border border-white/[0.06] bg-[#120F0E] p-2.5 transition hover:border-[#F0B994]/30 hover:bg-[#16110F]"
                >
                  <button
                    type="button"
                    onClick={() => onSelectQuery(item.query)}
                    className="flex min-w-0 flex-1 items-center gap-3 text-left"
                  >
                    <div className="flex h-10 w-10 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-black">
                      {art ? (
                        <img
                          src={art}
                          alt={item.query}
                          loading="lazy"
                          className="h-full w-full object-contain"
                        />
                      ) : (
                        <Clock className="h-4 w-4 text-[#6F6661]" />
                      )}
                    </div>
                    <div className="min-w-0 flex-1">
                      <p className="truncate text-sm font-medium text-[#F5EDE7] group-hover:text-[#F0B994]">
                        {item.query}
                      </p>
                      <p className="truncate text-xs text-[#A39891]">
                        {item.subtitle || "Recent search"}
                      </p>
                    </div>
                  </button>
                  <button
                    type="button"
                    onClick={() => onRemoveRecent(item.query)}
                    aria-label={`Remove ${item.query} from recent searches`}
                    className="rounded-full p-1 text-[#6F6661] opacity-0 transition group-hover:opacity-100 hover:bg-white/[0.06] hover:text-[#F5EDE7] focus-visible:opacity-100"
                  >
                    <X className="h-3.5 w-3.5" />
                  </button>
                </div>
              );
            })}
          </div>
        </section>
      )}

      {/* Explore by Mood */}
      <section aria-label="Explore by mood" className="space-y-4">
        <div className="flex items-baseline justify-between">
          <div>
            <h2 className="type-section-heading text-[#F5EDE7]">
              Explore by mood
            </h2>
            <p className="mt-0.5 text-xs text-[#A39891]">
              Atmospheres curated for the moment
            </p>
          </div>
        </div>

        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
          {moodPlaylists.length > 0 && onOpenPlaylist
            ? moodPlaylists.slice(0, 8).map((playlist) => {
                const art = highResArtwork(playlist.artworkUrl);
                return (
                  <button
                    key={playlist.id}
                    type="button"
                    onClick={() => onOpenPlaylist(playlist.id)}
                    className="group flex flex-col overflow-hidden rounded-xl border border-white/[0.06] bg-[#120F0E] text-left transition duration-300 hover:-translate-y-0.5 hover:border-[#F0B994]/35 hover:bg-[#16110F]"
                  >
                    <div className="relative aspect-square w-full overflow-hidden bg-black">
                      {art ? (
                        <img
                          src={art}
                          alt={playlist.title}
                          loading="lazy"
                          className="h-full w-full object-contain transition-transform duration-500 group-hover:scale-[1.03]"
                        />
                      ) : (
                        <div className="flex h-full w-full items-center justify-center text-[#6F6661]">
                          <Disc3 className="h-8 w-8" />
                        </div>
                      )}
                    </div>
                    <div className="flex items-center justify-between gap-2 px-3.5 py-3">
                      <div className="min-w-0">
                        <p className="font-editorial truncate text-lg font-medium text-[#F5EDE7] group-hover:text-[#F0B994]">
                          {playlist.title}
                        </p>
                        <p className="truncate text-xs text-[#A39891]">
                          {playlist.description ||
                            (playlist.trackCount > 0
                              ? `${playlist.trackCount} tracks`
                              : "Mood playlist")}
                        </p>
                      </div>
                    </div>
                  </button>
                );
              })
            : MOOD_TILES.map((tile) => (
                <button
                  key={tile.id}
                  type="button"
                  onClick={() => onSelectQuery(tile.query)}
                  className="group flex flex-col overflow-hidden rounded-xl border border-white/[0.06] bg-[#120F0E] text-left transition duration-300 hover:-translate-y-0.5 hover:border-[#F0B994]/35 hover:bg-[#16110F]"
                >
                  <div className="relative aspect-[16/10] w-full overflow-hidden bg-black">
                    <img
                      src={tile.artworkUrl}
                      alt={tile.label}
                      loading="lazy"
                      className="h-full w-full object-contain transition-transform duration-500 group-hover:scale-[1.03]"
                    />
                  </div>
                  <div className="flex items-center justify-between gap-2 px-3.5 py-3">
                    <div className="min-w-0">
                      <p className="font-editorial truncate text-lg font-medium text-[#F5EDE7] group-hover:text-[#F0B994]">
                        {tile.label}
                      </p>
                      <p className="truncate text-xs text-[#A39891]">
                        {tile.subtitle}
                      </p>
                    </div>
                    <SearchIcon className="h-3.5 w-3.5 shrink-0 text-[#6F6661] transition group-hover:text-[#F0B994]" />
                  </div>
                </button>
              ))}
        </div>
      </section>

      {/* Explore Genres */}
      <section aria-label="Explore genres" className="space-y-4">
        <div>
          <h2 className="type-section-heading text-[#F5EDE7]">
            Explore genres
          </h2>
          <p className="mt-0.5 text-xs text-[#A39891]">
            Dive into sounds across the catalog
          </p>
        </div>

        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-6">
          {GENRE_TILES.map((tile) => (
            <button
              key={tile.id}
              type="button"
              onClick={() => onSelectQuery(tile.query)}
              className="group flex flex-col overflow-hidden rounded-xl border border-white/[0.06] bg-[#120F0E] p-2.5 text-left transition duration-300 hover:-translate-y-0.5 hover:border-[#F0B994]/35 hover:bg-[#16110F]"
            >
              <div className="relative aspect-square w-full overflow-hidden rounded-lg bg-black">
                {tile.artworkUrl ? (
                  <img
                    src={tile.artworkUrl}
                    alt={tile.label}
                    loading="lazy"
                    className="h-full w-full object-contain transition-transform duration-500 group-hover:scale-[1.03]"
                  />
                ) : (
                  <div className="flex h-full w-full items-center justify-center">
                    <Disc3 className="h-8 w-8 text-[#6F6661]" />
                  </div>
                )}
              </div>
              <p className="mt-2.5 truncate text-sm font-semibold text-[#F5EDE7] group-hover:text-[#F0B994]">
                {tile.label}
              </p>
              <p className="truncate text-[11px] text-[#A39891]">
                {tile.subtitle}
              </p>
            </button>
          ))}
        </div>
      </section>
    </div>
  );
}
