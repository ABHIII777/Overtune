import { TransitionMode } from "../../bindings/overtune/internal/playback/models";

/** Ordered list of playback transition modes cycled by UI controls. */
export const TRANSITION_ORDER: TransitionMode[] = [
  TransitionMode.TransitionFlow,
  TransitionMode.TransitionCrossfade,
  TransitionMode.TransitionGapless,
  TransitionMode.TransitionOff,
];

/** Human-readable labels for each transition mode. */
export const TRANSITION_LABELS: Record<string, string> = {
  flow: "Flow",
  crossfade: "Crossfade",
  gapless: "Gapless",
  off: "Off",
};

/** Returns the next transition mode in `TRANSITION_ORDER`. */
export function getNextTransitionMode(current: TransitionMode): TransitionMode {
  const idx = TRANSITION_ORDER.indexOf(current);
  return TRANSITION_ORDER[(idx + 1) % TRANSITION_ORDER.length];
}
