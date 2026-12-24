import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { PersonalizedDiscoverySections } from "./PersonalizedDiscoverySections";
import { overtuneClient } from "../../services/overtuneClient";
import {
  CandidateSource,
  FeedEntityType,
  FeedbackType,
} from "../../../bindings/overtune/internal/recommendations/models";

describe("PersonalizedDiscoverySections", () => {
  it("renders dynamic sections, handles navigation, and submits feedback", async () => {
    const onPlayTrack = vi.fn();
    const onOpenAlbum = vi.fn();
    const onOpenArtist = vi.fn();

    vi.spyOn(overtuneClient, "getHomeFeed").mockResolvedValue({
      generatedAt: 1700000000,
      profileVersion: 2,
      isColdStart: false,
      fromCache: true,
      stale: false,
      sections: [
        {
          id: "made_for_you",
          title: "Made For You",
          subtitle: "Blended from Muse & Synth",
          type: FeedEntityType.FeedEntityTrack,
          generatedAt: 1700000000,
          expiresAt: 1700001200,
          items: [
            {
              stableId: "trk-1",
              entityType: FeedEntityType.FeedEntityTrack,
              score: 0.92,
              reason: "Because you listen to Muse",
              source: CandidateSource.SourceSameArtist,
              track: {
                id: "trk-1",
                title: "Starlight",
                artistId: "art-1",
                artistName: "Muse",
                albumId: "alb-1",
                albumTitle: "Black Holes",
                durationMs: 240000,
                artworkUrl: "",
                sourceType: "youtube",
                isLiked: true,
                accentColor: "#F0B994",
              },
              album: null,
              artist: null,
            },
          ],
        },
        {
          id: "personalized_albums",
          title: "Albums For You",
          subtitle: "Records aligned with your taste",
          type: FeedEntityType.FeedEntityAlbum,
          generatedAt: 1700000000,
          expiresAt: 1700001200,
          items: [
            {
              stableId: "alb-1",
              entityType: FeedEntityType.FeedEntityAlbum,
              score: 0.8,
              reason: "Album for your taste",
              source: CandidateSource.SourceLibrary,
              track: null,
              album: {
                id: "alb-1",
                title: "Absolution",
                artistId: "art-1",
                artistName: "Muse",
                releaseYear: 2003,
                artworkUrl: "",
                trackCount: 12,
                accentColor: "#F0B994",
                tracks: [],
              },
              artist: null,
            },
          ],
        },
        {
          id: "artists_for_you",
          title: "Artists For You",
          subtitle: "Creators shaping your profile",
          type: FeedEntityType.FeedEntityArtist,
          generatedAt: 1700000000,
          expiresAt: 1700001200,
          items: [
            {
              stableId: "art-1",
              entityType: FeedEntityType.FeedEntityArtist,
              score: 0.85,
              reason: "Artist you explore",
              source: CandidateSource.SourceRelatedArtist,
              track: null,
              album: null,
              artist: {
                id: "art-1",
                name: "Muse",
                imageUrl: "",
                subscribers: "5M",
                description: "",
              },
            },
          ],
        },
      ],
    });

    const fbSpy = vi
      .spyOn(overtuneClient, "submitRecommendationFeedback")
      .mockResolvedValue(undefined);

    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });

    render(
      <QueryClientProvider client={queryClient}>
        <PersonalizedDiscoverySections
          onPlayTrack={onPlayTrack}
          onOpenAlbum={onOpenAlbum}
          onOpenArtist={onOpenArtist}
        />
      </QueryClientProvider>
    );

    await waitFor(() => {
      expect(screen.getByText("Made For You")).toBeInTheDocument();
    });

    expect(screen.getByText("Albums For You")).toBeInTheDocument();
    expect(screen.getByText("Artists For You")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Play Starlight" }));
    expect(onPlayTrack).toHaveBeenCalledTimes(1);

    fireEvent.click(screen.getByText("Absolution"));
    expect(onOpenAlbum).toHaveBeenCalledWith("alb-1");

    fireEvent.click(screen.getByRole("button", { name: /Muse\s+Artist/i }));
    expect(onOpenArtist).toHaveBeenCalledWith("art-1");

    fireEvent.click(screen.getByRole("button", { name: "More like Starlight" }));
    expect(fbSpy).toHaveBeenCalledWith(
      expect.objectContaining({
        entityId: "trk-1",
        feedbackType: FeedbackType.FeedbackMoreLikeThis,
      })
    );

    fireEvent.click(screen.getByRole("button", { name: "Not interested in Starlight" }));
    expect(fbSpy).toHaveBeenCalledWith(
      expect.objectContaining({
        entityId: "trk-1",
        feedbackType: FeedbackType.FeedbackNotInterested,
      })
    );
    expect(screen.queryByRole("button", { name: "Play Starlight" })).not.toBeInTheDocument();
  });
});
