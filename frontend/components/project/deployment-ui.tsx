"use client";

import { useEffect, useRef, useState } from "react";
import { CheckIcon, CloseIcon, RocketIcon } from "@/components/brand/icons";
import { relativeDate } from "@/components/dashboard/repository-card";
import {
  isActiveDeployment,
  type Deployment,
  type DeploymentLog,
} from "@/lib/deployments";
import type { ProjectDeployments } from "@/components/project/use-project-deployments";

const STATUS_LABELS: Record<string, string> = {
  queued: "Queued",
  building: "Building",
  starting: "Starting",
  health_checking: "Health checking",
  live: "Live",
  failed: "Failed",
  cancelled: "Cancelled",
};

export function deploymentStatusLabel(status: string) {
  return STATUS_LABELS[status] ?? status.replaceAll("_", " ");
}

function triggerLabel(trigger: string) {
  if (trigger === "manual") return "Manual";
  if (trigger === "git_push") return "Git push";
  if (trigger === "rollback") return "Rollback";
  return trigger.replaceAll("_", " ");
}

export function formatDeploymentDate(value?: string | null) {
  if (!value) return null;
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat("en", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}

export function deploymentDuration(deployment: Deployment) {
  if (!deployment.finished_at) return null;
  const start = new Date(
    deployment.started_at ?? deployment.queued_at ?? deployment.created_at,
  ).getTime();
  const end = new Date(deployment.finished_at).getTime();
  if (Number.isNaN(start) || Number.isNaN(end) || end < start) return null;
  const seconds = Math.round((end - start) / 1000);
  if (seconds < 60) return `${seconds}s`;
  const minutes = Math.floor(seconds / 60);
  const rest = seconds % 60;
  if (minutes < 60) return rest > 0 ? `${minutes}m ${rest}s` : `${minutes}m`;
  const hours = Math.floor(minutes / 60);
  return `${hours}h ${minutes % 60}m`;
}

export function DeploymentStatusBadge({
  deployment,
}: {
  deployment: Deployment;
}) {
  const active = isActiveDeployment(deployment);
  const tone =
    deployment.status === "live"
      ? "is-live"
      : deployment.status === "failed" || deployment.status === "cancelled"
        ? "is-failed"
        : active
          ? "is-active"
          : "";
  return (
    <span className={`dash-deploy-badge ${tone}`}>
      <span
        className={`dash-dot ${deployment.status === "live" ? "is-on" : ""} ${active ? "is-pulsing" : ""}`}
        aria-hidden="true"
      />
      {deploymentStatusLabel(deployment.status)}
    </span>
  );
}

export function DeployButton({
  state,
  label = "Deploy",
}: {
  state: ProjectDeployments;
  label?: string;
}) {
  const { active, deploying, deploy, loading } = state;
  const disabled = deploying || active !== null || loading;
  const text = deploying
    ? "Starting deployment…"
    : active
      ? `${deploymentStatusLabel(active.status)}…`
      : label;
  return (
    <button
      type="button"
      className="dash-button dash-button-primary"
      disabled={disabled}
      title={
        active
          ? "A deployment is already in progress for this app"
          : "Deploy the latest commit on the configured branch"
      }
      onClick={() => void deploy()}
    >
      <RocketIcon className="h-3.5 w-3.5" />
      {text}
    </button>
  );
}

export function DeployErrorBanner({ state }: { state: ProjectDeployments }) {
  if (!state.deployError) return null;
  return (
    <div className="dash-deploy-error" role="alert">
      <p>{state.deployError}</p>
      <button
        type="button"
        className="dash-icon-button"
        aria-label="Dismiss deployment error"
        onClick={state.clearDeployError}
      >
        <CloseIcon className="h-3.5 w-3.5" />
      </button>
    </div>
  );
}

const STEPS = [
  { status: "queued", label: "Queued" },
  { status: "building", label: "Building" },
  { status: "starting", label: "Starting" },
  { status: "health_checking", label: "Health check" },
  { status: "live", label: "Live" },
] as const;

export function DeploymentStepper({
  deployment,
}: {
  deployment: Deployment;
}) {
  const failed =
    deployment.status === "failed" || deployment.status === "cancelled";
  const currentIndex = STEPS.findIndex(
    (step) => step.status === deployment.status,
  );
  // For a failed deployment we only know for certain it got past the queue
  // once started_at is set; do not claim steps we cannot prove.
  const doneThrough = failed
    ? deployment.started_at
      ? 0
      : -1
    : currentIndex - 1;

  return (
    <ol
      className="dash-deploy-steps"
      aria-label={`Deployment status: ${deploymentStatusLabel(deployment.status)}`}
    >
      {STEPS.map((step, index) => {
        const isLast = index === STEPS.length - 1;
        const state =
          failed && isLast
            ? "is-failed"
            : index <= doneThrough || deployment.status === "live"
              ? "is-done"
              : index === currentIndex
                ? "is-current"
                : "is-todo";
        const label =
          failed && isLast
            ? deploymentStatusLabel(deployment.status)
            : step.label;
        return (
          <li key={step.status} className={`dash-deploy-step ${state}`}>
            <span className="dash-deploy-step-mark" aria-hidden="true">
              {state === "is-done" ? (
                <CheckIcon className="h-3 w-3" />
              ) : state === "is-failed" ? (
                <CloseIcon className="h-3 w-3" />
              ) : (
                <span className="dash-dot" />
              )}
            </span>
            <span>{label}</span>
          </li>
        );
      })}
    </ol>
  );
}

export function DeploymentDetail({
  deployment,
}: {
  deployment: Deployment;
}) {
  const duration = deploymentDuration(deployment);
  const queued = formatDeploymentDate(
    deployment.queued_at ?? deployment.created_at,
  );
  const finished = formatDeploymentDate(deployment.finished_at);
  return (
    <div className="dash-deploy-detail">
      <div className="dash-deploy-detail-head">
        <DeploymentStatusBadge deployment={deployment} />
        <span className="dash-mono" title={deployment.id}>
          {deployment.id.slice(0, 8)}
        </span>
        <span>
          {triggerLabel(deployment.trigger)} deploy
          {queued ? (
            <>
              {" · "}
              <span title={queued}>
                {relativeDate(deployment.queued_at ?? deployment.created_at) ??
                  queued}
              </span>
            </>
          ) : null}
          {duration ? <> · took {duration}</> : null}
          {finished && !duration ? <> · finished {finished}</> : null}
        </span>
      </div>
      <DeploymentStepper deployment={deployment} />
      <dl className="dash-deploy-meta">
        <div>
          <dt>Branch</dt>
          <dd className="dash-mono">{deployment.git_branch || "—"}</dd>
        </div>
        <div>
          <dt>Commit</dt>
          <dd className="dash-mono" title={deployment.git_commit ?? undefined}>
            {deployment.git_commit
              ? deployment.git_commit.slice(0, 7)
              : "Resolved when the build starts"}
          </dd>
        </div>
        <div>
          <dt>Queued</dt>
          <dd>{queued ?? "—"}</dd>
        </div>
        <div>
          <dt>Finished</dt>
          <dd>{finished ?? (isActiveDeployment(deployment) ? "In progress" : "—")}</dd>
        </div>
      </dl>
      {deployment.status === "failed" || deployment.status === "cancelled" ? (
        <p className="dash-deploy-failure" role="alert">
          {deployment.error_message ??
            "This deployment did not finish. The logs below show where it stopped."}
          {deployment.error_code ? (
            <span className="dash-mono"> ({deployment.error_code})</span>
          ) : null}
        </p>
      ) : null}
      {deployment.status === "live" ? (
        <p className="dash-deploy-live-note">
          <span className="dash-dot is-on" aria-hidden="true" />
          This deployment passed its health check and is live.
        </p>
      ) : null}
    </div>
  );
}

export function DeploymentHistory({
  state,
}: {
  state: ProjectDeployments;
}) {
  if (state.deployments.length === 0) return null;
  return (
    <ul className="dash-deploy-list">
      {state.deployments.map((deployment) => {
        const duration = deploymentDuration(deployment);
        const when = deployment.queued_at ?? deployment.created_at;
        const selected = deployment.id === state.selectedId;
        return (
          <li key={deployment.id}>
            <button
              type="button"
              className={`dash-deploy-row ${selected ? "is-selected" : ""}`}
              aria-pressed={selected}
              onClick={() => state.select(deployment.id)}
            >
              <DeploymentStatusBadge deployment={deployment} />
              <span className="dash-deploy-row-source">
                <span className="dash-mono">{deployment.git_branch}</span>
                {deployment.git_commit ? (
                  <span className="dash-mono dash-deploy-row-commit">
                    {deployment.git_commit.slice(0, 7)}
                  </span>
                ) : null}
                <span>{triggerLabel(deployment.trigger)}</span>
              </span>
              <span
                className="dash-deploy-row-time"
                title={formatDeploymentDate(when) ?? undefined}
              >
                {relativeDate(when) ?? formatDeploymentDate(when) ?? ""}
                {duration ? <span> · {duration}</span> : null}
              </span>
            </button>
          </li>
        );
      })}
    </ul>
  );
}

function logTime(value?: string | null) {
  if (!value) return null;
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return null;
  return new Intl.DateTimeFormat("en", {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hour12: false,
  }).format(date);
}

export function DeploymentLogs({
  deployment,
  logs,
  logsLoading,
  logsError,
}: {
  deployment: Deployment | null;
  logs: DeploymentLog[];
  logsLoading: boolean;
  logsError: string | null;
}) {
  const scrollRef = useRef<HTMLDivElement>(null);
  const stickRef = useRef(true);
  const [stuck, setStuck] = useState(true);
  const [copied, setCopied] = useState(false);

  // Follow new lines only while the reader is already at the bottom;
  // scrolling up pauses auto-scroll until they return or jump back.
  useEffect(() => {
    const node = scrollRef.current;
    if (node && stickRef.current) {
      node.scrollTop = node.scrollHeight;
    }
  }, [logs.length, deployment?.id]);

  const [prevDeploymentId, setPrevDeploymentId] = useState(deployment?.id);
  if (prevDeploymentId !== deployment?.id) {
    setPrevDeploymentId(deployment?.id);
    setStuck(true);
    setCopied(false);
  }
  useEffect(() => {
    stickRef.current = true;
  }, [deployment?.id]);

  const onScroll = () => {
    const node = scrollRef.current;
    if (!node) return;
    const atBottom =
      node.scrollHeight - node.scrollTop - node.clientHeight < 48;
    stickRef.current = atBottom;
    setStuck(atBottom);
  };

  const jumpToLatest = () => {
    const node = scrollRef.current;
    if (!node) return;
    stickRef.current = true;
    setStuck(true);
    node.scrollTop = node.scrollHeight;
  };

  const copyLogs = async () => {
    try {
      await navigator.clipboard.writeText(
        logs.map((log) => log.message).join("\n"),
      );
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      setCopied(false);
    }
  };

  const active = deployment ? isActiveDeployment(deployment) : false;

  return (
    <section className="dash-panel dash-log-panel" aria-label="Deployment logs">
      <div className="dash-panel-head">
        <div>
          <p className="dash-kicker">Logs</p>
          <h3 className="dash-panel-title">
            {deployment
              ? `${deploymentStatusLabel(deployment.status)} deployment`
              : "No deployment selected"}
          </h3>
        </div>
        <div className="dash-log-actions">
          {active ? (
            <span className="dash-badge">
              <span className="dash-dot is-on is-pulsing" aria-hidden="true" />
              Streaming
            </span>
          ) : null}
          <button
            type="button"
            className="dash-button dash-button-ghost"
            disabled={logs.length === 0}
            onClick={() => void copyLogs()}
          >
            {copied ? "Copied" : "Copy logs"}
          </button>
        </div>
      </div>
      <div className="dash-log-wrap">
        <div
          ref={scrollRef}
          className="dash-log-view"
          onScroll={onScroll}
          tabIndex={0}
          aria-label="Log output"
        >
          {logs.length === 0 ? (
            <p className="dash-log-empty-line">
              {logsError
                ? logsError
                : logsLoading
                  ? "Loading logs…"
                  : active
                    ? "Waiting for logs…"
                    : deployment
                      ? "No logs were recorded for this deployment."
                      : "Deploy this app and its build and runtime logs will appear here."}
            </p>
          ) : (
            logs.map((log) => {
              const time = logTime(log.created_at);
              return (
                <p
                  key={log.seq}
                  className={`dash-log-line is-${log.stream} phase-${log.phase}`}
                >
                  {time ? <span className="dash-log-time">{time}</span> : null}
                  <span className="dash-log-phase">{log.phase}</span>
                  <span className="dash-log-message">{log.message}</span>
                </p>
              );
            })
          )}
        </div>
        {!stuck && logs.length > 0 ? (
          <button
            type="button"
            className="dash-button dash-log-jump"
            onClick={jumpToLatest}
          >
            Jump to latest
          </button>
        ) : null}
      </div>
    </section>
  );
}
