import { useState } from "react";
import { Download, RotateCcw, Sparkles, X } from "lucide-react";
import { AnimatePresence, motion } from "framer-motion";
import { useUpdater } from "../../hooks/useUpdater";
import { UpdatePhase } from "../../services/overtuneClient";

export function UpdateNotificationBanner() {
  const {
    status,
    notification,
    downloadUpdate,
    installStagedUpdate,
    remindLater,
    dismissNotification,
  } = useUpdater();
  const [actionError, setActionError] = useState("");

  if (!notification.showInApp) {
    return null;
  }

  const isDownloading =
    status.phase === UpdatePhase.PhaseDownloading ||
    status.phase === UpdatePhase.PhaseVerifying;
  const isReady = status.phase === UpdatePhase.PhaseReady;
  const version = notification.releaseVersion || status.latestVersion;

  return (
    <AnimatePresence>
      <motion.aside
        role="region"
        aria-label="Update notification"
        initial={{ opacity: 0, y: 14, scale: 0.98 }}
        animate={{ opacity: 1, y: 0, scale: 1 }}
        exit={{ opacity: 0, y: 10, scale: 0.98 }}
        transition={{ duration: 0.2, ease: "easeOut" }}
        className="ot-popover fixed right-4 bottom-[106px] left-4 z-40 rounded-2xl border border-[var(--ot-border)] p-4 shadow-2xl sm:right-6 sm:left-auto sm:w-[396px]"
      >
        <div className="flex items-start gap-3">
          <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-[var(--accent-primary)]/15 text-[var(--accent-primary)]">
            <Sparkles className="h-4 w-4" />
          </div>

          <div className="min-w-0 flex-1">
            <div className="flex items-start justify-between gap-2">
              <div>
                <p className="font-display text-[15px] leading-snug font-semibold text-[var(--ot-text-primary)]">
                  {isReady
                    ? `Overtune v${version} Ready`
                    : `Overtune v${version} Available`}
                </p>
                <p className="font-mono-tech mt-0.5 text-[11px] text-[var(--ot-text-muted)]">
                  Current: v{notification.currentVersion} → New: v{version}
                </p>
              </div>

              <button
                type="button"
                onClick={() => void dismissNotification()}
                aria-label="Dismiss update notification"
                title="Dismiss"
                className="rounded-lg p-1 text-[var(--ot-text-muted)] transition hover:bg-white/[0.06] hover:text-[var(--ot-text-primary)]"
              >
                <X className="h-4 w-4" />
              </button>
            </div>

            {notification.releaseNotes && !isDownloading && (
              <p className="mt-2 line-clamp-3 whitespace-pre-line text-xs leading-relaxed text-[var(--ot-text-secondary)]">
                {notification.releaseNotes}
              </p>
            )}

            {isDownloading && (
              <div className="mt-2.5 space-y-1.5">
                <div className="h-1.5 w-full overflow-hidden rounded-full bg-white/[0.08]">
                  <div
                    className="h-full rounded-full bg-[var(--accent-primary)] transition-all duration-150"
                    style={{ width: `${status.progressPct}%` }}
                  />
                </div>
                <p className="text-[11px] text-[var(--ot-text-secondary)]">
                  {status.phase === UpdatePhase.PhaseVerifying
                    ? "Verifying checksum and bundle signature..."
                    : `Downloading update (${status.progressPct}%)...`}
                </p>
              </div>
            )}

            {(actionError ||
              (status.phase === UpdatePhase.PhaseError && status.error)) && (
              <p className="mt-2 text-xs text-rose-400">
                {actionError || status.error}
              </p>
            )}

            <div className="mt-3.5 flex flex-wrap items-center gap-2">
              {isReady ? (
                <button
                  type="button"
                  disabled={!status.canAutoInstall}
                  onClick={() => {
                    setActionError("");
                    void installStagedUpdate().catch((err) => {
                      setActionError(
                        err instanceof Error ? err.message : "Install failed"
                      );
                    });
                  }}
                  className="inline-flex items-center gap-1.5 rounded-lg bg-[var(--accent-primary)] px-3 py-1.5 text-xs font-semibold text-[var(--accent-foreground)] transition hover:bg-[var(--accent-strong)] disabled:opacity-50"
                >
                  <RotateCcw className="h-3.5 w-3.5" />
                  <span>Restart &amp; Update</span>
                </button>
              ) : (
                <button
                  type="button"
                  disabled={isDownloading}
                  onClick={() => {
                    setActionError("");
                    void downloadUpdate().catch((err) => {
                      setActionError(
                        err instanceof Error ? err.message : "Download failed"
                      );
                    });
                  }}
                  className="inline-flex items-center gap-1.5 rounded-lg bg-[var(--accent-primary)] px-3 py-1.5 text-xs font-semibold text-[var(--accent-foreground)] transition hover:bg-[var(--accent-strong)] disabled:opacity-50"
                >
                  <Download className="h-3.5 w-3.5" />
                  <span>{isDownloading ? "Updating..." : "Update Now"}</span>
                </button>
              )}

              {!isDownloading && (
                <>
                  <button
                    type="button"
                    onClick={() => void remindLater()}
                    className="ot-btn-surface rounded-lg px-2.5 py-1.5 text-xs font-medium text-[var(--ot-text-secondary)] transition hover:text-[var(--ot-text-primary)]"
                  >
                    Remind Me Later
                  </button>
                  <button
                    type="button"
                    onClick={() => void dismissNotification()}
                    className="rounded-lg px-2 py-1.5 text-xs text-[var(--ot-text-muted)] transition hover:text-[var(--ot-text-primary)]"
                  >
                    Dismiss
                  </button>
                </>
              )}
            </div>
          </div>
        </div>
      </motion.aside>
    </AnimatePresence>
  );
}
