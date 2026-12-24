import { useEffect, useRef, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Disc3, Play, RefreshCw, Sparkles, ThumbsDown, ThumbsUp, UserRound } from "lucide-react";
import {
  overtuneClient,
  type FeedItem,
  type PersonalizedHomeFeed,
  type Track,
} from "../../services/overtuneClient";
import {
  FeedEntityType,
  FeedbackType,
} from "../../../bindings/overtune/internal/recommendations/models";
import { ArtistCredits } from "../ui/ArtistCredits";
import { formatTrackDuration, highResArtwork } from "../../utils/format";

interface PersonalizedDiscoverySectionsProps {
  currentTrackId?: string;
  onPlayTrack: (track: Track, list: Track[]) => void;
  onOpenAlbum: (albumId: string) => void;
  onOpenArtist: (artistId: string) => void;
}

const QUERY_KEY = ["catalog", "personalized-home"] as const;

export function PersonalizedDiscoverySections({
  currentTrackId,
  onPlayTrack,
  onOpenAlbum,
  onOpenArtist,
}: PersonalizedDiscoverySectionsProps) {
  const queryClient = useQueryClient();
  const [dismissedIds, setDismissedIds] = useState<Record<string, boolean>>({});
  const [likedHintIds, setLikedHintIds] = useState<Record<string, boolean>>({});
  const [refreshing, setRefreshing] = useState(false);
  const bgRefreshStartedRef = useRef(false);

  const { data: feed, isLoading, isError } = useQuery<PersonalizedHomeFeed>({
    queryKey: QUERY_KEY,
    queryFn: () => overtuneClient.getHomeFeed(),
    staleTime: 60_000,
  });

  // Stale-while-revalidate: if cached feed is stale, refresh silently in background
  // without flashing or resetting scroll position.
  useEffect(() => {
    if (!feed?.stale || bgRefreshStartedRef.current) return;
    bgRefreshStartedRef.current = true;
    let active = true;
    void overtuneClient
      .refreshHomeFeed()
      .then((fresh) => {
        if (active && fresh?.sections?.length) {
          queryClient.setQueryData(QUERY_KEY, fresh);
        }
      })
      .catch(() => {})
      .finally(() => {
        bgRefreshStartedRef.current = false;
      });
    return () => {
      active = false;
    };
  }, [feed?.stale, feed?.profileVersion, queryClient]);

  const handleManualRefresh = async () => {
    if (refreshing) return;
    setRefreshing(true);
    try {
      const fresh = await overtuneClient.refreshHomeFeed();
      queryClient.setQueryData(QUERY_KEY, fresh);
      setDismissedIds({});
    } finally {
      setRefreshing(false);
    }
  };

  const handleFeedback = async (
    item: FeedItem,
    sectionId: string,
    feedbackType: FeedbackType
  ) => {
    if (feedbackType === FeedbackType.FeedbackNotInterested) {
      setDismissedIds((prev) => ({ ...prev, [item.stableId]: true }));
    } else if (feedbackType === FeedbackType.FeedbackMoreLikeThis) {
      setLikedHintIds((prev) => ({ ...prev, [item.stableId]: true }));
    }
    try {
      await overtuneClient.submitRecommendationFeedback({
        entityId: item.stableId,
        entityType: item.entityType,
        feedbackType,
        sectionId,
        track: item.track ?? null,
      });
      await queryClient.invalidateQueries({ queryKey: ["recommendations", "taste-profile"] });
    } catch {
      // Keep UI resilient even if persistence fails.
    }
  };

  if (isLoading) {
    return (
      <section aria-label="Personalized discovery loading" className="mt-8 space-y-5">
        <div className="h-5 w-48 animate-pulse rounded bg-[var(--surface-card)]" />
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5">
          {Array.from({ length: 5 }).map((_, i) => (
            <div
              key={i}
              className="aspect-square animate-pulse rounded-[12px] bg-[var(--surface-card)]"
            />
          ))}
        </div>
      </section>
    );
  }

  if (isError || !feed || !feed.sections || feed.sections.length === 0) {
    return null;
  }

  const visibleSections = feed.sections
    .map((sec) => ({
      ...sec,
      items: (sec.items ?? []).filter((it) => !dismissedIds[it.stableId]),
    }))
    .filter((sec) => sec.items.length > 0);

  if (visibleSections.length === 0) {
    return null;
  }

  return (
    <div className="mt-9 space-y-9" aria-label="Personalized recommendations">
      <div className="flex items-center justify-between border-b border-white/[0.06] pb-3">
        <div className="flex items-center gap-2">
          <Sparkles className="h-4 w-4 text-[var(--accent-primary)]" />
          <span className="text-[11px] font-semibold uppercase tracking-[0.14em] text-[#A39891]">
            {feed.isColdStart ? "Discovery Mix" : "Local-First Personalization"}
          </span>
        </div>
        <button
          type="button"
          onClick={() => void handleManualRefresh()}
          disabled={refreshing}
          className="inline-flex items-center gap-1.5 rounded-full border border-white/[0.08] bg-white/[0.03] px-3 py-1 text-[11px] font-medium text-[#D8D0CA] transition hover:border-[var(--accent-primary)]/40 hover:text-[var(--accent-primary)] disabled:opacity-50"
        >
          <RefreshCw className={`h-3 w-3 ${refreshing ? "animate-spin" : ""}`} />
          <span>{refreshing ? "Refreshing" : "Refresh"}</span>
        </button>
      </div>

      {visibleSections.map((section) => {
        if (section.type === FeedEntityType.FeedEntityAlbum) {
          return (
            <section key={section.id} aria-label={section.title} className="min-w-0">
              <div className="flex items-baseline justify-between gap-3">
                <div>
                  <h2 className="m-section-title">{section.title}</h2>
                  {section.subtitle && (
                    <p className="mt-0.5 text-[12px] text-[#7B7470]">{section.subtitle}</p>
                  )}
                </div>
              </div>
              <div className="mt-4 grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
                {section.items.map((item) => {
                  const album = item.album;
                  if (!album) return null;
                  const art = highResArtwork(album.artworkUrl);
                  return (
                    <button
                      key={item.stableId}
                      type="button"
                      onClick={() => onOpenAlbum(album.id)}
                      className="group min-w-0 text-left"
                    >
                      <div className="relative aspect-square w-full overflow-hidden rounded-[12px] bg-black ring-1 ring-white/[0.06]">
                        {art ? (
                          <img
                            src={art}
                            alt={album.title}
                            className="h-full w-full object-contain transition-transform duration-500 group-hover:scale-[1.03]"
                          />
                        ) : (
                          <span className="flex h-full w-full items-center justify-center text-[#7B7470]">
                            <Disc3 className="h-7 w-7" />
                          </span>
                        )}
                      </div>
                      <p className="mt-2 truncate text-[13px] font-semibold text-[#EAE0D7] transition group-hover:text-[var(--accent-primary)]">
                        {album.title}
                      </p>
                      <p className="mt-0.5 truncate text-[12px] text-[#827A75]">
                        {album.artistName || "Album"}
                      </p>
                    </button>
                  );
                })}
              </div>
            </section>
          );
        }

        if (section.type === FeedEntityType.FeedEntityArtist) {
          return (
            <section key={section.id} aria-label={section.title} className="min-w-0">
              <div>
                <h2 className="m-section-title">{section.title}</h2>
                {section.subtitle && (
                  <p className="mt-0.5 text-[12px] text-[#7B7470]">{section.subtitle}</p>
                )}
              </div>
              <div className="mt-4 grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">
                {section.items.map((item) => {
                  const artist = item.artist;
                  if (!artist) return null;
                  const art = highResArtwork(artist.imageUrl);
                  return (
                    <button
                      key={item.stableId}
                      type="button"
                      onClick={() => onOpenArtist(artist.id)}
                      className="group flex flex-col items-center rounded-xl border border-white/[0.05] bg-white/[0.02] p-3 text-center transition hover:border-[var(--accent-primary)]/30 hover:bg-white/[0.04]"
                    >
                      <div className="relative h-20 w-20 overflow-hidden rounded-full bg-black ring-1 ring-white/[0.08]">
                        {art ? (
                          <img
                            src={art}
                            alt={artist.name}
                            className="h-full w-full object-cover transition-transform duration-500 group-hover:scale-105"
                          />
                        ) : (
                          <span className="flex h-full w-full items-center justify-center text-[#7B7470]">
                            <UserRound className="h-7 w-7" />
                          </span>
                        )}
                      </div>
                      <p className="mt-2.5 w-full truncate text-[13px] font-semibold text-[#EAE0D7] group-hover:text-[var(--accent-primary)]">
                        {artist.name}
                      </p>
                      <p className="mt-0.5 truncate text-[11px] text-[#7B7470]">Artist</p>
                    </button>
                  );
                })}
              </div>
            </section>
          );
        }

        // Track sections: compact editorial track rows with feedback controls.
        const sectionTracks = section.items
          .map((it) => it.track)
          .filter((t): t is Track => Boolean(t));

        return (
          <section key={section.id} aria-label={section.title} className="min-w-0">
            <div>
              <h2 className="m-section-title">{section.title}</h2>
              {section.subtitle && (
                <p className="mt-0.5 text-[12px] text-[#7B7470]">{section.subtitle}</p>
              )}
            </div>
            <div className="mt-3 grid grid-cols-1 gap-1.5 md:grid-cols-2 md:gap-x-6">
              {section.items.map((item) => {
                const track = item.track;
                if (!track) return null;
                const art = highResArtwork(track.artworkUrl);
                const isCurrent = currentTrackId === track.id;
                const boosted = Boolean(likedHintIds[item.stableId]);

                return (
                  <div
                    key={item.stableId}
                    className="group flex h-[54px] items-center gap-3 rounded-[10px] px-2 transition hover:bg-white/[0.04]"
                  >
                    <button
                      type="button"
                      aria-label={`Play ${track.title}`}
                      onClick={() => onPlayTrack(track, sectionTracks)}
                      className="relative h-10 w-10 shrink-0 overflow-hidden rounded-[7px] bg-black ring-1 ring-white/[0.06]"
                    >
                      {art ? (
                        <img
                          src={art}
                          alt={track.albumTitle || track.title}
                          className="h-full w-full object-contain"
                        />
                      ) : (
                        <span className="flex h-full w-full items-center justify-center text-[#7B7470]">
                          <Disc3 className="h-4 w-4" />
                        </span>
                      )}
                      <span
                        aria-hidden="true"
                        className="absolute inset-0 flex items-center justify-center bg-black/45 opacity-0 transition group-hover:opacity-100"
                      >
                        <Play className="ml-[1px] h-3.5 w-3.5 fill-[#F5EDE7] text-[#F5EDE7]" />
                      </span>
                    </button>

                    <div className="min-w-0 flex-1">
                      <button
                        type="button"
                        onClick={() => onPlayTrack(track, sectionTracks)}
                        className={`block w-full truncate text-left text-[13px] font-semibold transition hover:text-[var(--accent-primary)] ${
                          isCurrent ? "text-[var(--accent-primary)]" : "text-[#EAE0D7]"
                        }`}
                      >
                        {track.title}
                      </button>
                      <div className="mt-0.5 flex items-center gap-1.5 truncate text-[11.5px] text-[#827A75]">
                        <ArtistCredits
                          artists={track.artists}
                          fallbackName={track.artistName}
                          fallbackId={track.artistId}
                        />
                        {item.reason && (
                          <span className="hidden truncate text-[#635D59] sm:inline">
                            · {item.reason}
                          </span>
                        )}
                      </div>
                    </div>

                    <div className="flex items-center gap-1 opacity-0 transition group-hover:opacity-100 focus-within:opacity-100">
                      <button
                        type="button"
                        title="More like this"
                        aria-label={`More like ${track.title}`}
                        onClick={() =>
                          void handleFeedback(item, section.id, FeedbackType.FeedbackMoreLikeThis)
                        }
                        className={`flex h-7 w-7 items-center justify-center rounded-full transition ${
                          boosted
                            ? "text-[var(--accent-primary)]"
                            : "text-[#7B7470] hover:bg-white/[0.06] hover:text-[var(--accent-primary)]"
                        }`}
                      >
                        <ThumbsUp className="h-3.5 w-3.5" />
                      </button>
                      <button
                        type="button"
                        title="Not interested"
                        aria-label={`Not interested in ${track.title}`}
                        onClick={() =>
                          void handleFeedback(item, section.id, FeedbackType.FeedbackNotInterested)
                        }
                        className="flex h-7 w-7 items-center justify-center rounded-full text-[#7B7470] transition hover:bg-white/[0.06] hover:text-[#EAE0D7]"
                      >
                        <ThumbsDown className="h-3.5 w-3.5" />
                      </button>
                    </div>

                    <span className="font-mono-tech w-9 shrink-0 text-right text-[11px] text-[#7B7470]">
                      {formatTrackDuration(track.durationMs)}
                    </span>
                  </div>
                );
              })}
            </div>
          </section>
        );
      })}
    </div>
  );
}
