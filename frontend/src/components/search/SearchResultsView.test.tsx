import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { SearchResultsView } from "./SearchResultsView";
import { Status } from "../../../bindings/overtune/internal/playback/models";
import * as artistNav from "../../utils/artistNav";
import type { Album, Track } from "../../services/overtuneClient";

const SAMPLE_TRACK: Track = {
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
  artworkUrl: "https://lh3.googleusercontent.com/song=w1440-h1440-l90-rj",
  sourceType: "youtube",
  isLiked: false,
  accentColor: "#E9B995",
};

const SAMPLE_ALBUM: Album = {
  id: "MPREb_bp",
  title: "Black Panther The Album",
  artistId: "UC-kendrick",
  artistName: "Kendrick Lamar & SZA",
  artists: [
    { id: "UC-kendrick", name: "Kendrick Lamar", role: "primary", providerId: "UC-kendrick" },
    { id: "UC-sza", name: "SZA", role: "primary", providerId: "UC-sza" },
  ],
  releaseYear: 2018,
  artworkUrl: "https://lh3.googleusercontent.com/album=w1440-h1440-l90-rj",
  trackCount: 14,
  accentColor: "#E9B995",
  tracks: null,
};

describe("SearchResultsView", () => {
  it("renders separate Songs and Albums sections, handles Save Album without opening album, and supports multi-artist clicks", () => {
    const openArtistSpy = vi
      .spyOn(artistNav, "openArtistPage")
      .mockResolvedValue();
    const onOpenAlbum = vi.fn();
    const onToggleSaveAlbum = vi.fn();

    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });

    render(
      <QueryClientProvider client={queryClient}>
        <SearchResultsView
          query="All The Stars"
          isLoading={false}
          isError={false}
          tracks={[SAMPLE_TRACK]}
          albums={[SAMPLE_ALBUM]}
          artists={[]}
          playlists={[]}
          savedAlbumIds={new Set()}
          continuation=""
          playbackStatus={Status.StatusStopped}
          onRetry={vi.fn()}
          onLoadMore={vi.fn()}
          onPlayTrack={vi.fn()}
          onAddToQueue={vi.fn()}
          onToggleLike={vi.fn()}
          onToggleSaveAlbum={onToggleSaveAlbum}
          onOpenArtist={vi.fn()}
          onOpenAlbum={onOpenAlbum}
          onOpenPlaylist={vi.fn()}
          onRefineQuery={vi.fn()}
        />
      </QueryClientProvider>
    );

    expect(screen.getByRole("region", { name: "Songs" })).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Albums" })).toBeInTheDocument();
    expect(screen.getAllByText("03:52").length).toBeGreaterThan(0);

    const saveBtn = screen.getByRole("button", {
      name: "Save Black Panther The Album to Library",
    });
    fireEvent.click(saveBtn);
    expect(onToggleSaveAlbum).toHaveBeenCalledWith(SAMPLE_ALBUM);
    expect(onOpenAlbum).not.toHaveBeenCalled();

    // Clicking album title opens the album detail page
    const albumTitles = screen.getAllByText("Black Panther The Album");
    fireEvent.click(albumTitles[albumTitles.length - 1]);
    expect(onOpenAlbum).toHaveBeenCalledWith("MPREb_bp");

    // Clicking SZA on the album card navigates to SZA's artist page
    const szaButtons = screen.getAllByRole("button", { name: "SZA" });
    fireEvent.click(szaButtons[szaButtons.length - 1]);
    expect(openArtistSpy).toHaveBeenCalledWith("UC-sza", "SZA");

    openArtistSpy.mockRestore();
  });

  it("renders Saved state when album is already in library", () => {
    render(
      <SearchResultsView
        query="Black Panther"
        isLoading={false}
        isError={false}
        tracks={[]}
        albums={[SAMPLE_ALBUM]}
        artists={[]}
        playlists={[]}
        savedAlbumIds={new Set(["MPREb_bp"])}
        continuation=""
        playbackStatus={Status.StatusStopped}
        onRetry={vi.fn()}
        onLoadMore={vi.fn()}
        onPlayTrack={vi.fn()}
        onAddToQueue={vi.fn()}
        onToggleLike={vi.fn()}
        onToggleSaveAlbum={vi.fn()}
        onOpenArtist={vi.fn()}
        onOpenAlbum={vi.fn()}
        onOpenPlaylist={vi.fn()}
        onRefineQuery={vi.fn()}
      />
    );

    const savedBtn = screen.getByRole("button", {
      name: "Remove Black Panther The Album from Library",
    });
    expect(savedBtn).toHaveAttribute("aria-pressed", "true");
  });
});
