import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { GlobalDiscoverySection } from "./GlobalDiscoverySection";
import { overtuneClient } from "../../services/overtuneClient";
import { useUIStore } from "../../stores/uiStore";

describe("GlobalDiscoverySection", () => {
  it("switches language, mood, and genre filters and navigates to playlists", async () => {
    const taxSpy = vi
      .spyOn(overtuneClient, "getDiscoveryTaxonomy")
      .mockResolvedValue({
        languages: [
          { id: "all", label: "All Languages" },
          { id: "hindi", label: "Hindi" },
          { id: "korean", label: "Korean" },
        ],
        moods: [
          { id: "all", label: "All Moods" },
          { id: "romantic", label: "Romantic" },
          { id: "chill", label: "Chill" },
        ],
        genres: [
          { id: "all", label: "All Genres" },
          { id: "k-pop", label: "K-Pop" },
        ],
      });

    const discSpy = vi
      .spyOn(overtuneClient, "discoverGlobal")
      .mockImplementation(async (lang, mood, genre) => ({
        language: lang,
        mood,
        genre,
        partial: false,
        usedFallback: false,
        collections: [
          {
            id: `VL-${lang}-${mood}-${genre}`,
            title: `${lang} ${mood} Mix`,
            subtitle: "Curated global playlist",
            artworkUrl: "https://lh3.googleusercontent.com/mix=w1440-h1440-l90-rj",
            languages: lang === "all" ? ["Global"] : [lang],
            moods: mood === "all" ? [] : [mood],
            playlist: {
              id: `VL-${lang}-${mood}-${genre}`,
              title: `${lang} ${mood} Mix`,
              description: "Curated global playlist",
              artworkUrl: "https://lh3.googleusercontent.com/mix=w1440-h1440-l90-rj",
              trackCount: 10,
              accentColor: "#F0B994",
              tracks: [],
            },
          },
        ],
      }));

    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });

    render(
      <QueryClientProvider client={queryClient}>
        <GlobalDiscoverySection onPlayPlaylistTracks={vi.fn()} />
      </QueryClientProvider>
    );

    await waitFor(() => {
      expect(screen.getByText("all all Mix")).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole("button", { name: "Hindi" }));
    fireEvent.click(screen.getByRole("button", { name: "Romantic" }));

    await waitFor(() => {
      expect(discSpy).toHaveBeenCalledWith("hindi", "romantic", "all");
      expect(screen.getByText("hindi romantic Mix")).toBeInTheDocument();
    });

    fireEvent.click(screen.getByText("hindi romantic Mix"));
    expect(useUIStore.getState().activePage).toBe("playlist");
    expect(useUIStore.getState().selectedId).toBe("VL-hindi-romantic-all");

    taxSpy.mockRestore();
    discSpy.mockRestore();
  });
});
