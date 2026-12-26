import { useCallback, useEffect, useRef, useState } from "react";
import { SparkleIcon } from "../ui/SparkleIcon";
import { useUIStore, type ThemeMode } from "../../stores/uiStore";

interface CinematicLaunchProps {
  /** Whether the underlying application shell and initial data are ready. */
  isAppReady: boolean;
  /** Optional explicit theme override (defaults to persisted launch theme). */
  theme?: ThemeMode;
  /** Called once the exit transition has finished and the overlay can unmount. */
  onComplete: () => void;
}

interface Particle {
  angle: number;
  radius: number;
  speed: number;
  size: number;
  alpha: number;
  drift: number;
  phase: number;
}

type LaunchPhase =
  | "awakening"
  | "identity"
  | "immersion"
  | "holding"
  | "exiting";

const AWAKENING_MS = 800;
const IDENTITY_MS = 1800;
const IMMERSION_MS = 2850;
const EXIT_DURATION_MS = 650;
const REDUCED_HOLD_MS = 1350;

function createParticles(count: number): Particle[] {
  const out: Particle[] = [];
  for (let i = 0; i < count; i++) {
    out.push({
      angle: (i / count) * Math.PI * 2 + (i % 5) * 0.21,
      radius: 0.08 + ((i * 37) % 100) / 145,
      speed: 0.08 + ((i * 19) % 10) * 0.015,
      size: 0.8 + ((i * 13) % 7) * 0.24,
      alpha: 0.18 + ((i * 29) % 10) * 0.05,
      drift: ((i % 2 === 0 ? 1 : -1) * (0.04 + (i % 7) * 0.012)),
      phase: i * 0.73,
    });
  }
  return out;
}

function easeOutCubic(t: number): number {
  const c = Math.max(0, Math.min(1, t));
  return 1 - Math.pow(1 - c, 3);
}

function easeInOutSine(t: number): number {
  const c = Math.max(0, Math.min(1, t));
  return -(Math.cos(Math.PI * c) - 1) / 2;
}

/**
 * Full-screen cinematic launch sequence for Overtune.
 *
 * Choreography (normal motion):
 * - Phase 1 (0.0s - 0.8s): Awakening — darkness, warm radial bloom, drifting particles.
 * - Phase 2 (0.8s - 1.8s): Identity Reveal — SparkleIcon + OVERTUNE wordmark emerge with sheen.
 * - Phase 3 (1.8s - 2.85s): Musical Immersion — flowing harmonic acoustic waves & resonance rings.
 * - Phase 4 (2.85s - 3.50s): Seamless dissolve into the already-initialized application.
 */
