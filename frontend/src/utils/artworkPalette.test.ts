import { describe, expect, it } from "vitest";
import { extractArtworkPalette } from "./artworkPalette";

describe("extractArtworkPalette", () => {
  it("falls back to a valid track accent color when artwork URL is missing", async () => {
    const palette = await extractArtworkPalette("", "#38bdf8");
    expect(palette.primary).toBe("rgba(56, 189, 248, 0.28)");
    expect(palette.glow).toBe("rgba(56, 189, 248, 0.2)");
  });

  it("falls back to Overtune warm default palette when both URL and accent are absent", async () => {
    const palette = await extractArtworkPalette(null, "");
    expect(palette.primary).toContain("rgba(240, 185, 148");
    expect(palette.secondary).toContain("rgba(92, 54, 38");
  });
});
