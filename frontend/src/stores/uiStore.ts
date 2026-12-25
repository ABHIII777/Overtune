import { create } from "zustand";

export type NavPage =
  | "home"
  | "explore"
  | "search"
  | "library"
  | "playlists"
  | "albums"
  | "artists"
  | "liked"
  | "local"
  | "album"
  | "playlist"
  | "artist"
  | "now-playing"
  | "queue"
  | "lyrics"
  | "settings";

export type ThemeMode =
  | "material-dark"
  | "glassmorphism"
  | "neumorphism"
  | "cinematic";

const THEME_STORAGE_KEY = "overtune:theme";

function isThemeMode(value: string | null): value is ThemeMode {
  return (
    value === "material-dark" ||
    value === "glassmorphism" ||
    value === "neumorphism" ||
    value === "cinematic"
  );
}

export function loadSavedTheme(): ThemeMode {
  try {
    if (typeof window === "undefined") return "material-dark";
    const param = new URLSearchParams(window.location.search).get("theme");
    if (isThemeMode(param)) {
      return param;
    }
    if (!window.localStorage) return "material-dark";
    const raw = window.localStorage.getItem(THEME_STORAGE_KEY);
    if (isThemeMode(raw)) {
      return raw;
    }
    return "material-dark";
  } catch {
    return "material-dark";
  }
}

export function saveTheme(theme: ThemeMode) {
  try {
    if (typeof window === "undefined" || !window.localStorage) return;
    window.localStorage.setItem(THEME_STORAGE_KEY, theme);
  } catch {
    // ignore storage errors
  }
}

export function applyThemeToDocument(theme: ThemeMode) {
  if (typeof document === "undefined") return;
  const root = document.documentElement;
  root.classList.remove("light");
  root.classList.add("dark");
  root.setAttribute("data-theme", theme);
}

interface NavEntry {
  page: NavPage;
  selectedId: string | null;
}

export interface RecentSearchItem {
  query: string;
  subtitle?: string;
  artworkUrl?: string;
  kind?: "query" | "track" | "artist" | "album" | "playlist";
  timestamp: number;
}

const RECENT_SEARCHES_KEY = "overtune:recent-searches";

function loadRecentSearches(): RecentSearchItem[] {
  try {
    if (typeof window === "undefined" || !window.localStorage) return [];
    const raw = window.localStorage.getItem(RECENT_SEARCHES_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed.slice(0, 8) : [];
  } catch {
    return [];
  }
}

function saveRecentSearches(items: RecentSearchItem[]) {
  try {
    if (typeof window === "undefined" || !window.localStorage) return;
    window.localStorage.setItem(RECENT_SEARCHES_KEY, JSON.stringify(items));
  } catch {
    // ignore storage quota / privacy mode errors
  }
}

interface UIState {
  activePage: NavPage;
  selectedId: string | null;
  searchQuery: string;
  recentSearches: RecentSearchItem[];
  theme: ThemeMode;
  history: NavEntry[];
  historyIndex: number;
  navigate: (page: NavPage, id?: string | null) => void;
  goBack: () => void;
  goForward: () => void;
  setSearchQuery: (query: string) => void;
  addRecentSearch: (item: Omit<RecentSearchItem, "timestamp">) => void;
  removeRecentSearch: (query: string) => void;
  clearRecentSearches: () => void;
  setTheme: (theme: ThemeMode) => void;
}

function loadInitialRoute(): NavEntry {
  try {
    if (typeof window === "undefined") return { page: "home", selectedId: null };
    const params = new URLSearchParams(window.location.search);
    const page = params.get("page") as NavPage | null;
    const id = params.get("id");
    if (
      page === "home" ||
      page === "search" ||
      page === "explore" ||
      page === "library" ||
      page === "liked" ||
      page === "playlists" ||
      page === "albums" ||
      page === "artists" ||
      page === "artist" ||
      page === "album" ||
      page === "playlist" ||
      page === "now-playing" ||
      page === "queue" ||
      page === "lyrics" ||
      page === "settings"
    ) {
      return { page, selectedId: id ?? null };
    }
  } catch {
    // ignore URL errors
  }
  return { page: "home", selectedId: null };
}

const INITIAL_ROUTE = loadInitialRoute();

export const useUIStore = create<UIState>((set) => ({
  activePage: INITIAL_ROUTE.page,
  selectedId: INITIAL_ROUTE.selectedId,
  searchQuery: "",
  recentSearches: loadRecentSearches(),
  theme: loadSavedTheme(),
  history: [INITIAL_ROUTE],
  historyIndex: 0,
  navigate: (page, id = null) =>
    set((state) => {
      if (state.activePage === page && state.selectedId === id) {
        return state;
      }
      const nextHistory = state.history.slice(0, state.historyIndex + 1);
      nextHistory.push({ page, selectedId: id });
      return {
        activePage: page,
        selectedId: id,
        history: nextHistory,
        historyIndex: nextHistory.length - 1,
      };
    }),
  goBack: () =>
    set((state) => {
      if (state.historyIndex <= 0) return state;
      const nextIdx = state.historyIndex - 1;
      const entry = state.history[nextIdx];
      return {
        activePage: entry.page,
        selectedId: entry.selectedId,
        historyIndex: nextIdx,
      };
    }),
  goForward: () =>
    set((state) => {
      if (state.historyIndex >= state.history.length - 1) return state;
      const nextIdx = state.historyIndex + 1;
      const entry = state.history[nextIdx];
      return {
        activePage: entry.page,
        selectedId: entry.selectedId,
        historyIndex: nextIdx,
      };
    }),
  setSearchQuery: (searchQuery) => set({ searchQuery }),
  addRecentSearch: (item) =>
    set((state) => {
      const q = item.query.trim();
      if (q.length < 2) return state;
      const filtered = state.recentSearches.filter(
        (r) => r.query.toLowerCase() !== q.toLowerCase()
      );
      const next: RecentSearchItem[] = [
        { ...item, query: q, timestamp: Date.now() },
        ...filtered,
      ].slice(0, 8);
      saveRecentSearches(next);
      return { recentSearches: next };
    }),
  removeRecentSearch: (query) =>
    set((state) => {
      const next = state.recentSearches.filter(
        (r) => r.query.toLowerCase() !== query.toLowerCase()
      );
      saveRecentSearches(next);
      return { recentSearches: next };
    }),
  clearRecentSearches: () => {
    saveRecentSearches([]);
    set({ recentSearches: [] });
  },
  setTheme: (theme) => {
    saveTheme(theme);
    applyThemeToDocument(theme);
    set({ theme });
  },
}));
