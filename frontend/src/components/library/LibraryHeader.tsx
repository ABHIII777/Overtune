import { ArrowDownUp, Search, X } from "lucide-react";

export type LibraryTab =
  | "all"
  | "songs"
  | "playlists"
  | "albums"
  | "artists"
  | "local";

export type LibrarySortField =
  | "default"
  | "title"
  | "artist"
  | "album"
  | "duration";

export type LibrarySortDir = "asc" | "desc";

interface LibraryHeaderProps {
  title: string;
  subtitle: string;
  activeTab: LibraryTab;
  showTabs: boolean;
  onSelectTab: (tab: LibraryTab) => void;
  counts: {
    tracks: number;
    playlists: number;
    albums: number;
    artists: number;
  };
  filterQuery: string;
  onFilterQueryChange: (q: string) => void;
  sortField?: LibrarySortField;
  sortDir?: LibrarySortDir;
  showSort?: boolean;
  onSortFieldChange?: (field: LibrarySortField) => void;
  onToggleSortDir?: () => void;
}

const TABS: Array<{ id: LibraryTab; label: string }> = [
  { id: "all", label: "All" },
  { id: "playlists", label: "Playlists" },
  { id: "songs", label: "Songs" },
  { id: "albums", label: "Albums" },
  { id: "artists", label: "Artists" },
  { id: "local", label: "Local" },
];

export function LibraryHeader({
  title,
  subtitle,
  activeTab,
  showTabs,
  onSelectTab,
  counts,
  filterQuery,
  onFilterQueryChange,
  sortField = "default",
  sortDir = "asc",
  showSort = false,
  onSortFieldChange,
  onToggleSortDir,
}: LibraryHeaderProps) {
  const hasFilter = filterQuery.trim().length > 0 || sortField !== "default";

  return (
    <header className="space-y-5">
      {title && (
        <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <h1 className="type-page-title text-[#F5EDE7]">{title}</h1>
            <p className="mt-1 text-xs text-[#A39891]">{subtitle}</p>
          </div>

          <div className="font-mono-tech flex flex-wrap items-center gap-3 text-[11px] text-[#6F6661]">
            <span>{counts.tracks} songs</span>
            <span aria-hidden="true">·</span>
            <span>{counts.playlists} playlists</span>
            <span aria-hidden="true">·</span>
            <span>{counts.albums} albums</span>
            <span aria-hidden="true">·</span>
            <span>{counts.artists} artists</span>
          </div>
        </div>
      )}

      <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
        {showTabs ? (
          <nav
            aria-label="Library collections"
            role="tablist"
            className="inline-flex flex-wrap items-center gap-1 rounded-full border border-white/[0.08] bg-[#120F0E] p-1"
          >
            {TABS.map((tab) => {
              const isActive = activeTab === tab.id;
              return (
                <button
                  key={tab.id}
                  type="button"
                  role="tab"
                  aria-selected={isActive}
                  onClick={() => onSelectTab(tab.id)}
                  className={`rounded-full px-3.5 py-1 text-xs font-medium transition ${
                    isActive
                      ? "bg-[#F0B994] text-[#1A120D]"
                      : "text-[#A39891] hover:text-[#F5EDE7]"
                  }`}
                >
                  {tab.label}
                </button>
              );
            })}
          </nav>
        ) : (
          <div />
        )}

        <div className="flex flex-wrap items-center gap-2">
          <div className="relative flex items-center rounded-full border border-white/[0.08] bg-[#120F0E] focus-within:border-[#F0B994]/45">
            <Search className="pointer-events-none ml-3 h-3.5 w-3.5 text-[#6F6661]" />
            <input
              type="search"
              value={filterQuery}
              onChange={(e) => onFilterQueryChange(e.target.value)}
              placeholder="Filter in library..."
              aria-label="Filter in library"
              className="w-44 bg-transparent py-1.5 pr-7 pl-2 text-xs text-[#F5EDE7] placeholder-[#6F6661] outline-none sm:w-52"
            />
            {filterQuery && (
              <button
                type="button"
                onClick={() => onFilterQueryChange("")}
                aria-label="Clear library filter"
                className="mr-2 rounded-full p-0.5 text-[#6F6661] hover:text-[#F5EDE7]"
              >
                <X className="h-3 w-3" />
              </button>
            )}
          </div>

          {showSort && onSortFieldChange && onToggleSortDir && (
            <div className="flex items-center gap-1 rounded-full border border-white/[0.08] bg-[#120F0E] px-2.5 py-1">
              <select
                aria-label="Sort library tracks"
                value={sortField}
                onChange={(e) =>
                  onSortFieldChange(e.target.value as LibrarySortField)
                }
                className="bg-transparent text-xs text-[#A39891] outline-none"
              >
                <option value="default">Recently added</option>
                <option value="title">Title</option>
                <option value="artist">Artist</option>
                <option value="album">Album</option>
                <option value="duration">Duration</option>
              </select>
              {sortField !== "default" && (
                <button
                  type="button"
                  onClick={onToggleSortDir}
                  aria-label={`Sort direction ${sortDir}`}
                  title={sortDir === "asc" ? "Ascending" : "Descending"}
                  className="rounded-full p-0.5 text-[#F0B994] transition hover:bg-white/[0.06]"
                >
                  <ArrowDownUp className="h-3 w-3" />
                </button>
              )}
            </div>
          )}

          {hasFilter && (
            <button
              type="button"
              onClick={() => {
                onFilterQueryChange("");
                onSortFieldChange?.("default");
              }}
              className="text-xs text-[#A39891] transition hover:text-[#F0B994]"
            >
              Reset
            </button>
          )}
        </div>
      </div>
    </header>
  );
}
