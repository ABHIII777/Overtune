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

  const { data: info } = useQuery({
    queryKey: ["app", "info"],
    queryFn: () => overtuneClient.getAppInfo(),
  });

  const { data: flow } = useQuery({
    queryKey: ["settings", "flow"],
    queryFn: () => overtuneClient.getFlowSettings(),
  });

  const updateFlow = async (patch: Partial<FlowSettings>) => {
    if (!flow) return;
    const next = { ...flow, ...patch };
    queryClient.setQueryData(["settings", "flow"], next);
    await overtuneClient.updateFlowSettings(next);
  };

  return (
    <div className="max-w-2xl space-y-6 p-6 pb-10">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Settings</h1>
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

      {/* Audio & System Status */}
      <div className="flex items-center justify-between rounded-xl border border-white/[0.07] bg-white/[0.02] p-4">
        <div className="pr-4">
          <h2 className="text-sm font-medium">Audio Engine</h2>
          <p className="mt-0.5 text-xs text-zinc-500">
            FFmpeg out-of-process PCM decoder + macOS Core Audio output.
          </p>
        </div>
        <span className="shrink-0 rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1 text-[11px] font-medium text-zinc-300">
          {info?.audioEngineReady ? "Ready" : "Standby"}
        </span>
      </div>
    </div>
  );
}
