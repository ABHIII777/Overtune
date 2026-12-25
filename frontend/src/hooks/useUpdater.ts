import { useEffect } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  overtuneClient,
  UpdatePhase,
  type UpdateStatus,
} from "../services/overtuneClient";

const UPDATER_QUERY_KEY = ["updater", "status"] as const;

const FALLBACK_UPDATE_STATUS: UpdateStatus = {
  phase: UpdatePhase.PhaseIdle,
  currentVersion: "0.1.0",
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

export function useUpdater() {
  const queryClient = useQueryClient();

  const { data: status = FALLBACK_UPDATE_STATUS } = useQuery({
    queryKey: UPDATER_QUERY_KEY,
    queryFn: () => overtuneClient.getUpdateStatus(),
    staleTime: Infinity,
  });

  useEffect(() => {
    return overtuneClient.subscribeUpdateStatus((next) => {
      queryClient.setQueryData(UPDATER_QUERY_KEY, next);
    });
  }, [queryClient]);

  const sync = (next: UpdateStatus) => {
    queryClient.setQueryData(UPDATER_QUERY_KEY, next);
    return next;
  };

  return {
    status,
    checkForUpdates: async (force = false) =>
      sync(await overtuneClient.checkForUpdates(force)),
    downloadUpdate: async () => sync(await overtuneClient.downloadUpdate()),
    installStagedUpdate: async () => overtuneClient.installStagedUpdate(),
  };
}
