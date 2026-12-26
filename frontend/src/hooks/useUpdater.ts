import { useEffect } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  NativePermissionState,
  overtuneClient,
  UpdatePhase,
  type UpdateNotificationState,
  type UpdateStatus,
} from "../services/overtuneClient";

const UPDATER_QUERY_KEY = ["updater", "status"] as const;
const UPDATER_NOTIF_QUERY_KEY = ["updater", "notification"] as const;

const FALLBACK_UPDATE_STATUS: UpdateStatus = {
  phase: UpdatePhase.PhaseIdle,
  currentVersion: "0.2.1",
  latestVersion: "",
  releaseTitle: "",
  releaseNotes: "",
  releaseUrl: "",
  assetName: "",
  assetSize: 0,
  downloadedBytes: 0,
  totalBytes: 0,
  progressPct: 0,
  lastCheckedAt: 0,
  canAutoInstall: false,
};

const FALLBACK_NOTIFICATION_STATE: UpdateNotificationState = {
  showInApp: false,
  releaseVersion: "",
  currentVersion: "0.2.1",
  releaseTitle: "",
  releaseNotes: "",
  releaseUrl: "",
  firstDetectedAt: 0,
  lastNotifiedAt: 0,
  deferredUntil: 0,
  dismissedVersion: "",
  nativeNotifiedVersion: "",
  preferences: {
    inAppEnabled: true,
    nativeEnabled: true,
    nativePermission: NativePermissionState.PermissionNotRequested,
  },
};

export function useUpdater() {
  const queryClient = useQueryClient();

  const { data: status = FALLBACK_UPDATE_STATUS } = useQuery({
    queryKey: UPDATER_QUERY_KEY,
    queryFn: () => overtuneClient.getUpdateStatus(),
    staleTime: Infinity,
  });

  const { data: notification = FALLBACK_NOTIFICATION_STATE } = useQuery({
    queryKey: UPDATER_NOTIF_QUERY_KEY,
    queryFn: () => overtuneClient.getUpdateNotificationState(),
    staleTime: Infinity,
  });

  useEffect(() => {
    const offStatus = overtuneClient.subscribeUpdateStatus((next) => {
      queryClient.setQueryData(UPDATER_QUERY_KEY, next);
    });
    const offNotif = overtuneClient.subscribeUpdateNotification((next) => {
      queryClient.setQueryData(UPDATER_NOTIF_QUERY_KEY, next);
    });
    return () => {
      offStatus();
      offNotif();
    };
  }, [queryClient]);

  const syncStatus = (next: UpdateStatus) => {
    queryClient.setQueryData(UPDATER_QUERY_KEY, next);
    return next;
  };

  const syncNotif = (next: UpdateNotificationState) => {
    queryClient.setQueryData(UPDATER_NOTIF_QUERY_KEY, next);
    return next;
  };

  return {
    status,
    notification,
    checkForUpdates: async (force = false) => {
      const next = syncStatus(await overtuneClient.checkForUpdates(force));
      syncNotif(await overtuneClient.getUpdateNotificationState());
      return next;
    },
    downloadUpdate: async () => syncStatus(await overtuneClient.downloadUpdate()),
    installStagedUpdate: async () => overtuneClient.installStagedUpdate(),
    remindLater: async () => syncNotif(await overtuneClient.remindUpdateLater()),
    dismissNotification: async () =>
      syncNotif(await overtuneClient.dismissUpdateNotification()),
    setNotificationPrefs: async (inAppEnabled: boolean, nativeEnabled: boolean) =>
      syncNotif(
        await overtuneClient.setUpdateNotificationPrefs(
          inAppEnabled,
          nativeEnabled
        )
      ),
    requestNativePermission: async () =>
      syncNotif(await overtuneClient.requestNativeNotificationPermission()),
  };
}
