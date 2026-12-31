"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  createDeployment,
  DeploymentApiError,
  fetchDeploymentLogs,
  fetchDeployments,
  isActiveDeployment,
  type Deployment,
  type DeploymentLog,
} from "@/lib/deployments";

const POLL_INTERVAL_MS = 2000;

export type ProjectDeployments = {
  /** Newest first, exactly as the API returns them. */
  deployments: Deployment[];
  latest: Deployment | null;
  active: Deployment | null;
  selected: Deployment | null;
  selectedId: string | null;
  select: (deploymentId: string) => void;
  logs: DeploymentLog[];
  logsLoading: boolean;
  logsError: string | null;
  loading: boolean;
  loadError: string | null;
  deploying: boolean;
  deployError: string | null;
  clearDeployError: () => void;
  deploy: () => Promise<void>;
  retry: () => void;
};

function isAbort(error: unknown) {
  return error instanceof DOMException && error.name === "AbortError";
}

function isSignedOut(error: unknown) {
  return error instanceof DeploymentApiError && error.status === 401;
}

/**
 * Owns deployment state for one project page: the history list, the selected
 * deployment, its logs, and the deploy action.
 *
 * Polling: while any deployment is active (queued/building/starting/
 * health_checking) the list is refetched every ~2s and logs for the selected
 * deployment are appended incrementally with after_seq. Once everything is
 * terminal, one final logs fetch runs and polling stops. Intervals/timeouts
 * and in-flight requests are cleaned up on unmount or app change.
 */
