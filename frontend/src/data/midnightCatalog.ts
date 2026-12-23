import type {
  Album,
  Artist,
  Playlist,
  Track,
} from "../services/overtuneClient";

/**
 * Curated editorial content for the Overtune home experience.
 *
 * These records act as (a) warm sunset placeholders for the editorial blocks
 * on the home dashboard when the connected catalog has no data for them and
 * (b) the in-browser preview catalog used when the app is opened outside the
 * Wails runtime. All artwork points at `/images/*` placeholders that can be
 * swapped for final assets without touching the layout.
 */

export const IMAGES = {
  heroPerfect: "/images/hero-perfect.jpg",
  avatar: "/images/avatar.jpg",
  vinylArc: "/images/vinyl-arc.jpg",
  cardLateNightDrive: "/images/card-late-night-drive.jpg",
  cardFallingInLove: "/images/card-falling-in-love.jpg",
  cardAcousticMornings: "/images/card-acoustic-mornings.jpg",
  cardMidnightMemories: "/images/card-midnight-memories.jpg",
  cardGoodVibes: "/images/card-good-vibes.jpg",
  tileDuskTillDawn: "/images/tile-dusk-till-dawn.jpg",
  tileGoldenHour: "/images/tile-golden-hour.jpg",
  tileSomeoneLikeYou: "/images/tile-someone-like-you.jpg",
  tileItWillBeOkay: "/images/tile-it-will-be-okay.jpg",
  tileEverythingIWanted: "/images/tile-everything-i-wanted.jpg",
  tileBetterWithYou: "/images/tile-better-with-you.jpg",
  sidebarLateNightDrive: "/images/thumb-card-late-night-drive.jpg",
  sidebarAcousticMornings: "/images/thumb-tile-golden-hour.jpg",
  sidebarHeartbreakDiaries: "/images/playlist-heartbreak-diaries.jpg",
  sidebarGoodVibes: "/images/thumb-card-good-vibes.jpg",
} as const;

export interface HeroEditorialMeta {
  likes?: string;
  genre?: string;
  tagline?: string;
}

/** Editorial copy rendered beside the hero title/artist. */
export const HERO_COPY: Record<string, HeroEditorialMeta> = {
  "trk-perfect": {
    likes: "4.8M",
    genre: "Indie Pop",
    tagline: "Every moment with you feels like the perfect song.",
  },
  "trk-dusk-till-dawn": {
    likes: "2.1M",
    genre: "Indie Folk",
    tagline: "Chasing the last light until the city wakes up.",
  },
  "trk-golden-hour": {
    likes: "1.4M",
    genre: "Indie Folk",
    tagline: "Slow Sundays and golden light.",
  },
  "trk-better-with-you": {
    likes: "3.2M",
    genre: "Indie Pop",
    tagline: "Every road feels shorter when I'm walking it with you.",
  },
};

