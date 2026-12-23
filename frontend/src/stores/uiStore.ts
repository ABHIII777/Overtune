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

export type ThemeMode = "dark" | "light" | "system";

interface NavEntry {
  page: NavPage;
  selectedId: string | null;
}

interface UIState {
  activePage: NavPage;
  selectedId: string | null;
  searchQuery: string;
  theme: ThemeMode;
  history: NavEntry[];
  historyIndex: number;
  navigate: (page: NavPage, id?: string | null) => void;
  goBack: () => void;
  goForward: () => void;
  setSearchQuery: (query: string) => void;
  setTheme: (theme: ThemeMode) => void;
}

export const useUIStore = create<UIState>((set) => ({
  activePage: "home",
  selectedId: null,
  searchQuery: "",
  theme: "dark",
  history: [{ page: "home", selectedId: null }],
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
  setTheme: (theme) => set({ theme }),
}));
