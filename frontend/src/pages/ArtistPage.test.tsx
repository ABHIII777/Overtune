import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { ArtistPage } from "./ArtistPage";
import { overtuneClient } from "../services/overtuneClient";
import * as artistNav from "../utils/artistNav";
import { useUIStore } from "../stores/uiStore";

describe("ArtistPage", () => {
  it("renders cinematic hero, popular tracks, albums, singles, and related artists", async () => {
    const getArtistSpy = vi
      .spyOn(overtuneClient, "getArtist")
      .mockResolvedValue({
        id: "UC-kendrick",
        name: "Kendrick Lamar",
        imageUrl: "https://lh3.googleusercontent.com/kdot=w1440-h1440-l90-rj",
        subscribers: "18M monthly listeners",
        description: "Pulitzer Prize-winning artist from Compton.",
        topTracks: [
          {
            id: "vid-all-stars",
            title: "All The Stars",
            artistId: "UC-kendrick",
            artistName: "Kendrick Lamar & SZA",
            artists: [
              { id: "UC-kendrick", name: "Kendrick Lamar", role: "primary", providerId: "UC-kendrick" },
              { id: "UC-sza", name: "SZA", role: "primary", providerId: "UC-sza" },
            ],
            albumId: "MPREb_bp",
            albumTitle: "Black Panther The Album",
            durationMs: 232000,
            artworkUrl: "https://lh3.googleusercontent.com/bp=w1440-h1440-l90-rj",
            sourceType: "youtube",
            isLiked: false,
            accentColor: "#F0B994",
          },
        ],
        albums: [
          {
            id: "MPREb_gkmc",
            title: "good kid, m.A.A.d city",
            artistId: "UC-kendrick",
            artistName: "Kendrick Lamar",
            releaseYear: 2012,
            albumType: "Album",
            artworkUrl: "https://lh3.googleusercontent.com/gkmc=w1440-h1440-l90-rj",
            trackCount: 12,
            accentColor: "#F0B994",
            tracks: [],
          },
          {
            id: "MPREb_humble",
            title: "HUMBLE.",
            artistId: "UC-kendrick",
            artistName: "Kendrick Lamar",
            releaseYear: 2017,
            albumType: "Single",
            artworkUrl: "https://lh3.googleusercontent.com/humble=w1440-h1440-l90-rj",
            trackCount: 1,
            accentColor: "#F0B994",
            tracks: [],
          },
        ],
        relatedArtists: [
          {
            id: "UC-sza",
            name: "SZA",
            imageUrl: "https://lh3.googleusercontent.com/sza=w1440-h1440-l90-rj",
            subscribers: "52M monthly listeners",
            description: "",
          },
        ],
        playlists: [],
      });

    vi.spyOn(overtuneClient, "isArtistSaved").mockResolvedValue(false);
    vi.spyOn(overtuneClient, "listSavedAlbums").mockResolvedValue([]);
    const openArtistSpy = vi
      .spyOn(artistNav, "openArtistPage")
      .mockResolvedValue();

    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });

    render(
      <QueryClientProvider client={queryClient}>
        <ArtistPage id="UC-kendrick" />
      </QueryClientProvider>
    );

    await waitFor(() => {
      expect(
        screen.getByRole("heading", { name: "Kendrick Lamar" })
      ).toBeInTheDocument();
    });

    expect(screen.getByText(/18M monthly listeners/)).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Popular Tracks" })).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Albums" })).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Singles and EPs" })).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Related Artists" })).toBeInTheDocument();

    // Multi-artist credit on popular track navigates independently
    fireEvent.click(screen.getAllByRole("button", { name: "SZA" })[0]);
    expect(openArtistSpy).toHaveBeenCalledWith("UC-sza", "SZA");

    // Clicking album opens album detail
    fireEvent.click(screen.getByText("good kid, m.A.A.d city"));
    expect(useUIStore.getState().activePage).toBe("album");
    expect(useUIStore.getState().selectedId).toBe("MPREb_gkmc");

    getArtistSpy.mockRestore();
    openArtistSpy.mockRestore();
  });
});