export const CURATED_TRACKS = {
  perfect: {
    id: "trk-perfect",
    title: "Perfect",
    artistId: "art-aiden-vale",
    artistName: "Aiden Vale",
    albumId: "alb-perfect",
    albumTitle: "Perfect",
    durationMs: 252000,
    artworkUrl: IMAGES.heroPerfect,
    sourceType: "curated",
    isLiked: false,
    accentColor: "#F0B994",
    bpm: 96,
    musicalKey: "8A",
  },
  duskTillDawn: {
    id: "trk-dusk-till-dawn",
    title: "Dusk Till Dawn",
    artistId: "art-aiden-vale",
    artistName: "Aiden Vale",
    albumId: "alb-perfect",
    albumTitle: "Perfect",
    durationMs: 225000,
    artworkUrl: IMAGES.tileDuskTillDawn,
    sourceType: "curated",
    isLiked: false,
    accentColor: "#E59F7C",
    bpm: 92,
    musicalKey: "9B",
  },
  betterWithYou: {
    id: "trk-better-with-you",
    title: "Better With You",
    artistId: "art-aiden-vale",
    artistName: "Aiden Vale",
    albumId: "alb-perfect",
    albumTitle: "Perfect",
    durationMs: 208000,
    artworkUrl: IMAGES.tileBetterWithYou,
    sourceType: "curated",
    isLiked: false,
    accentColor: "#C98B8A",
    bpm: 104,
    musicalKey: "7A",
  },
  goldenHour: {
    id: "trk-golden-hour",
    title: "Golden Hour",
    artistId: "art-hollow-coves",
    artistName: "Hollow Coves",
    albumId: "alb-golden-hour",
    albumTitle: "Golden Hour",
    durationMs: 216000,
    artworkUrl: IMAGES.tileGoldenHour,
    sourceType: "curated",
    isLiked: false,
    accentColor: "#E8A36E",
    bpm: 88,
    musicalKey: "10B",
  },
  someoneLikeYou: {
    id: "trk-someone-like-you",
    title: "Someone Like You",
    artistId: "art-adele",
    artistName: "Adele",
    albumId: "alb-someone-like-you",
    albumTitle: "Someone Like You",
    durationMs: 285000,
    artworkUrl: IMAGES.tileSomeoneLikeYou,
    sourceType: "curated",
    isLiked: false,
    accentColor: "#8E8A88",
    bpm: 68,
    musicalKey: "3B",
  },
  itWillBeOkay: {
    id: "trk-it-will-be-okay",
    title: "It Will Be Okay",
    artistId: "art-tom-odell",
    artistName: "Tom Odell",
    albumId: "alb-it-will-be-okay",
    albumTitle: "It Will Be Okay",
    durationMs: 198000,
    artworkUrl: IMAGES.tileItWillBeOkay,
    sourceType: "curated",
    isLiked: false,
    accentColor: "#B7A99A",
    bpm: 74,
    musicalKey: "2B",
  },
  everythingIWanted: {
    id: "trk-everything-i-wanted",
    title: "Everything I Wanted",
    artistId: "art-billie-eilish",
    artistName: "Billie Eilish",
    albumId: "alb-everything-i-wanted",
    albumTitle: "Everything I Wanted",
    durationMs: 246000,
    artworkUrl: IMAGES.tileEverythingIWanted,
    sourceType: "curated",
    isLiked: false,
    accentColor: "#D89A86",
    bpm: 120,
    musicalKey: "4A",
  },
} satisfies Record<string, Track>;

const T = CURATED_TRACKS;

/** Default hero track used when nothing is playing / queued yet. */
export const CURATED_HERO_TRACK: Track = T.perfect;

/** "Popular tracks" list (also the most-played fallback). */
export const CURATED_POPULAR_TRACKS: Track[] = [
  T.duskTillDawn,
  T.perfect,
  T.betterWithYou,
  T.goldenHour,
  T.everythingIWanted,
  T.itWillBeOkay,
];

/** "Recently played" tiles. */
export const CURATED_RECENT_TRACKS: Track[] = [
  T.duskTillDawn,
  T.goldenHour,
  T.someoneLikeYou,
  T.itWillBeOkay,
  T.everythingIWanted,
];

