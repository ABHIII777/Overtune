export interface ArtworkPalette {
  primary: string;
  secondary: string;
  glow: string;
}

const DEFAULT_PALETTE: ArtworkPalette = {
  primary: "rgba(240, 185, 148, 0.24)",
  secondary: "rgba(92, 54, 38, 0.28)",
  glow: "rgba(240, 185, 148, 0.18)",
};

const paletteCache = new Map<string, ArtworkPalette>();

function clampChannel(v: number): number {
  return Math.max(0, Math.min(255, Math.round(v)));
}

function rgbToRgba(r: number, g: number, b: number, alpha: number): string {
  return `rgba(${clampChannel(r)}, ${clampChannel(g)}, ${clampChannel(b)}, ${alpha})`;
}

/**
 * Extracts a restrained 2-tone ambient palette from an artwork URL and caches
 * it by URL so track transitions never re-decode already-sampled images.
 */
export function extractArtworkPalette(
  url?: string | null,
  fallbackAccent?: string
): Promise<ArtworkPalette> {
  const key = url?.trim();
  if (!key) {
    return Promise.resolve(paletteFromAccent(fallbackAccent));
  }
  const cached = paletteCache.get(key);
  if (cached) {
    return Promise.resolve(cached);
  }
  if (typeof window === "undefined" || typeof document === "undefined") {
    return Promise.resolve(paletteFromAccent(fallbackAccent));
  }

  return new Promise((resolve) => {
    const img = new Image();
    img.crossOrigin = "anonymous";
    let settled = false;

    const finish = (palette: ArtworkPalette) => {
      if (settled) return;
      settled = true;
      paletteCache.set(key, palette);
      resolve(palette);
    };

    const timer = window.setTimeout(() => {
      finish(paletteFromAccent(fallbackAccent));
    }, 1500);

    img.onload = () => {
      window.clearTimeout(timer);
      try {
        const size = 16;
        const canvas = document.createElement("canvas");
        canvas.width = size;
        canvas.height = size;
        const ctx = canvas.getContext("2d", { willReadFrequently: true });
        if (!ctx) {
          finish(paletteFromAccent(fallbackAccent));
          return;
        }
        ctx.drawImage(img, 0, 0, size, size);
        const { data } = ctx.getImageData(0, 0, size, size);
        const buckets: Array<{ r: number; g: number; b: number; weight: number }> = [];

        for (let i = 0; i < data.length; i += 4) {
          const a = data[i + 3];
          if (a < 128) continue;
          const r = data[i];
          const g = data[i + 1];
          const b = data[i + 2];
          const max = Math.max(r, g, b);
          const min = Math.min(r, g, b);
          const luma = 0.299 * r + 0.587 * g + 0.114 * b;
          // Skip near-black and blown-out white pixels so atmosphere stays rich.
          if (luma < 24 || luma > 235) continue;
          const sat = max === 0 ? 0 : (max - min) / max;
          const weight = 0.35 + sat * 1.65;
          buckets.push({ r, g, b, weight });
        }

        if (buckets.length === 0) {
          finish(paletteFromAccent(fallbackAccent));
          return;
        }

        buckets.sort((a, b) => b.weight - a.weight);
        const topSlice = buckets.slice(0, Math.max(1, Math.floor(buckets.length * 0.35)));
        const midSlice = buckets.slice(
          Math.floor(buckets.length * 0.35),
          Math.max(2, Math.floor(buckets.length * 0.75))
        );

        const avg = (list: typeof buckets) => {
          let sr = 0;
          let sg = 0;
          let sb = 0;
          let sw = 0;
          for (const c of list) {
            sr += c.r * c.weight;
            sg += c.g * c.weight;
            sb += c.b * c.weight;
            sw += c.weight;
          }
          if (sw === 0) return { r: 240, g: 185, b: 148 };
          return { r: sr / sw, g: sg / sw, b: sb / sw };
        };

        const p = avg(topSlice);
        const s = midSlice.length > 0 ? avg(midSlice) : { r: p.r * 0.6, g: p.g * 0.6, b: p.b * 0.6 };

        finish({
          primary: rgbToRgba(p.r, p.g, p.b, 0.32),
          secondary: rgbToRgba(s.r, s.g, s.b, 0.28),
          glow: rgbToRgba(p.r, p.g, p.b, 0.22),
        });
      } catch {
        finish(paletteFromAccent(fallbackAccent));
      }
    };

    img.onerror = () => {
      window.clearTimeout(timer);
      finish(paletteFromAccent(fallbackAccent));
    };

    img.src = key;
  });
}

function paletteFromAccent(accent?: string): ArtworkPalette {
  const hex = accent?.trim();
  if (!hex || !/^#[0-9a-fA-F]{6}$/.test(hex)) {
    return DEFAULT_PALETTE;
  }
  const r = parseInt(hex.slice(1, 3), 16);
  const g = parseInt(hex.slice(3, 5), 16);
  const b = parseInt(hex.slice(5, 7), 16);
  return {
    primary: rgbToRgba(r, g, b, 0.28),
    secondary: rgbToRgba(r * 0.45, g * 0.45, b * 0.45, 0.26),
    glow: rgbToRgba(r, g, b, 0.2),
  };
}
