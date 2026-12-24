import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { overtuneClient, type FlowSettings } from "../services/overtuneClient";
import { useUIStore, type ThemeMode } from "../stores/uiStore";

const THEME_OPTIONS: { id: ThemeMode; label: string }[] = [
  { id: "dark", label: "Dark" },
  { id: "light", label: "Light" },
  { id: "system", label: "System" },
];

export function SettingsPage() {
  const theme = useUIStore((s) => s.theme);
  const setTheme = useUIStore((s) => s.setTheme);
  const queryClient = useQueryClient();
  const [cookieInput, setCookieInput] = useState("");
  const [authMsg, setAuthMsg] = useState<string | null>(null);

  const { data: info } = useQuery({
    queryKey: ["app", "info"],
    queryFn: () => overtuneClient.getAppInfo(),
  });

  const { data: flow } = useQuery({
    queryKey: ["settings", "flow"],
    queryFn: () => overtuneClient.getFlowSettings(),
  });

  const { data: authStatus } = useQuery({
    queryKey: ["streaming", "auth"],
    queryFn: () => overtuneClient.getStreamingAuthStatus(),
  });

  const { data: telemetry } = useQuery({
    queryKey: ["streaming", "telemetry"],
    queryFn: () => overtuneClient.getStreamingTelemetry(),
    refetchInterval: 1000,
  });

  const updateFlow = async (patch: Partial<FlowSettings>) => {
    if (!flow) return;
    const next = { ...flow, ...patch };
    queryClient.setQueryData(["settings", "flow"], next);
    await overtuneClient.updateFlowSettings(next);
  };

  const handleSaveCookie = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!cookieInput.trim()) return;
    try {
      await overtuneClient.setStreamingAuth(cookieInput.trim());
      setCookieInput("");
      setAuthMsg("Credentials saved in macOS Keychain.");
      await queryClient.invalidateQueries({ queryKey: ["streaming", "auth"] });
    } catch (err) {
      setAuthMsg(`Failed: ${String(err)}`);
    }
  };

  const handleClearAuth = async () => {
    await overtuneClient.clearStreamingAuth();
    setAuthMsg("Credentials cleared from macOS Keychain.");
    await queryClient.invalidateQueries({ queryKey: ["streaming", "auth"] });
  };

  return (
    <div className="max-w-2xl space-y-6 p-6 pb-10">
      <div>
        <h1 className="type-page-title">Settings</h1>
        <p className="mt-1 text-xs text-zinc-500">
          {info ? `${info.name} v${info.version} · ${info.phase}` : "Overtune"}
        </p>
      </div>

      {/* Appearance */}
      <div className="rounded-xl border border-white/[0.07] bg-white/[0.02] p-4">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h2 className="text-sm font-medium">Appearance</h2>
            <p className="mt-0.5 text-xs text-zinc-500">
              Dark-first interface with optional light and system theme support.
            </p>
          </div>
          <div className="inline-flex rounded-lg border border-white/10 bg-white/[0.03] p-0.5">
            {THEME_OPTIONS.map((opt) => (
              <button
                key={opt.id}
                type="button"
                onClick={() => setTheme(opt.id)}
                className={`rounded-md px-3 py-1 text-xs font-medium transition ${
                  theme === opt.id
                    ? "bg-white/15 text-white"
                    : "text-zinc-400 hover:text-zinc-200"
                }`}
              >
                {opt.label}
              </button>
            ))}
          </div>
        </div>
      </div>

      {/* Flow — Intelligent Transitions */}
      <div className="space-y-4 rounded-xl border border-white/[0.07] bg-white/[0.02] p-4">
        <div>
          <h2 className="text-sm font-medium">Flow — Intelligent Transitions</h2>
          <p className="mt-0.5 text-xs text-zinc-500">
            Beat-matched, harmonic, and loudness-normalized transitions persisted in SQLite.
          </p>
        </div>

        {flow && (
          <div className="space-y-3 pt-1">
            {(
              [
                ["enabled", "Enable Flow"],
                ["beatMatching", "Beat Matching"],
                ["harmonicMixing", "Harmonic Mixing (Camelot)"],
                ["tempoAdjustment", "Tempo Adjustment (+/- 6%)"],
                ["loudnessNormalization", "Loudness Normalization (-14 LUFS)"],
                ["avoidVocalOverlap", "Avoid Vocal Overlap"],
              ] as const
            ).map(([key, label]) => (
              <label
                key={key}
                className="flex cursor-pointer items-center justify-between text-xs text-zinc-300"
              >
                <span>{label}</span>
                <input
                  type="checkbox"
                  checked={Boolean(flow[key])}
                  onChange={(e) => void updateFlow({ [key]: e.target.checked })}
                  className="h-4 w-4 accent-sky-400"
                />
              </label>
            ))}

            <div className="flex items-center justify-between pt-1 text-xs text-zinc-300">
              <span>Transition Duration ({(flow.transitionDurationMs / 1000).toFixed(1)}s)</span>
              <input
                type="range"
                min={1000}
                max={12000}
                step={500}
                value={flow.transitionDurationMs}
                onChange={(e) =>
                  void updateFlow({ transitionDurationMs: Number(e.target.value) })
                }
                className="w-36 accent-sky-400"
              />
            </div>
          </div>
        )}
      </div>

      {/* Streaming Account (macOS Keychain) */}
      <div className="space-y-3 rounded-xl border border-white/[0.07] bg-white/[0.02] p-4">
        <div className="flex items-center justify-between">
          <div>
            <h2 className="text-sm font-medium">YouTube Music Session</h2>
            <p className="mt-0.5 text-xs text-zinc-500">
              Optional cookie stored securely in macOS Keychain; never exposed to the UI.
            </p>
          </div>
          <span className="rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1 text-[11px] font-medium text-zinc-300">
            {authStatus?.authenticated ? "Authenticated" : "Guest"}
          </span>
        </div>

        <form onSubmit={handleSaveCookie} className="flex gap-2">
          <input
            type="password"
            value={cookieInput}
            onChange={(e) => setCookieInput(e.target.value)}
            placeholder="Paste YouTube Music Cookie header..."
            className="flex-1 rounded-lg border border-white/10 bg-white/[0.04] px-3 py-1.5 text-xs text-white placeholder-zinc-500 outline-none focus:border-sky-500/50"
          />
          <button
            type="submit"
            className="rounded-lg bg-white px-3 py-1.5 text-xs font-medium text-zinc-950 transition hover:bg-zinc-200"
          >
            Save
          </button>
          {authStatus?.authenticated && (
            <button
              type="button"
              onClick={() => void handleClearAuth()}
              className="rounded-lg border border-white/10 px-3 py-1.5 text-xs font-medium text-zinc-300 hover:bg-white/10"
            >
              Clear
            </button>
          )}
        </form>
        {authMsg && <p className="text-xs text-sky-400">{authMsg}</p>}
      </div>

      {/* Audio & Streaming Status */}
      <div className="space-y-4 rounded-xl border border-white/[0.07] bg-white/[0.02] p-4">
        <div className="flex items-center justify-between">
          <div className="pr-4">
            <h2 className="text-sm font-medium">Audio & Streaming Telemetry</h2>
            <p className="mt-0.5 text-xs text-zinc-500">
              Live FFmpeg PCM decoder, HTTP/2 prefetch ring, and Core Audio metrics.
            </p>
          </div>
          <span className="shrink-0 rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1 text-[11px] font-medium text-zinc-300">
            {info?.audioEngineReady ? "Audio Ready" : "Standby"} ·{" "}
            {info?.streamingReady ? "Streaming Ready" : "Offline"}
          </span>
        </div>

        {telemetry && (
          <div className="grid grid-cols-2 gap-3 border-t border-white/[0.06] pt-3 text-xs sm:grid-cols-4">
            <div>
              <p className="text-zinc-500">DNS / TCP / TLS</p>
              <p className="mt-0.5 font-medium tabular-nums text-zinc-200">
                {telemetry.dnsMs.toFixed(1)} / {telemetry.connectMs.toFixed(1)} / {telemetry.tlsMs.toFixed(1)} ms
              </p>
            </div>
            <div>
              <p className="text-zinc-500">TTFB / Resolve</p>
              <p className="mt-0.5 font-medium tabular-nums text-zinc-200">
                {telemetry.ttfbMs.toFixed(1)} ms / {telemetry.streamResolutionMs} ms
              </p>
            </div>
            <div>
              <p className="text-zinc-500">First PCM / Audible</p>
              <p className="mt-0.5 font-medium tabular-nums text-zinc-200">
                {telemetry.timeToFirstPcmMs} ms / {telemetry.timeToFirstAudibleMs} ms
              </p>
            </div>
            <div>
              <p className="text-zinc-500">Throughput / Speed</p>
              <p className="mt-0.5 font-medium tabular-nums text-zinc-200">
                {(telemetry.networkThroughputBps / 1024).toFixed(0)} KB/s · {telemetry.decoderThroughputX.toFixed(1)}x
              </p>
            </div>
            <div>
              <p className="text-zinc-500">Encoded Buffer</p>
              <p className="mt-0.5 font-medium tabular-nums text-zinc-200">
                {(telemetry.encodedBufferBytes / 1024).toFixed(0)} / {(telemetry.encodedBufferCap / 1024).toFixed(0)} KB
              </p>
            </div>
            <div>
              <p className="text-zinc-500">PCM Ring</p>
              <p className="mt-0.5 font-medium tabular-nums text-zinc-200">
                {telemetry.pcmBufferSamples} / {telemetry.pcmBufferCap}
              </p>
            </div>
            <div>
              <p className="text-zinc-500">Format / Cache</p>
              <p className="mt-0.5 font-medium text-zinc-200">
                {telemetry.selectedMimeType || "—"} · {telemetry.cacheHit ? "Cache Hit" : "Network"}
              </p>
            </div>
            <div>
              <p className="text-zinc-500">Underruns</p>
              <p className="mt-0.5 font-medium tabular-nums text-zinc-200">
                {telemetry.underrunCount}
              </p>
            </div>
          </div>
        )}
      </div>

      {/* Local-First Personalization & Privacy */}
      <div className="rounded-xl border border-zinc-800 bg-zinc-900/50 p-5">
        <h2 className="text-sm font-semibold text-zinc-200">
          Local Personalization &amp; Privacy
        </h2>
        <p className="mt-1 text-xs text-zinc-400">
          Recommendations are computed 100% locally in SQLite without accounts or cloud tracking.
          Clearing history or resetting your taste profile preserves your liked tracks, playlists, and cached audio.
        </p>
        <div className="mt-4 flex flex-wrap gap-2">
          <button
            type="button"
            onClick={() => {
              void overtuneClient.refreshRecommendationProfile().then(() => {
                void queryClient.invalidateQueries({ queryKey: ["catalog", "personalized-home"] });
                void queryClient.invalidateQueries({ queryKey: ["recommendations", "taste-profile"] });
              });
            }}
            className="rounded-lg border border-zinc-700 bg-zinc-800 px-3 py-1.5 text-xs font-medium text-zinc-200 transition hover:border-amber-400/50 hover:text-amber-200"
          >
            Refresh Recommendations
          </button>
          <button
            type="button"
            onClick={() => {
              void overtuneClient.clearListeningHistory().then(() => {
                void queryClient.invalidateQueries({ queryKey: ["catalog", "personalized-home"] });
                void queryClient.invalidateQueries({ queryKey: ["recommendations", "taste-profile"] });
              });
            }}
            className="rounded-lg border border-zinc-700 bg-zinc-800 px-3 py-1.5 text-xs font-medium text-zinc-200 transition hover:border-zinc-500"
          >
            Clear Listening History
          </button>
          <button
            type="button"
            onClick={() => {
              void overtuneClient.resetTasteProfile().then(() => {
                void queryClient.invalidateQueries({ queryKey: ["catalog", "personalized-home"] });
                void queryClient.invalidateQueries({ queryKey: ["recommendations", "taste-profile"] });
              });
            }}
            className="rounded-lg border border-rose-500/30 bg-rose-500/10 px-3 py-1.5 text-xs font-medium text-rose-200 transition hover:bg-rose-500/20"
          >
            Reset Taste Profile
          </button>
        </div>
      </div>
    </div>
  );
}