/** "Made for you" editorial playlist cards. */
export const CURATED_PLAYLISTS: Playlist[] = [
  {
    id: "pls-late-night-drive",
    title: "Late Night Drive",
    description: "Chill songs for city nights",
    artworkUrl: IMAGES.cardLateNightDrive,
    trackCount: 4,
    accentColor: "#E7A06E",
    tracks: [T.duskTillDawn, T.betterWithYou, T.everythingIWanted, T.itWillBeOkay],
  },
  {
    id: "pls-falling-in-love",
    title: "Falling in Love",
    description: "Songs that hit different",
    artworkUrl: IMAGES.cardFallingInLove,
    trackCount: 4,
    accentColor: "#E8A0A6",
    tracks: [T.perfect, T.betterWithYou, T.goldenHour, T.everythingIWanted],
  },
  {
    id: "pls-acoustic-mornings",
    title: "Acoustic Mornings",
    description: "Soft, calm & beautiful",
    artworkUrl: IMAGES.cardAcousticMornings,
    trackCount: 4,
    accentColor: "#E3B58F",
    tracks: [T.goldenHour, T.itWillBeOkay, T.someoneLikeYou, T.duskTillDawn],
  },
  {
    id: "pls-midnight-memories",
    title: "Midnight Memories",
    description: "Nostalgic tunes for the soul",
    artworkUrl: IMAGES.cardMidnightMemories,
    trackCount: 4,
    accentColor: "#B79CA8",
    tracks: [T.everythingIWanted, T.someoneLikeYou, T.itWillBeOkay, T.perfect],
  },
  {
    id: "pls-good-vibes",
    title: "Good Vibes",
    description: "Feel good playlist",
    artworkUrl: IMAGES.cardGoodVibes,
    trackCount: 4,
    accentColor: "#E79B71",
    tracks: [T.goldenHour, T.betterWithYou, T.duskTillDawn, T.perfect],
  },
];

/** Sidebar playlist shortcuts (4 thumbnails). */
export const CURATED_SIDEBAR_PLAYLISTS: Array<{
  id: string;
  title: string;
  artworkUrl: string;
}> = [
  {
    id: "pls-late-night-drive",
    title: "Late Night Drive",
    artworkUrl: IMAGES.sidebarLateNightDrive,
  },
  {
    id: "pls-acoustic-mornings",
    title: "Acoustic Mornings",
    artworkUrl: IMAGES.sidebarAcousticMornings,
  },
  {
    id: "pls-heartbreak-diaries",
    title: "Heartbreak Diaries",
    artworkUrl: IMAGES.sidebarHeartbreakDiaries,
  },
  {
    id: "pls-good-vibes",
    title: "Good Vibes",
    artworkUrl: IMAGES.sidebarGoodVibes,
  },
];

const HEARTBREAK_DIARIES: Playlist = {
  id: "pls-heartbreak-diaries",
  title: "Heartbreak Diaries",
  description: "For the ones you still think about",
  artworkUrl: IMAGES.sidebarHeartbreakDiaries,
  trackCount: 4,
  accentColor: "#9B7E86",
  tracks: [T.someoneLikeYou, T.itWillBeOkay, T.everythingIWanted, T.perfect],
};

export const CURATED_ALBUMS: Album[] = [
  {
    id: "alb-perfect",
    title: "Perfect",
    artistId: "art-aiden-vale",
    artistName: "Aiden Vale",
    releaseYear: 2025,
    artworkUrl: IMAGES.heroPerfect,
    trackCount: 3,
    accentColor: "#F0B994",
    tracks: [T.perfect, T.duskTillDawn, T.betterWithYou],
  },
  {
    id: "alb-golden-hour",
    title: "Golden Hour",
    artistId: "art-hollow-coves",
    artistName: "Hollow Coves",
    releaseYear: 2024,
    artworkUrl: IMAGES.tileGoldenHour,
    trackCount: 1,
    accentColor: "#E8A36E",
    tracks: [T.goldenHour],
  },
  {
    id: "alb-someone-like-you",
    title: "Someone Like You",
    artistId: "art-adele",
    artistName: "Adele",
    releaseYear: 2011,
    artworkUrl: IMAGES.tileSomeoneLikeYou,
    trackCount: 1,
    accentColor: "#8E8A88",
    tracks: [T.someoneLikeYou],
  },
  {
    id: "alb-it-will-be-okay",
    title: "It Will Be Okay",
    artistId: "art-tom-odell",
    artistName: "Tom Odell",
    releaseYear: 2024,
    artworkUrl: IMAGES.tileItWillBeOkay,
    trackCount: 1,
    accentColor: "#B7A99A",
    tracks: [T.itWillBeOkay],
  },
  {
    id: "alb-everything-i-wanted",
    title: "Everything I Wanted",
    artistId: "art-billie-eilish",
    artistName: "Billie Eilish",
    releaseYear: 2019,
    artworkUrl: IMAGES.tileEverythingIWanted,
    trackCount: 1,
    accentColor: "#D89A86",
    tracks: [T.everythingIWanted],
  },
];

