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

interface UIState {
  activePage: NavPage;
  selectedId: string | null;
  searchQuery: string;
  theme: ThemeMode;
  navigate: (page: NavPage, id?: string | null) => void;
  setSearchQuery: (query: string) => void;
  setTheme: (theme: ThemeMode) => void;
}

export const useUIStore = create<UIState>((set) => ({
  activePage: "home",
  selectedId: null,
  searchQuery: "",
  theme: "dark",
  navigate: (page, id = null) =>
    set({
      activePage: page,
      selectedId: id,
    }),
  setSearchQuery: (searchQuery) => set({ searchQuery }),
  setTheme: (theme) => set({ theme }),
}));
