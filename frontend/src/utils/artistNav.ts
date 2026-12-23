import { overtuneClient } from "../services/overtuneClient";
import { useUIStore } from "../stores/uiStore";

/**
 * Navigates to the dedicated Artist page.
 * If artistId is missing on a catalog item, resolves it via catalog search by artistName.
 */
export async function openArtistPage(
  artistId?: string | null,
  artistName?: string | null
): Promise<void> {
  const navigate = useUIStore.getState().navigate;
  const trimmedId = artistId?.trim();
  if (trimmedId) {
    navigate("artist", trimmedId);
    return;
  }

  const trimmedName = artistName?.trim();
  if (!trimmedName) return;

  try {
    const res = await overtuneClient.search(trimmedName);
    const artists = res.artists ?? [];
    const exact =
      artists.find(
        (a) => a.name.trim().toLowerCase() === trimmedName.toLowerCase()
      ) ?? artists[0];
    if (exact?.id) {
      navigate("artist", exact.id);
    }
  } catch {
    // Ignore lookup error if streaming catalog is offline
  }
}
