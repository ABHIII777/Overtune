import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Check } from "lucide-react";
import {
  NativePermissionState,
  overtuneClient,
  UpdatePhase,
  type FlowSettings,
} from "../services/overtuneClient";
import { useUpdater } from "../hooks/useUpdater";
import { useUIStore, type ThemeMode } from "../stores/uiStore";

const THEME_OPTIONS: Array<{
  id: ThemeMode;
  name: string;
  description: string;
  previewBg: string;
  previewCard: string;
  previewAccent: string;
}> = [
  {
    id: "material-dark",
    name: "Material Dark",
    description: "Clean plain-dark surfaces with crisp tonal elevation and minimal distraction.",
    previewBg: "#0e0e10",
    previewCard: "#1e1e23",
    previewAccent: "#f0b994",
  },
  {
    id: "glassmorphism",
    name: "Glassmorphism",
    description: "Atmospheric frosted glass layers, luminous borders, and subtle ambient depth.",
    previewBg: "radial-gradient(circle at 25% 20%, rgba(240,185,148,0.22), #08070a 75%)",
    previewCard: "rgba(255,255,255,0.10)",
    previewAccent: "#f9d1b4",
  },
  {
    id: "neumorphism",
    name: "Neumorphism",
    description: "Tactile, sculptural dark surfaces with raised and inset directional lighting.",
    previewBg: "#232329",
    previewCard: "linear-gradient(145deg, #27272e, #1f1f25)",
    previewAccent: "#f0b994",
  },
  {
    id: "cinematic",
    name: "Cinematic",
    description: "Restored warm dark editorial stage with artwork lighting and signature script.",
    previewBg: "radial-gradient(circle at 60% 28%, rgba(240,185,148,0.20), #0b0908 75%)",
    previewCard: "#120f0e",
    previewAccent: "#f0b994",
  },
];