export function useProjectDeployments(
  appId: string,
  onSignedOut: () => void,
): ProjectDeployments {
  const [deployments, setDeployments] = useState<Deployment[]>([]);
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [logsState, setLogsState] = useState<{
    owner: string | null;
    entries: DeploymentLog[];
  }>({ owner: null, entries: [] });
  const [logsErrorState, setLogsErrorState] = useState<{
    owner: string | null;
    message: string;
  } | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [deploying, setDeploying] = useState(false);
  const [polling, setPolling] = useState(false);
  const [deployError, setDeployError] = useState<string | null>(null);
  const [attempt, setAttempt] = useState(0);

  // Refs mirror state for the polling loop so ticks never read stale values.
  const deploymentsRef = useRef<Deployment[]>([]);
  const selectedIdRef = useRef<string | null>(null);
  const logsForRef = useRef<string | null>(null);
  const lastSeqRef = useRef(0);
  const finalLogsForRef = useRef<string | null>(null);
  const onSignedOutRef = useRef(onSignedOut);
  useEffect(() => {
    onSignedOutRef.current = onSignedOut;
  }, [onSignedOut]);

  const applyDeployments = useCallback((next: Deployment[]) => {
    deploymentsRef.current = next;
    setDeployments(next);
    // Default the selection to the newest deployment; keep a user selection
    // while it still exists.
    const current = selectedIdRef.current;
    if (!current || !next.some((deployment) => deployment.id === current)) {
      const fallback = next[0]?.id ?? null;
      selectedIdRef.current = fallback;
      setSelectedId(fallback);
    }
  }, []);

  const select = useCallback((deploymentId: string) => {
    selectedIdRef.current = deploymentId;
    setSelectedId(deploymentId);
  }, []);

  // Reset everything when the project changes (render-phase adjustment;
  // refs are overwritten by the refetch and keyed by app where it matters).
  const [prevAppId, setPrevAppId] = useState(appId);
  if (prevAppId !== appId) {
    setPrevAppId(appId);
    setDeployments([]);
    setSelectedId(null);
    setLogsState({ owner: null, entries: [] });
    setLogsErrorState(null);
    setLoadError(null);
    setDeployError(null);
    setLoading(true);
    setPolling(false);
  }

  // Initial load (and manual retry).
  useEffect(() => {
    const controller = new AbortController();
    fetchDeployments(appId, controller.signal)
      .then((next) => {
        applyDeployments(next);
        setLoadError(null);
      })
      .catch((error: unknown) => {
        if (isAbort(error)) return;
        if (isSignedOut(error)) {
          onSignedOutRef.current();
          return;
        }
        setLoadError(
          error instanceof Error
            ? error.message
            : "Could not load deployments.",
        );
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });
    return () => controller.abort();
  }, [appId, attempt, applyDeployments]);

  // Logs for the selected deployment: full fetch on selection change.
  // Visible logs/loading/error are derived from the owner key, so switching
  // selection never shows another deployment's lines.
  const logsKey = selectedId ? `${appId}:${selectedId}` : null;
  useEffect(() => {
    if (!selectedId || !logsKey) return;
    if (logsForRef.current === logsKey) return;
    const controller = new AbortController();
    logsForRef.current = logsKey;
    lastSeqRef.current = 0;
    finalLogsForRef.current = null;
    fetchDeploymentLogs(appId, selectedId, 0, controller.signal)
      .then((next) => {
        if (logsForRef.current !== logsKey) return;
        setLogsState({ owner: logsKey, entries: next });
        setLogsErrorState(null);
        lastSeqRef.current = next.at(-1)?.seq ?? 0;
        const deployment = deploymentsRef.current.find(
          (item) => item.id === selectedId,
        );
        if (deployment && !isActiveDeployment(deployment)) {
          finalLogsForRef.current = logsKey;
        }
      })
      .catch((error: unknown) => {
        if (isAbort(error)) return;
        if (isSignedOut(error)) {
          onSignedOutRef.current();
          return;
        }
        if (logsForRef.current === logsKey) {
          setLogsErrorState({
            owner: logsKey,
            message:
              error instanceof Error ? error.message : "Could not load logs.",
          });
        }
      });
    return () => controller.abort();
  }, [appId, selectedId, logsKey]);

  const hasActive = deployments.some(isActiveDeployment);
  const selected = useMemo(
    () =>
      deployments.find((deployment) => deployment.id === selectedId) ?? null,
    [deployments, selectedId],
  );

  // Poll while a deployment is active. The loop is self-scheduling and reads
  // refs, so state updates from a tick never cancel the tick in flight. It
  // stops after the deployment settles plus one final pass, so trailing log
  // lines written around the terminal status flip are not missed.
  if (hasActive && !polling) setPolling(true);

  useEffect(() => {
    if (!polling) return;
    let cancelled = false;
    let timer: number | undefined;
    let finalPassDone = false;
    const controller = new AbortController();

    const tick = async () => {
      let keepGoing = true;
      try {
        const next = await fetchDeployments(appId, controller.signal);
        if (cancelled) return;
        applyDeployments(next);

        const currentSelectedId = selectedIdRef.current;
        const currentLogsKey = currentSelectedId
          ? `${appId}:${currentSelectedId}`
          : null;
        if (currentSelectedId && logsForRef.current === currentLogsKey) {
          const fresh = await fetchDeploymentLogs(
            appId,
            currentSelectedId,
            lastSeqRef.current,
            controller.signal,
          );
          if (cancelled || logsForRef.current !== currentLogsKey) return;
          if (fresh.length > 0) {
            setLogsState((previous) => {
              if (previous.owner !== currentLogsKey) return previous;
              const known = new Set(previous.entries.map((log) => log.seq));
              const additions = fresh.filter((log) => !known.has(log.seq));
              return additions.length > 0
                ? {
                    owner: currentLogsKey,
                    entries: [...previous.entries, ...additions].sort(
                      (a, b) => a.seq - b.seq,
                    ),
                  }
                : previous;
            });
            lastSeqRef.current = Math.max(
              lastSeqRef.current,
              fresh.at(-1)?.seq ?? 0,
            );
          }
          setLogsErrorState(null);
          const current = next.find(
            (deployment) => deployment.id === currentSelectedId,
          );
          if (current && !isActiveDeployment(current)) {
            finalLogsForRef.current = currentLogsKey;
          }
        }

        if (!next.some(isActiveDeployment)) {
          if (finalPassDone) keepGoing = false;
          else finalPassDone = true;
        }
      } catch (error: unknown) {
        if (cancelled || isAbort(error)) return;
        if (isSignedOut(error)) {
          onSignedOutRef.current();
          keepGoing = false;
        } else if (logsForRef.current && lastSeqRef.current === 0) {
          // Transient poll failures keep the last known state on screen and
          // retry on the next tick; only surface an error if we have no logs.
          setLogsErrorState({
            owner: logsForRef.current,
            message:
              error instanceof Error ? error.message : "Could not load logs.",
          });
        }
      }
      if (cancelled) return;
      if (keepGoing) {
        timer = window.setTimeout(() => void tick(), POLL_INTERVAL_MS);
      } else {
        setPolling(false);
      }
    };

    timer = window.setTimeout(() => void tick(), POLL_INTERVAL_MS);
    return () => {
      cancelled = true;
      if (timer !== undefined) window.clearTimeout(timer);
      controller.abort();
    };
  }, [appId, applyDeployments, polling]);

  const deploy = useCallback(async () => {
    if (deploying) return;
    setDeploying(true);
    setDeployError(null);
    try {
      const deployment = await createDeployment(appId);
      const rest = deploymentsRef.current.filter(
        (item) => item.id !== deployment.id,
      );
      // Force a fresh logs fetch for the new deployment.
      logsForRef.current = null;
      lastSeqRef.current = 0;
      finalLogsForRef.current = null;
      selectedIdRef.current = deployment.id;
      setSelectedId(deployment.id);
      applyDeployments([deployment, ...rest]);
      setLoadError(null);
    } catch (error: unknown) {
      if (isSignedOut(error)) {
        onSignedOutRef.current();
        return;
      }
      setDeployError(
        error instanceof Error
          ? error.message
          : "Could not start the deployment. Try again.",
      );
      // On conflict (or any failure) refresh the list so the deployment that
      // is actually running becomes visible and selected.
      try {
        const next = await fetchDeployments(appId);
        applyDeployments(next);
        setLoadError(null);
      } catch (refreshError: unknown) {
        if (isSignedOut(refreshError)) onSignedOutRef.current();
      }
    } finally {
      setDeploying(false);
    }
  }, [appId, applyDeployments, deploying]);

  const retry = useCallback(() => {
    setLoading(true);
    setLoadError(null);
    setAttempt((value) => value + 1);
  }, []);

  const clearDeployError = useCallback(() => setDeployError(null), []);

  const logs = logsState.owner === logsKey ? logsState.entries : [];
  const logsError =
    logsErrorState && logsErrorState.owner === logsKey
      ? logsErrorState.message
      : null;
  const logsLoading =
    logsKey !== null && logsState.owner !== logsKey && logsError === null;

  return {
    deployments,
    latest: deployments[0] ?? null,
    active: deployments.find(isActiveDeployment) ?? null,
    selected,
    selectedId,
    select,
    logs,
    logsLoading,
    logsError,
    loading,
    loadError,
    deploying,
    deployError,
    clearDeployError,
    deploy,
    retry,
  };
}