export function CinematicLaunch({
  isAppReady,
  theme: themeProp,
  onComplete,
}: CinematicLaunchProps) {
  const storeTheme = useUIStore((s) => s.theme);
  // Capture launch theme at mount so live theme changes never swap an active intro.
  const [launchTheme] = useState<ThemeMode>(themeProp ?? storeTheme);
  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  const readyRef = useRef(isAppReady);
  readyRef.current = isAppReady;

  const [prefersReducedMotion, setPrefersReducedMotion] = useState(() => {
    if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
      return false;
    }
    return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  });

  const [phase, setPhase] = useState<LaunchPhase>("awakening");
  const [skipVisible, setSkipVisible] = useState(false);
  const exitedRef = useRef(false);
  const exitTimerRef = useRef<number | null>(null);

  const triggerExit = useCallback(() => {
    if (exitedRef.current) return;
    exitedRef.current = true;
    setPhase("exiting");
    exitTimerRef.current = window.setTimeout(() => {
      onComplete();
    }, prefersReducedMotion ? 320 : EXIT_DURATION_MS);
  }, [onComplete, prefersReducedMotion]);

  // Listen to macOS reduced-motion preference changes.
  useEffect(() => {
    if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
      return;
    }
    const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
    const update = () => setPrefersReducedMotion(mq.matches);
    mq.addEventListener?.("change", update);
    return () => mq.removeEventListener?.("change", update);
  }, []);

  // Show Skip control subtly after initial awakening and allow Escape to skip.
  useEffect(() => {
    const showTimer = window.setTimeout(() => setSkipVisible(true), 360);
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.preventDefault();
        triggerExit();
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.clearTimeout(showTimer);
      window.removeEventListener("keydown", onKeyDown);
    };
  }, [triggerExit]);

  // Clean up exit timer on unmount.
  useEffect(() => {
    return () => {
      if (exitTimerRef.current !== null) {
        window.clearTimeout(exitTimerRef.current);
      }
    };
  }, []);

  // Reduced-motion timeline (calm opacity-only reveal without continuous canvas motion).
  useEffect(() => {
    if (!prefersReducedMotion) return;
    setPhase("identity");
    const t1 = window.setTimeout(() => {
      if (readyRef.current) {
        triggerExit();
      } else {
        setPhase("holding");
      }
    }, REDUCED_HOLD_MS);
    return () => window.clearTimeout(t1);
  }, [prefersReducedMotion, triggerExit]);

  // If we entered "holding" because initialization took longer than the sequence,
  // exit as soon as isAppReady flips true.
  useEffect(() => {
    if (phase === "holding" && isAppReady) {
      triggerExit();
    }
  }, [phase, isAppReady, triggerExit]);

  // Shared 3500ms phase progression across all three theme-specific intros.
  useEffect(() => {
    if (prefersReducedMotion) return;
    const tIdentity = window.setTimeout(() => setPhase("identity"), AWAKENING_MS);
    const tImmersion = window.setTimeout(() => setPhase("immersion"), IDENTITY_MS);
    const tExit = window.setTimeout(() => {
      if (readyRef.current) {
        triggerExit();
      } else {
        setPhase("holding");
      }
    }, IMMERSION_MS);
    return () => {
      window.clearTimeout(tIdentity);
      window.clearTimeout(tImmersion);
      window.clearTimeout(tExit);
    };
  }, [prefersReducedMotion, triggerExit]);

  // 60fps Canvas choreography (used by Glassmorphism and Cinematic atmospheric intros).
  useEffect(() => {
    if (
      prefersReducedMotion ||
      (launchTheme !== "glassmorphism" && launchTheme !== "cinematic")
    )
      return;
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    const particles = createParticles(42);
    let width = window.innerWidth;
    let height = window.innerHeight;
    let rafId = 0;
    const startTime = performance.now();
    let currentPhase: LaunchPhase = "awakening";

    const resize = () => {
      const dpr = Math.min(window.devicePixelRatio || 1, 2);
      width = window.innerWidth;
      height = window.innerHeight;
      canvas.width = Math.max(1, Math.floor(width * dpr));
      canvas.height = Math.max(1, Math.floor(height * dpr));
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    };

    resize();
    window.addEventListener("resize", resize);

    const drawFrame = (now: number) => {
      const elapsed = now - startTime;
      const cx = width * 0.5;
      const cy = height * 0.5;
      const minDim = Math.min(width, height);

      // Update React phase state only at phase boundaries (avoids re-renders per frame).
      if (!exitedRef.current) {
        let nextPhase: LaunchPhase = currentPhase;
        if (elapsed < AWAKENING_MS) {
          nextPhase = "awakening";
        } else if (elapsed < IDENTITY_MS) {
          nextPhase = "identity";
        } else if (elapsed < IMMERSION_MS) {
          nextPhase = "immersion";
        } else if (readyRef.current) {
          triggerExit();
          nextPhase = "exiting";
        } else {
          nextPhase = "holding";
        }
        if (nextPhase !== currentPhase) {
          currentPhase = nextPhase;
          setPhase(nextPhase);
        }
      }

      ctx.clearRect(0, 0, width, height);

      // Phase 1+: Subtle warm atmospheric radial bloom.
      const bloomProgress = easeOutCubic(elapsed / 1400);
      const bloomRadius = minDim * (0.28 + 0.24 * bloomProgress);
      const bloomAlpha = 0.14 * bloomProgress;
      const radial = ctx.createRadialGradient(cx, cy, 0, cx, cy, bloomRadius);
      radial.addColorStop(0, `rgba(240, 185, 148, ${bloomAlpha})`);
      radial.addColorStop(0.45, `rgba(240, 185, 148, ${bloomAlpha * 0.35})`);
      radial.addColorStop(1, "rgba(11, 9, 8, 0)");
      ctx.fillStyle = radial;
      ctx.fillRect(0, 0, width, height);

      // Phase 1+: Softly illuminated ambient particles.
      const particleReveal = easeOutCubic(elapsed / 950);
      const immersionMix =
        elapsed > IDENTITY_MS
          ? easeInOutSine((elapsed - IDENTITY_MS) / 900)
          : 0;

      for (let i = 0; i < particles.length; i++) {
        const p = particles[i];
        const tSec = elapsed * 0.001;
        const theta = p.angle + tSec * p.drift * (1 + immersionMix * 0.85);
        const rNorm = p.radius + Math.sin(tSec * p.speed + p.phase) * 0.025;
        const px = cx + Math.cos(theta) * rNorm * minDim * 0.72;
        const py = cy + Math.sin(theta) * rNorm * minDim * 0.56;
        const alpha = p.alpha * particleReveal * (0.75 + 0.25 * Math.sin(tSec * 2 + p.phase));

        ctx.beginPath();
        ctx.arc(px, py, p.size, 0, Math.PI * 2);
        ctx.fillStyle = `rgba(247, 201, 166, ${alpha.toFixed(3)})`;
        ctx.fill();
      }

      // Phase 3: Musical Immersion — organic harmonic wave ribbons & resonance rings.
      if (elapsed > IDENTITY_MS - 250) {
        const waveAge = elapsed - (IDENTITY_MS - 250);
        const waveEnvelope = easeOutCubic(Math.min(1, waveAge / 650));
        const tSec = elapsed * 0.001;

        // Expanding subtle resonance rings around the brand center.
        for (let r = 0; r < 3; r++) {
          const ringCycle = ((waveAge * 0.00075 + r * 0.33) % 1);
          const ringRadius = minDim * (0.07 + ringCycle * 0.34);
          const ringAlpha = (1 - ringCycle) * 0.16 * waveEnvelope;
          ctx.beginPath();
          ctx.arc(cx, cy - 12, ringRadius, 0, Math.PI * 2);
          ctx.strokeStyle = `rgba(240, 185, 148, ${ringAlpha.toFixed(3)})`;
          ctx.lineWidth = 1;
          ctx.stroke();
        }

        // Three layered fluid acoustic wave-ribbons across the horizon.
        const layers = [
          { amp: 24, freq: 0.0075, speed: 2.3, color: "240, 185, 148", alpha: 0.36, width: 1.5 },
          { amp: 16, freq: 0.011, speed: -1.8, color: "247, 201, 166", alpha: 0.22, width: 1.1 },
          { amp: 10, freq: 0.015, speed: 3.1, color: "245, 237, 231", alpha: 0.14, width: 0.9 },
        ];

        const span = Math.min(width * 0.78, 860);
        const xStart = cx - span * 0.5;
        const baseY = cy + 88;

        for (let l = 0; l < layers.length; l++) {
          const layer = layers[l];
          ctx.beginPath();
          const steps = 84;
          for (let s = 0; s <= steps; s++) {
            const norm = s / steps;
            const x = xStart + norm * span;
            // Taper smoothly to zero at both ends like a plucked acoustic string.
            const windowFn = Math.sin(norm * Math.PI);
            const yOffset =
              Math.sin(x * layer.freq + tSec * layer.speed + l * 1.1) *
              Math.cos(norm * Math.PI * 2 - tSec * 1.2) *
              layer.amp *
              windowFn *
              waveEnvelope;
            const y = baseY + yOffset;
            if (s === 0) ctx.moveTo(x, y);
            else ctx.lineTo(x, y);
          }
          ctx.strokeStyle = `rgba(${layer.color}, ${(layer.alpha * waveEnvelope).toFixed(3)})`;
          ctx.lineWidth = layer.width;
          ctx.stroke();
        }
      }

      if (!exitedRef.current) {
        rafId = window.requestAnimationFrame(drawFrame);
      }
    };

    rafId = window.requestAnimationFrame(drawFrame);

    return () => {
      window.cancelAnimationFrame(rafId);
      window.removeEventListener("resize", resize);
    };
  }, [prefersReducedMotion, triggerExit]);

  const showIdentity = phase !== "awakening";
  const showImmersion = phase === "immersion" || phase === "holding";
  const isExiting = phase === "exiting";

  const isMaterial = launchTheme === "material-dark";
  const isGlass = launchTheme === "glassmorphism";
  const isNeu = launchTheme === "neumorphism";
  const isCinematic = launchTheme === "cinematic";

  const rootBgClass = isNeu
    ? "bg-[#232329]"
    : isMaterial
      ? "bg-[#101012]"
      : isCinematic
        ? "bg-[#0b0908]"
        : "bg-[#0c0a12]";

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label="Overtune launch sequence"
      data-phase={phase}
      data-launch-theme={launchTheme}
      className={`fixed inset-0 z-[100] flex select-none items-center justify-center overflow-hidden ${rootBgClass} transition-all duration-[650ms] ease-[cubic-bezier(0.22,1,0.36,1)] ${
        isExiting
          ? "pointer-events-none scale-[1.03] opacity-0 blur-[6px]"
          : "opacity-100"
      }`}
    >
      {/* Theme 1: Material Dark — minimal tonal elevation & geometric hairline */}
      {isMaterial && (
        <div aria-hidden="true" className="pointer-events-none absolute inset-0 flex items-center justify-center">
          <div
            className={`h-[1px] w-[min(520px,78vw)] bg-gradient-to-r from-transparent via-[#f0b994]/45 to-transparent transition-all duration-[900ms] ease-out ${
              phase === "awakening" ? "scale-x-0 opacity-0" : "scale-x-100 opacity-100"
            }`}
          />
          <div
            className={`absolute h-[260px] w-[min(460px,82vw)] rounded-2xl border border-white/[0.08] bg-[#18181c] shadow-[0_24px_60px_rgba(0,0,0,0.55)] transition-all duration-[900ms] ease-[cubic-bezier(0.22,1,0.36,1)] ${
              showIdentity ? "scale-100 opacity-100" : "scale-95 opacity-0"
            }`}
          />
        </div>
      )}

      {/* Theme 2 & 4: Glassmorphism & Cinematic — atmospheric blooms & canvas wave ribbons */}
      {(isGlass || isCinematic) && (
        <>
          <div
            aria-hidden="true"
            className={`pointer-events-none absolute inset-0 ${
              isCinematic
                ? "bg-[radial-gradient(640px_420px_at_35%_30%,rgba(240,185,148,0.16),transparent_68%),radial-gradient(560px_440px_at_70%_70%,rgba(92,54,38,0.2),transparent_70%)]"
                : "bg-[radial-gradient(640px_420px_at_30%_28%,rgba(240,185,148,0.14),transparent_65%),radial-gradient(560px_440px_at_72%_68%,rgba(124,96,152,0.14),transparent_68%)]"
            }`}
          />
          {!prefersReducedMotion && (
            <canvas
              ref={canvasRef}
              aria-hidden="true"
              className="pointer-events-none absolute inset-0 h-full w-full"
            />
          )}
          {isGlass && (
            <div aria-hidden="true" className="pointer-events-none absolute inset-0 flex items-center justify-center">
              <div
                className={`absolute -translate-x-16 -translate-y-10 h-44 w-72 rounded-3xl border border-white/[0.14] bg-white/[0.04] backdrop-blur-xl shadow-[inset_0_1px_0_rgba(255,255,255,0.18)] transition-all duration-[1100ms] ease-out ${
                  showIdentity ? "opacity-100 translate-x-[-4rem]" : "opacity-0 -translate-x-24"
                }`}
              />
              <div
                className={`absolute translate-x-16 translate-y-10 h-40 w-64 rounded-3xl border border-[#f0b994]/20 bg-white/[0.05] backdrop-blur-xl shadow-[inset_0_1px_0_rgba(255,255,255,0.16)] transition-all duration-[1100ms] ease-out ${
                  showImmersion ? "opacity-100 translate-x-16" : "opacity-0 translate-x-24"
                }`}
              />
            </div>
          )}
        </>
      )}

      {/* Theme 3: Neumorphism — tactile extruded surface & inset ring */}
      {isNeu && (
        <div aria-hidden="true" className="pointer-events-none absolute inset-0 flex items-center justify-center">
          <div
            className={`flex h-[280px] w-[min(440px,84vw)] items-center justify-center rounded-[32px] bg-gradient-to-br from-[#201f24] to-[#171619] transition-all duration-[950ms] ease-[cubic-bezier(0.22,1,0.36,1)] ${
              showIdentity
                ? "opacity-100 shadow-[14px_14px_30px_#0c0b0e,-12px_-12px_26px_#26252a]"
                : "opacity-0 shadow-none"
            }`}
          />
        </div>
      )}

      {/* Center Brand Identity Reveal */}
      <div className="relative z-10 flex flex-col items-center px-6 text-center">
        <div
          className={`relative flex h-16 w-16 items-center justify-center rounded-2xl transition-all duration-[950ms] ease-[cubic-bezier(0.22,1,0.36,1)] ${
            isNeu
              ? showImmersion
                ? "bg-[#19181b] shadow-[inset_4px_4px_9px_#0e0d10,inset_-3px_-3px_8px_#26252a]"
                : "bg-[#1d1c20] shadow-[6px_6px_14px_#0e0d10,-5px_-5px_12px_#26252a]"
              : ""
          } ${showIdentity ? "scale-100 opacity-100" : "scale-75 opacity-0"}`}
        >
          {(isGlass || isCinematic) && (
            <div
              aria-hidden="true"
              className={`absolute inset-0 rounded-full bg-[#F0B994]/25 blur-xl transition-opacity duration-1000 ${
                showImmersion ? "opacity-100" : "opacity-60"
              }`}
            />
          )}
          <img
            src="/logo.jpg"
            alt="Overtune"
            className="relative h-12 w-12 rounded-xl object-contain drop-shadow-[0_0_14px_rgba(240,185,148,0.4)]"
          />
        </div>

        <h1
          className={`${
            isCinematic
              ? "font-script font-normal tracking-[0.015em]"
              : "font-display font-bold tracking-[-0.03em]"
          } mt-4 max-w-full px-4 text-[64px] leading-[1.05] text-[var(--text-primary)] transition-all duration-[1000ms] ease-[cubic-bezier(0.22,1,0.36,1)] sm:text-[82px] lg:text-[96px] ${
            showIdentity
              ? "translate-y-0 opacity-100"
              : "translate-y-2 opacity-0"
          }`}
        >
          Overtune
        </h1>

        <p
          className={`font-display mt-2.5 text-[18px] italic tracking-[0.04em] text-[#A39891] transition-all delay-150 duration-[900ms] ease-[cubic-bezier(0.22,1,0.36,1)] ${
            showIdentity
              ? "translate-y-0 opacity-100"
              : "translate-y-2 opacity-0"
          }`}
        >
          {phase === "holding"
            ? "Preparing your listening space…"
            : "Sound, awakened."}
        </p>
      </div>

      {/* Skip control (keyboard & pointer accessible) */}
      <button
        type="button"
        onClick={triggerExit}
        aria-label="Skip launch intro"
        className={`wails-no-drag absolute right-7 bottom-7 z-20 rounded-full border border-white/[0.1] bg-white/[0.03] px-4 py-1.5 text-[11px] font-medium tracking-[0.12em] uppercase text-[#A39891] backdrop-blur-md transition-all duration-500 hover:border-[#F0B994]/40 hover:text-[#F5EDE7] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#F0B994] ${
          skipVisible && !isExiting
            ? "translate-y-0 opacity-100"
            : "pointer-events-none translate-y-1 opacity-0"
        }`}
      >
        Skip
      </button>
    </div>
  );
}
