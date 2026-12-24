import { describe, expect, it } from "vitest";
import { formatDuration, formatTrackDuration } from "./format";

describe("duration formatting", () => {
  it("formats zero-padded MM:SS and HH:MM:SS durations", () => {
    expect(formatDuration(185000)).toBe("03:05");
    expect(formatDuration(222000)).toBe("03:42");
    expect(formatDuration(255000)).toBe("04:15");
    expect(formatDuration(3599000)).toBe("59:59");
    expect(formatDuration(3723000)).toBe("01:02:03");
    expect(formatDuration(0)).toBe("00:00");
  });

  it("returns placeholder instead of 00:00 for unknown or invalid track durations", () => {
    expect(formatTrackDuration(232000)).toBe("03:52");
    expect(formatTrackDuration(0)).toBe("—");
    expect(formatTrackDuration(null)).toBe("—");
    expect(formatTrackDuration(undefined)).toBe("—");
    expect(formatTrackDuration(-5000)).toBe("—");
    expect(formatTrackDuration(Number.NaN)).toBe("—");
  });
});