export function SettingsPage() {
  const theme = useUIStore((s) => s.theme);
  const setTheme = useUIStore((s) => s.setTheme);
  const {
    status: updateStatus,
    notification: updateNotification,
    checkForUpdates,
    downloadUpdate,
    installStagedUpdate,
    setNotificationPrefs,
    requestNativePermission,
  } = useUpdater();
  const [updateError, setUpdateError] = useState("");
  const queryClient = useQueryClient();
  const [cookieInput, setCookieInput] = useState("");
  const [authMsg, setAuthMsg] = useState<string | null>(null);
  const [googleAuthPending, setGoogleAuthPending] = useState(false);
  const [googleAuthErr, setGoogleAuthErr] = useState<string | null>(null);

  const { data: accountStatus } = useQuery({
    queryKey: ["account", "status"],
    queryFn: () => overtuneClient.getAccountStatus(),
  });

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

  const invalidateAccountScopedData = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ["account", "status"] }),
      queryClient.invalidateQueries({ queryKey: ["catalog", "home"] }),
      queryClient.invalidateQueries({ queryKey: ["catalog", "personalized-home"] }),
      queryClient.invalidateQueries({ queryKey: ["recommendations", "taste-profile"] }),
      queryClient.invalidateQueries({ queryKey: ["library"] }),
    ]);
  };

  const handleGoogleSignIn = async () => {
    setGoogleAuthErr(null);
    setGoogleAuthPending(true);
    try {
      await overtuneClient.signInWithGoogle();
      await invalidateAccountScopedData();
    } catch (err) {
      setGoogleAuthErr(err instanceof Error ? err.message : String(err));
      await queryClient.invalidateQueries({ queryKey: ["account", "status"] });
    } finally {
      setGoogleAuthPending(false);
    }
  };

  const handleCancelGoogleSignIn = async () => {
    await overtuneClient.cancelGoogleSignIn();
    setGoogleAuthPending(false);
  };

  const handleGoogleSignOut = async () => {
    setGoogleAuthErr(null);
    await overtuneClient.signOutGoogle();
    await invalidateAccountScopedData();
  };

  const handleSyncNow = async () => {
    await overtuneClient.syncAccountNow();
    await queryClient.invalidateQueries({ queryKey: ["account", "status"] });
  };

  return (
    <div className="max-w-2xl space-y-6 p-6 pb-10">
      <div>
        <h1 className="type-page-title">Settings</h1>
        <p className="mt-1 text-xs text-zinc-500">
          {info ? `${info.name} v${info.version} · ${info.phase}` : "Overtune"}
        </p>
      </div>

      {/* Application Updates */}
      <div className="ot-card space-y-3 rounded-xl p-5">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 className="text-sm font-semibold text-[var(--ot-text-primary)]">
              Software Updates
            </h2>
            <p className="mt-0.5 text-xs text-[var(--ot-text-secondary)]">
              Automatically checks for stable GitHub releases on startup. Your library, playlists, and account stay intact when updating.
            </p>
          </div>
          <span className="font-mono-tech rounded-full border border-[var(--ot-border)] bg-[var(--ot-surface-secondary)] px-2.5 py-1 text-[11px] font-medium text-[var(--ot-text-primary)]">
            v{updateStatus.currentVersion || info?.version || "0.1.0"}
          </span>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <button
            type="button"
            disabled={
              updateStatus.phase === UpdatePhase.PhaseChecking ||
              updateStatus.phase === UpdatePhase.PhaseDownloading ||
              updateStatus.phase === UpdatePhase.PhaseVerifying
            }
            onClick={() => {
              setUpdateError("");
              void checkForUpdates(true);
            }}
            className="ot-btn-surface rounded-lg px-3.5 py-2 text-xs font-medium text-[var(--ot-text-primary)] transition hover:opacity-90 disabled:opacity-50"
          >
            {updateStatus.phase === UpdatePhase.PhaseChecking
              ? "Checking..."
              : "Check for Updates"}
          </button>

          {updateStatus.phase === UpdatePhase.PhaseAvailable && (
            <button
              type="button"
              onClick={() => {
                setUpdateError("");
                void downloadUpdate().catch((err) => {
                  setUpdateError(err instanceof Error ? err.message : "Download failed");
                });
              }}
              className="rounded-lg bg-[var(--ot-accent)] px-3.5 py-2 text-xs font-semibold text-[#141210] transition hover:opacity-90"
            >
              Download &amp; Stage v{updateStatus.latestVersion}
            </button>
          )}

          {updateStatus.phase === UpdatePhase.PhaseReady && (
            <button
              type="button"
              disabled={!updateStatus.canAutoInstall}
              onClick={() => {
                setUpdateError("");
                void installStagedUpdate().catch((err) => {
                  setUpdateError(err instanceof Error ? err.message : "Install failed");
                });
              }}
              className="rounded-lg bg-[var(--ot-accent)] px-3.5 py-2 text-xs font-semibold text-[#141210] transition hover:opacity-90 disabled:opacity-50"
            >
              Restart &amp; Install v{updateStatus.latestVersion}
            </button>
          )}
        </div>

        {(updateStatus.phase === UpdatePhase.PhaseDownloading ||
          updateStatus.phase === UpdatePhase.PhaseVerifying) && (
          <div className="space-y-1.5">
            <div className="h-1.5 w-full overflow-hidden rounded-full bg-white/[0.08]">
              <div
                className="h-full rounded-full bg-[var(--ot-accent)] transition-all duration-150"
                style={{ width: `${updateStatus.progressPct}%` }}
              />
            </div>
            <p className="text-[11px] text-[var(--ot-text-secondary)]">
              {updateStatus.phase === UpdatePhase.PhaseVerifying
                ? "Verifying SHA-256 checksum and bundle signature..."
                : `Downloading ${updateStatus.assetName} (${updateStatus.progressPct}%)`}
            </p>
          </div>
        )}

        {updateStatus.phase === UpdatePhase.PhaseUpToDate && (
          <p className="text-xs text-emerald-400/90">
            You&apos;re running the latest stable version.
          </p>
        )}

        {updateStatus.phase === UpdatePhase.PhaseAvailable && updateStatus.releaseNotes && (
          <div className="rounded-lg border border-[var(--ot-border)] bg-[var(--ot-surface-secondary)] p-3 text-xs text-[var(--ot-text-secondary)]">
            <p className="font-semibold text-[var(--ot-text-primary)]">
              {updateStatus.releaseTitle || `Overtune v${updateStatus.latestVersion}`}
            </p>
            <p className="mt-1 whitespace-pre-wrap leading-relaxed">
              {updateStatus.releaseNotes}
            </p>
          </div>
        )}

        {updateStatus.phase === UpdatePhase.PhaseReady && !updateStatus.canAutoInstall && (
          <p className="text-xs text-[var(--ot-text-secondary)]">
            Update verified. Self-replacement is only active when launched from a packaged <code className="text-[var(--ot-text-primary)]">Overtune.app</code> bundle.
          </p>
        )}

        {(updateError || (updateStatus.phase === UpdatePhase.PhaseError && updateStatus.error)) && (
          <p className="text-xs text-rose-400">
            {updateError || updateStatus.error}
          </p>
        )}

        <div className="space-y-2.5 border-t border-[var(--ot-border)] pt-3">
          <label className="flex cursor-pointer items-center justify-between gap-3 text-xs text-[var(--ot-text-primary)]">
            <span>In-app update notifications</span>
            <input
              type="checkbox"
              checked={updateNotification.preferences.inAppEnabled}
              onChange={(e) =>
                void setNotificationPrefs(
                  e.target.checked,
                  updateNotification.preferences.nativeEnabled
                )
              }
              className="h-4 w-4 accent-[var(--ot-accent)]"
            />
          </label>

          <label className="flex cursor-pointer items-center justify-between gap-3 text-xs text-[var(--ot-text-primary)]">
            <span>Native macOS notifications</span>
            <input
              type="checkbox"
              checked={updateNotification.preferences.nativeEnabled}
              onChange={(e) =>
                void setNotificationPrefs(
                  updateNotification.preferences.inAppEnabled,
                  e.target.checked
                )
              }
              className="h-4 w-4 accent-[var(--ot-accent)]"
            />
          </label>

          {updateNotification.preferences.nativeEnabled &&
            updateNotification.preferences.nativePermission ===
              NativePermissionState.PermissionDenied && (
              <p className="text-[11px] text-[var(--ot-text-secondary)]">
                macOS notification permission is currently denied. Enable notifications for Overtune in{" "}
                <strong className="text-[var(--ot-text-primary)]">
                  System Settings → Notifications → Overtune
                </strong>
                .
              </p>
            )}

          {updateNotification.preferences.nativeEnabled &&
            updateNotification.preferences.nativePermission ===
              NativePermissionState.PermissionNotRequested && (
              <button
                type="button"
                onClick={() => void requestNativePermission()}
                className="ot-btn-surface rounded-lg px-3 py-1.5 text-[11px] font-medium text-[var(--ot-text-primary)] transition hover:opacity-90"
              >
                Enable macOS Notification Permission
              </button>
            )}
        </div>
      </div>

      {/* Overtune Account (Google OIDC) */}
      <div className="ot-card space-y-4 rounded-xl p-5">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 className="text-sm font-semibold text-[var(--ot-text-primary)]">
              Overtune Account
            </h2>
            <p className="mt-0.5 text-xs text-[var(--ot-text-secondary)]">
              Sign in with Google to scope your library, likes, playlists, and personalized recommendations to your Overtune identity. Separate from YouTube Music.
            </p>
          </div>
          <span className="rounded-full border border-[var(--ot-border)] bg-[var(--ot-surface-secondary)] px-2.5 py-1 text-[11px] font-medium text-[var(--ot-text-primary)]">
            {accountStatus?.signedIn
              ? accountStatus.sessionState === "unverifiable_offline"
                ? "Signed In (Offline)"
                : "Signed In"
              : accountStatus?.sessionState === "expired"
                ? "Session Expired"
                : "Local Mode"}
          </span>
        </div>

        {accountStatus?.signedIn && accountStatus.user ? (
          <div className="space-y-4">
            <div className="flex flex-wrap items-center gap-4">
              {accountStatus.user.avatarUrl ? (
                <img
                  src={accountStatus.user.avatarUrl}
                  alt={accountStatus.user.displayName || accountStatus.user.email}
                  className="h-12 w-12 rounded-full object-cover ring-1 ring-[var(--ot-border)]"
                />
              ) : (
                <div className="flex h-12 w-12 items-center justify-center rounded-full bg-[var(--ot-surface-secondary)] text-sm font-semibold text-[var(--ot-accent)]">
                  {(accountStatus.user.displayName || accountStatus.user.email || "O").slice(0, 1).toUpperCase()}
                </div>
              )}
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-semibold text-[var(--ot-text-primary)]">
                  {accountStatus.user.displayName || "Overtune Listener"}
                </p>
                <p className="truncate text-xs text-[var(--ot-text-secondary)]">
                  {accountStatus.user.email}
                  {accountStatus.user.emailVerified ? " · Verified" : ""}
                </p>
                <p className="font-mono-tech mt-0.5 truncate text-[11px] text-[var(--ot-text-muted)]">
                  UUID: {accountStatus.user.id}
                </p>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  disabled={googleAuthPending}
                  onClick={() => void handleGoogleSignIn()}
                  className="ot-btn-surface rounded-lg px-3 py-1.5 text-xs font-medium text-[var(--ot-text-primary)] disabled:opacity-60"
                >
                  {googleAuthPending ? "Switching…" : "Switch Account"}
                </button>
                <button
                  type="button"
                  onClick={() => void handleSyncNow()}
                  className="ot-btn-surface rounded-lg px-3 py-1.5 text-xs font-medium text-[var(--ot-text-primary)]"
                >
                  Sync Now
                </button>
                <button
                  type="button"
                  onClick={() => void handleGoogleSignOut()}
                  className="rounded-lg border border-rose-500/30 bg-rose-500/10 px-3 py-1.5 text-xs font-medium text-rose-200 transition hover:bg-rose-500/20"
                >
                  Sign Out
                </button>
              </div>
            </div>

            <div className="grid grid-cols-1 gap-2 border-t border-[var(--ot-divider)] pt-3 text-[11px] text-[var(--ot-text-secondary)] sm:grid-cols-3">
              <div>
                <span className="text-[var(--ot-text-muted)]">Device: </span>
                <span>{accountStatus.device?.name || "Mac"}</span>
              </div>
              <div>
                <span className="text-[var(--ot-text-muted)]">Pending Sync: </span>
                <span className="font-mono-tech">{accountStatus.sync?.pendingCount ?? 0}</span>
              </div>
              <div>
                <span className="text-[var(--ot-text-muted)]">Last Login: </span>
                <span className="font-mono-tech">
                  {accountStatus.user.lastLoginAt
                    ? new Date(accountStatus.user.lastLoginAt * 1000).toLocaleDateString()
                    : "—"}
                </span>
              </div>
            </div>
          </div>
        ) : (
          <div className="space-y-2.5">
            <div className="flex flex-wrap items-center gap-2.5">
              <button
                type="button"
                disabled={googleAuthPending}
                onClick={() => void handleGoogleSignIn()}
                className="inline-flex items-center gap-2 rounded-full bg-[var(--ot-accent)] px-4 py-2 text-xs font-semibold text-[var(--ot-accent-fg)] transition hover:opacity-90 disabled:opacity-60"
              >
                {googleAuthPending ? "Waiting for browser sign-in…" : "Sign in with Google"}
              </button>
              {googleAuthPending && (
                <button
                  type="button"
                  onClick={() => void handleCancelGoogleSignIn()}
                  className="ot-btn-surface rounded-full px-3.5 py-2 text-xs font-medium text-[var(--ot-text-secondary)]"
                >
                  Cancel
                </button>
              )}
            </div>
            {accountStatus && !accountStatus.oauthConfigured && (
              <p className="text-[11px] text-[var(--ot-text-muted)]">
                Set <code className="font-mono-tech">OVERTUNE_GOOGLE_CLIENT_ID</code> to enable Google OAuth PKCE sign-in in your environment.
              </p>
            )}
            {(googleAuthErr || accountStatus?.lastError) && (
              <p className="text-xs text-rose-300">
                {googleAuthErr || accountStatus?.lastError}
              </p>
            )}
          </div>
        )}
      </div>

      {/* Appearance */}
      <div className="ot-card rounded-xl p-5">
        <div className="flex flex-col gap-1">
          <h2 className="text-sm font-semibold text-[var(--ot-text-primary)]">
            Appearance
          </h2>
          <p className="text-xs text-[var(--ot-text-secondary)]">
            Choose your visual design language. Switches instantly and sets the startup intro for your next launch.
          </p>
        </div>

        <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
          {THEME_OPTIONS.map((opt) => {
            const selected = theme === opt.id;
            return (
              <button
                key={opt.id}
                type="button"
                aria-pressed={selected}
                onClick={() => setTheme(opt.id)}
                className={`group flex flex-col rounded-xl border p-3 text-left transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--ot-accent)] ${
                  selected
                    ? "border-[var(--ot-accent)] bg-[var(--accent-active-bg)]"
                    : "border-[var(--ot-border)] bg-[var(--ot-surface-secondary)]/60 hover:border-[var(--ot-accent)]/45"
                }`}
              >
                <div
                  className="relative mb-3 flex h-16 w-full items-center justify-between overflow-hidden rounded-lg border border-white/[0.08] px-3"
                  style={{ background: opt.previewBg }}
                >
                  <div
                    className="h-9 w-16 rounded-md border border-white/[0.12]"
                    style={{
                      background: opt.previewCard,
                      boxShadow:
                        opt.id === "neumorphism"
                          ? "4px 4px 8px #0c0b0e, -3px -3px 6px #28272c"
                          : opt.id === "glassmorphism"
                            ? "inset 0 1px 0 rgba(255,255,255,0.22)"
                            : "0 2px 8px rgba(0,0,0,0.4)",
                      backdropFilter:
                        opt.id === "glassmorphism" ? "blur(8px)" : undefined,
                    }}
                  />
                  <span
                    className="h-5 w-5 rounded-full"
                    style={{
                      backgroundColor: opt.previewAccent,
                      boxShadow:
                        opt.id === "neumorphism"
                          ? "3px 3px 6px #0c0b0e, -2px -2px 5px #28272c"
                          : "none",
                    }}
                  />
                </div>

                <div className="flex items-center justify-between gap-2">
                  <span className="text-xs font-semibold text-[var(--ot-text-primary)]">
                    {opt.name}
                  </span>
                  {selected && (
                    <span className="inline-flex items-center gap-1 rounded-full bg-[var(--ot-accent)] px-2 py-0.5 text-[10px] font-semibold text-[var(--ot-accent-fg)]">
                      <Check className="h-2.5 w-2.5" />
                      Active
                    </span>
                  )}
                </div>
                <p className="mt-1 text-[11px] leading-relaxed text-[var(--ot-text-secondary)]">
                  {opt.description}
                </p>
              </button>
            );
          })}
        </div>
      </div>

      {/* Flow — Intelligent Transitions */}
      <div className="ot-card space-y-4 rounded-xl p-5">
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

      {/* Optional YouTube Music Integration (Separate from Overtune Google Account) */}
      <div className="ot-card space-y-3 rounded-xl p-4">
        <div className="flex items-center justify-between gap-3">
          <div>
            <h2 className="text-sm font-medium text-[var(--ot-text-primary)]">
              YouTube Music (Optional)
            </h2>
            <p className="mt-0.5 text-xs text-[var(--ot-text-secondary)]">
              Completely separate from your Overtune Google login. Connecting YouTube Music is optional and only used by the local adapter for authenticated catalog/stream resolution; stored in macOS Keychain.
            </p>
          </div>
          <span className="shrink-0 rounded-full border border-[var(--ot-border)] bg-[var(--ot-surface-secondary)] px-2.5 py-1 text-[11px] font-medium text-[var(--ot-text-primary)]">
            {authStatus?.authenticated ? "Connected" : "Not Connected"}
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
