import { create } from "zustand";

export type NavPage =
  | "home"
  | "search"
  | "library"
  | "liked"
  | "album"
  | "playlist"
  | "artist"
  | "now-playing"
  | "queue"
  | "settings";

interface UIState {
  activePage: NavPage;
  selectedId: string | null;
  searchQuery: string;
  navigate: (page: NavPage, id?: string | null) => void;
  setSearchQuery: (query: string) => void;
}

export const useUIStore = create<UIState>((set) => ({
  activePage: "home",
  selectedId: null,
  searchQuery: "",
  navigate: (page, id = null) =>
    set({
      activePage: page,
      selectedId: id,
    }),
  setSearchQuery: (searchQuery) => set({ searchQuery }),
}));
