import { useQuery } from "@tanstack/react-query";
import { overtuneClient } from "../services/overtuneClient";
import { useUIStore, type ThemeMode } from "../stores/uiStore";

const THEME_OPTIONS: { id: ThemeMode; label: string }[] = [
  { id: "dark", label: "Dark" },
  { id: "light", label: "Light" },
  { id: "system", label: "System" },
];

export function SettingsPage() {
  const theme = useUIStore((s) => s.theme);
  const setTheme = useUIStore((s) => s.setTheme);

  const { data: info } = useQuery({
    queryKey: ["app", "info"],
    queryFn: () => overtuneClient.getAppInfo(),
  });

  const sections = [
    {
      title: "Flow — Intelligent Transitions",
      description: "Beat-matched, harmonic, and loudness-normalized transitions.",
      status: "Scheduled for Phase 6",
    },
    {
      title: "Audio Engine",
      description: "Dedicated decoding pipeline and macOS Core Audio output.",
      status: info?.audioEngineReady ? "Ready" : "Scheduled for Phase 4",
    },
    {
      title: "Streaming & Library",
      description: "YouTube Music Kotlin adapter and SQLite local persistence.",
      status: "Phases 3 & 5",
    },
  ];

  return (
    <div className="max-w-2xl space-y-6 p-6 pb-10">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Settings</h1>
        <p className="mt-1 text-xs text-zinc-500">
          {info ? `${info.name} v${info.version} · ${info.phase}` : "Overtune"}
        </p>
      </div>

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

      <div className="space-y-3">
        {sections.map((section) => (
          <div
            key={section.title}
            className="flex items-center justify-between rounded-xl border border-white/[0.07] bg-white/[0.02] p-4"
          >
            <div className="pr-4">
              <h2 className="text-sm font-medium">{section.title}</h2>
              <p className="mt-0.5 text-xs text-zinc-500">{section.description}</p>
            </div>
            <span className="shrink-0 rounded-full border border-white/10 bg-white/[0.04] px-2.5 py-1 text-[11px] font-medium text-zinc-300">
              {section.status}
            </span>
          </div>
        ))}
      </div>
    </div>
  );
}