export const CURATED_ARTISTS: Artist[] = [
  {
    id: "art-aiden-vale",
    name: "Aiden Vale",
    imageUrl: IMAGES.heroPerfect,
    subscribers: "4.2M monthly listeners",
    description:
      "Warm, widescreen indie pop written for long drives and slow sunsets.",
    topTracks: [T.perfect, T.duskTillDawn, T.betterWithYou],
    albums: CURATED_ALBUMS.filter((a) => a.artistId === "art-aiden-vale"),
  },
  {
    id: "art-hollow-coves",
    name: "Hollow Coves",
    imageUrl: IMAGES.tileGoldenHour,
    subscribers: "3.1M monthly listeners",
    description: "Sun-bleached folk for golden afternoons.",
    topTracks: [T.goldenHour],
    albums: CURATED_ALBUMS.filter((a) => a.artistId === "art-hollow-coves"),
  },
  {
    id: "art-adele",
    name: "Adele",
    imageUrl: IMAGES.tileSomeoneLikeYou,
    subscribers: "58M monthly listeners",
    description: "Timeless piano ballads and that unmistakable voice.",
    topTracks: [T.someoneLikeYou],
    albums: CURATED_ALBUMS.filter((a) => a.artistId === "art-adele"),
  },
  {
    id: "art-tom-odell",
    name: "Tom Odell",
    imageUrl: IMAGES.tileItWillBeOkay,
    subscribers: "9.4M monthly listeners",
    description: "Quiet, hopeful songs for heavy days.",
    topTracks: [T.itWillBeOkay],
    albums: CURATED_ALBUMS.filter((a) => a.artistId === "art-tom-odell"),
  },
  {
    id: "art-billie-eilish",
    name: "Billie Eilish",
    imageUrl: IMAGES.tileEverythingIWanted,
    subscribers: "82M monthly listeners",
    description: "Soft, hazy pop with a midnight pulse.",
    topTracks: [T.everythingIWanted],
    albums: CURATED_ALBUMS.filter((a) => a.artistId === "art-billie-eilish"),
  },
];

export const CURATED_ALL_TRACKS: Track[] = [
  T.perfect,
  T.duskTillDawn,
  T.betterWithYou,
  T.goldenHour,
  T.someoneLikeYou,
  T.itWillBeOkay,
  T.everythingIWanted,
];

export function findCuratedPlaylist(id: string): Playlist | null {
  if (id === HEARTBREAK_DIARIES.id) return HEARTBREAK_DIARIES;
  return CURATED_PLAYLISTS.find((playlist) => playlist.id === id) ?? null;
}

export function findCuratedAlbum(id: string): Album | null {
  return CURATED_ALBUMS.find((album) => album.id === id) ?? null;
}

export function findCuratedArtist(id: string): Artist | null {
  return CURATED_ARTISTS.find((artist) => artist.id === id) ?? null;
}

export function findCuratedTrack(id: string): Track | null {
  return CURATED_ALL_TRACKS.find((track) => track.id === id) ?? null;
}

/**
 * Merge a live list with curated fallbacks (live entries first, de-duplicated,
 * padded with curated entries until `limit` items are present).
 */
export function withCuratedFallback<T extends { id: string }>(
  live: T[] | null | undefined,
  fallback: T[],
  limit: number,
): T[] {
  const seen = new Set<string>();
  const result: T[] = [];
  for (const item of [...(live ?? []), ...fallback]) {
    if (!item || seen.has(item.id)) continue;
    seen.add(item.id);
    result.push(item);
    if (result.length >= limit) break;
  }
  return result;
}
