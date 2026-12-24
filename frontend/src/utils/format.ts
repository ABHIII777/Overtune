export function formatDuration(ms?: number | null): string {
  if (ms == null || !Number.isFinite(ms) || ms < 0) {
    return "00:00";
  }
  const totalSeconds = Math.floor(ms / 1000);
  const hours = Math.floor(totalSeconds / 3600);
  const minutes = Math.floor((totalSeconds % 3600) / 60);
  const seconds = totalSeconds % 60;
  if (hours > 0) {
    return `${hours.toString().padStart(2, "0")}:${minutes
      .toString()
      .padStart(2, "0")}:${seconds.toString().padStart(2, "0")}`;
  }
  return `${minutes.toString().padStart(2, "0")}:${seconds
    .toString()
    .padStart(2, "0")}`;
}

export function formatTrackDuration(ms?: number | null): string {
  if (ms == null || !Number.isFinite(ms) || ms <= 0) {
    return "—";
  }
  return formatDuration(ms);
}

export function highResArtwork(url?: string | null): string {
  if (!url) return "";
  const normalized = url.startsWith("//") ? `https:${url}` : url;
  if (
    normalized.includes("googleusercontent.com") ||
    normalized.includes("ggpht.com")
  ) {
    if (/=w\d+-h\d+[^/?&]*/.test(normalized)) {
      return normalized.replace(/=w\d+-h\d+[^/?&]*/, "=w1440-h1440-l90-rj");
    }
    if (/=s\d+[^/?&]*/.test(normalized)) {
      return normalized.replace(
        /=s\d+[^/?&]*/,
        "=s1440-c-k-c0x00ffffff-no-rj"
      );
    }
  }
  if (normalized.includes("i.ytimg.com/vi/")) {
    return normalized
      .replace("/default.jpg", "/hqdefault.jpg")
      .replace("/mqdefault.jpg", "/hqdefault.jpg");
  }
  return normalized;
}
