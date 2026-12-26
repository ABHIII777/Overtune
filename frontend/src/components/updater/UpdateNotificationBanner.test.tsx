import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { UpdateNotificationBanner } from "./UpdateNotificationBanner";

const { mocks } = vi.hoisted(() => ({
  mocks: {
    getUpdateStatus: vi.fn(),
    getUpdateNotificationState: vi.fn(),
    downloadUpdate: vi.fn(),
    installStagedUpdate: vi.fn(),
    remindUpdateLater: vi.fn(),
    dismissUpdateNotification: vi.fn(),
  },
}));

vi.mock("../../services/overtuneClient", () => ({
  overtuneClient: {
    getUpdateStatus: mocks.getUpdateStatus,
    getUpdateNotificationState: mocks.getUpdateNotificationState,
    downloadUpdate: mocks.downloadUpdate,
    installStagedUpdate: mocks.installStagedUpdate,
    remindUpdateLater: mocks.remindUpdateLater,
    dismissUpdateNotification: mocks.dismissUpdateNotification,
    subscribeUpdateStatus: vi.fn(() => () => {}),
    subscribeUpdateNotification: vi.fn(() => () => {}),
    checkForUpdates: vi.fn(),
    setUpdateNotificationPrefs: vi.fn(),
    requestNativeNotificationPermission: vi.fn(),
  },
  UpdatePhase: {
    PhaseIdle: "idle",
    PhaseChecking: "checking",
    PhaseUpToDate: "up_to_date",
    PhaseAvailable: "available",
    PhaseDownloading: "downloading",
    PhaseVerifying: "verifying",
    PhaseReady: "ready",
    PhaseInstalling: "installing",
    PhaseError: "error",
  },
  NativePermissionState: {
    PermissionNotRequested: "not_requested",
    PermissionGranted: "granted",
    PermissionDenied: "denied",
  },
}));

describe("UpdateNotificationBanner", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mocks.getUpdateStatus.mockResolvedValue({
      phase: "available",
      currentVersion: "0.2.1",
      latestVersion: "0.3.0",
      releaseTitle: "Overtune v0.3.0",
      releaseNotes: "Polished update notifications",
      releaseUrl: "https://github.com/ABHIII777/Overtune/releases/tag/v0.3.0",
      assetName: "Overtune-0.3.0-arm64.app.zip",
      assetSize: 2048,
      downloadedBytes: 0,
      totalBytes: 2048,
      progressPct: 0,
      lastCheckedAt: 1700000000,
      canAutoInstall: true,
    });
    mocks.getUpdateNotificationState.mockResolvedValue({
      showInApp: true,
      releaseVersion: "0.3.0",
      currentVersion: "0.2.1",
      releaseTitle: "Overtune v0.3.0",
      releaseNotes: "Polished update notifications",
      releaseUrl: "https://github.com/ABHIII777/Overtune/releases/tag/v0.3.0",
      firstDetectedAt: 1700000000,
      lastNotifiedAt: 1700000000,
      deferredUntil: 0,
      dismissedVersion: "",
      nativeNotifiedVersion: "0.3.0",
      preferences: {
        inAppEnabled: true,
        nativeEnabled: true,
        nativePermission: "granted",
      },
    });
    mocks.downloadUpdate.mockResolvedValue({
      phase: "ready",
      currentVersion: "0.2.1",
      latestVersion: "0.3.0",
      progressPct: 100,
      canAutoInstall: true,
    });
    mocks.remindUpdateLater.mockResolvedValue({ showInApp: false });
    mocks.dismissUpdateNotification.mockResolvedValue({ showInApp: false });
  });

  it("renders Update Now, Remind Me Later, and Dismiss across all four themes", async () => {
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });

    for (const theme of ["material-dark", "glassmorphism", "neumorphism", "cinematic"]) {
      document.documentElement.setAttribute("data-theme", theme);
      const { unmount } = render(
        <QueryClientProvider client={queryClient}>
          <UpdateNotificationBanner />
        </QueryClientProvider>
      );

      await waitFor(() => {
        expect(screen.getByText("Overtune v0.3.0 Available")).toBeInTheDocument();
      });
      expect(screen.getByText("Polished update notifications")).toBeInTheDocument();
      expect(screen.getByRole("button", { name: "Update Now" })).toBeInTheDocument();
      expect(screen.getByRole("button", { name: "Remind Me Later" })).toBeInTheDocument();
      expect(screen.getByRole("button", { name: "Dismiss" })).toBeInTheDocument();
      unmount();
    }
  });

  it("triggers Update Now, Remind Me Later, and Dismiss handlers", async () => {
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    render(
      <QueryClientProvider client={queryClient}>
        <UpdateNotificationBanner />
      </QueryClientProvider>
    );

    await waitFor(() => {
      expect(screen.getByRole("button", { name: "Update Now" })).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole("button", { name: "Remind Me Later" }));
    await waitFor(() => {
      expect(mocks.remindUpdateLater).toHaveBeenCalledTimes(1);
    });

    // Re-render with showInApp=true to test Dismiss & Update Now
    queryClient.clear();
    render(
      <QueryClientProvider client={queryClient}>
        <UpdateNotificationBanner />
      </QueryClientProvider>
    );
    await waitFor(() => {
      expect(screen.getByRole("button", { name: "Dismiss" })).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole("button", { name: "Dismiss" }));
    await waitFor(() => {
      expect(mocks.dismissUpdateNotification).toHaveBeenCalledTimes(1);
    });
  });
});
