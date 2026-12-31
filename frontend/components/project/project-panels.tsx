"use client";

import { GithubIcon, LockIcon, LogsIcon, RocketIcon } from "@/components/brand/icons";
import { relativeDate } from "@/components/dashboard/repository-card";
import {
  DeployButton,
  DeployErrorBanner,
  DeploymentDetail,
  DeploymentHistory,
  DeploymentLogs,
  DeploymentStatusBadge,
  deploymentStatusLabel,
  formatDeploymentDate,
} from "@/components/project/deployment-ui";
import type { ProjectDeployments } from "@/components/project/use-project-deployments";
import { isActiveDeployment, type Deployment } from "@/lib/deployments";
import type { JumprApp } from "@/lib/dashboard";

export type ProjectTab = "overview" | "deployments" | "logs" | "settings";

function formatDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat("en", { dateStyle: "medium", timeStyle: "short" }).format(date);
}

function ConfigRows({ app }: { app: JumprApp }) {
  const rows: [string, string][] = [
    ["Repository", app.github_full_name ?? "GitHub repository"],
    ["Branch", app.git_branch],
    ["Root directory", app.root_dir],
    ["Build command", app.build_command],
    ["Start command", app.start_command],
    ["Health check", app.health_path],
  ];
  return (
    <dl className="dash-config-rows">
      {rows.map(([label, value]) => (
        <div key={label}><dt>{label}</dt><dd className="dash-mono" title={value}>{value}</dd></div>
      ))}
    </dl>
  );
}

function DeploymentsLoading() {
  return (
    <div aria-label="Loading deployments" className="dash-stack">
      <div className="dashboard-skeleton dash-skeleton-strip" />
      <div className="dashboard-skeleton dash-skeleton-list" />
    </div>
  );
}

function DeploymentsLoadError({ state }: { state: ProjectDeployments }) {
  return (
    <div className="dash-panel dash-project-empty">
      <h2>Could not load deployments</h2>
      <p>{state.loadError}</p>
      <button type="button" className="dash-button" onClick={state.retry}>
        Try again
      </button>
    </div>
  );
}

function productionCopy(app: JumprApp, latest: Deployment | null) {
  if (!latest) {
    return {
      heading: "No production deployment yet",
      body: `Deploy ${app.github_full_name ?? app.slug} from ${app.git_branch} and Jumpr will clone, build, start, and health-check it. Logs stream here while it runs.`,
    };
  }
  if (isActiveDeployment(latest)) {
    return {
      heading: `Deployment ${deploymentStatusLabel(latest.status).toLowerCase()}`,
      body: "This deployment is in progress. Open the Deployments tab to follow each step and watch the logs as they come in.",
    };
  }
  if (latest.status === "live") {
    return {
      heading: "This app is live",
      body: `The latest deployment passed its health check${latest.git_commit ? ` on commit ${latest.git_commit.slice(0, 7)}` : ""}. Deploy again any time to ship the newest code on ${latest.git_branch}.`,
    };
  }
  return {
    heading: "The last deployment did not go live",
    body:
      latest.error_message ??
      "It stopped before passing the health check. Check the logs, fix the problem, and deploy again.",
  };
}

export function ProjectOverview({
  app,
  deployments,
  onOpenDeployments,
}: {
  app: JumprApp;
  deployments: ProjectDeployments;
  onOpenDeployments: () => void;
}) {
  const created = relativeDate(app.created_at);
  const updated = relativeDate(app.updated_at);
  const latest = deployments.latest;
  const live = latest?.status === "live" || app.status === "live";
  const copy = productionCopy(app, latest);
  return (
    <div className="dash-project-grid">
      <div className="dash-project-main">
        <DeployErrorBanner state={deployments} />
        <section className="dash-panel" aria-labelledby="production-title">
          <div className="dash-panel-head">
            <div>
              <p className="dash-kicker">Production</p>
              <h2 id="production-title" className="dash-panel-title">Production deployment</h2>
            </div>
            {latest ? (
              <DeploymentStatusBadge deployment={latest} />
            ) : (
              <span className="dash-status"><span className={`dash-dot ${live ? "is-on" : ""}`} />{live ? "Live" : "Not deployed"}</span>
            )}
          </div>
          {deployments.loading ? (
            <div className="dash-panel-body">
              <p>Checking for deployments…</p>
            </div>
          ) : deployments.loadError ? (
            <div className="dash-panel-body">
              <p>{deployments.loadError}</p>
              <div>
                <button type="button" className="dash-button" onClick={deployments.retry}>
                  Try again
                </button>
              </div>
            </div>
          ) : (
            <div className="dash-production-body">
              <span className="dash-empty-icon dash-empty-icon-large"><RocketIcon className="h-6 w-6" /></span>
              <div>
                <h3>{copy.heading}</h3>
                <p>{copy.body}</p>
              </div>
              <div className="dash-production-actions">
                <DeployButton
                  state={deployments}
                  label={latest ? "Deploy again" : "Deploy"}
                />
                {latest ? (
                  <button type="button" className="dash-button" onClick={onOpenDeployments}>
                    View deployment
                  </button>
                ) : null}
              </div>
            </div>
          )}
        </section>

        <section className="dash-panel" aria-labelledby="source-title">
          <div className="dash-panel-head">
            <div>
              <p className="dash-kicker">Source</p>
              <h2 id="source-title" className="dash-panel-title">Repository and build</h2>
            </div>
            {app.github_full_name ? (
              <a href={`https://github.com/${app.github_full_name}`} target="_blank" rel="noreferrer" className="dash-button">
                <GithubIcon className="h-3.5 w-3.5" />Open on GitHub
              </a>
            ) : null}
          </div>
          <ConfigRows app={app} />
        </section>
      </div>

      <aside className="dash-project-rail" aria-label="Project details">
        <section className="dash-panel">
          <div className="dash-panel-head"><h2 className="dash-rail-title">Project</h2><span className="dash-badge">{app.status}</span></div>
          <dl className="dash-rail-rows">
            <div><dt>Slug</dt><dd className="dash-mono">{app.slug}</dd></div>
            <div><dt>Branch</dt><dd className="dash-mono">{app.git_branch}</dd></div>
            <div><dt>Created</dt><dd title={formatDate(app.created_at)}>{created ?? formatDate(app.created_at)}</dd></div>
            <div><dt>Updated</dt><dd title={formatDate(app.updated_at)}>{updated ?? formatDate(app.updated_at)}</dd></div>
          </dl>
        </section>
        <section className="dash-panel dash-next-card">
          <p className="dash-kicker">{latest ? "Latest deployment" : "Next step"}</p>
          <h2>
            {latest
              ? deploymentStatusLabel(latest.status)
              : "Ship the first deployment"}
          </h2>
          <p>
            {latest
              ? `${latest.git_branch}${latest.git_commit ? ` · ${latest.git_commit.slice(0, 7)}` : ""} · ${formatDeploymentDate(latest.queued_at ?? latest.created_at) ?? ""}`
              : "Clone, build, start, health-check, then flip this app live. Nothing here is faked before that runs."}
          </p>
          <button type="button" className="dash-button" onClick={onOpenDeployments}>
            Open deployments
          </button>
        </section>
      </aside>
    </div>
  );
}

export function ProjectDeployments({
  app,
  deployments,
}: {
  app: JumprApp;
  deployments: ProjectDeployments;
}) {
  const selected = deployments.selected;
  return (
    <section aria-labelledby="deployments-title">
      <div className="dash-section-head dash-section-head-first">
        <div>
          <h2 id="deployments-title">Deployments</h2>
          <p>
            Every deploy attempt for {app.name}, newest first. Select one to see
            its status and logs.
          </p>
        </div>
        <DeployButton state={deployments} />
      </div>
      <DeployErrorBanner state={deployments} />
      {deployments.loading ? (
        <DeploymentsLoading />
      ) : deployments.loadError ? (
        <DeploymentsLoadError state={deployments} />
      ) : deployments.deployments.length === 0 ? (
        <div className="dash-panel dash-project-empty">
          <span className="dash-empty-icon dash-empty-icon-large"><RocketIcon className="h-6 w-6" /></span>
          <h2>No deployments yet</h2>
          <p>
            Source is ready: <span className="dash-mono">{app.github_full_name ?? app.slug}</span> on{" "}
            <span className="dash-mono">{app.git_branch}</span>. Hit Deploy and
            the first deployment will show up here with live status and logs.
          </p>
          <ol className="dash-steps">
            <li><span>1</span>Clone the selected repository</li>
            <li><span>2</span>Build and capture logs</li>
            <li><span>3</span>Start, health-check, then go live</li>
          </ol>
          <DeployButton state={deployments} label="Deploy now" />
        </div>
      ) : (
        <div className="dash-deploy-layout">
          <section className="dash-panel" aria-label="Deployment history">
            <div className="dash-panel-head">
              <h3 className="dash-panel-title">History</h3>
              <span className="dash-badge">
                {deployments.deployments.length}{" "}
                {deployments.deployments.length === 1 ? "deployment" : "deployments"}
              </span>
            </div>
            <DeploymentHistory state={deployments} />
          </section>
          <div className="dash-deploy-main">
            {selected ? (
              <section className="dash-panel" aria-label="Selected deployment">
                <div className="dash-panel-head">
                  <div>
                    <p className="dash-kicker">Deployment</p>
                    <h3 className="dash-panel-title">
                      {selected.id === deployments.latest?.id
                        ? "Latest deployment"
                        : "Selected deployment"}
                    </h3>
                  </div>
                  <DeploymentStatusBadge deployment={selected} />
                </div>
                <DeploymentDetail deployment={selected} />
              </section>
            ) : null}
            <DeploymentLogs
              deployment={selected}
              logs={deployments.logs}
              logsLoading={deployments.logsLoading}
              logsError={deployments.logsError}
            />
          </div>
        </div>
      )}
    </section>
  );
}

export function ProjectLogs({
  app,
  deployments,
}: {
  app: JumprApp;
  deployments: ProjectDeployments;
}) {
  const selected = deployments.selected;
  return (
    <section aria-labelledby="logs-title">
      <div className="dash-section-head dash-section-head-first">
        <div>
          <h2 id="logs-title">Logs</h2>
          <p>Build and runtime logs for {app.name}, straight from the deployment that produced them.</p>
        </div>
        {deployments.deployments.length > 0 ? (
          <label className="dash-log-picker">
            <span>Deployment</span>
            <select
              value={deployments.selectedId ?? ""}
              onChange={(event) => deployments.select(event.target.value)}
            >
              {deployments.deployments.map((deployment) => (
                <option key={deployment.id} value={deployment.id}>
                  {deploymentStatusLabel(deployment.status)} · {deployment.git_branch}
                  {deployment.git_commit ? ` · ${deployment.git_commit.slice(0, 7)}` : ""}
                  {" · "}
                  {formatDeploymentDate(deployment.queued_at ?? deployment.created_at) ?? ""}
                </option>
              ))}
            </select>
          </label>
        ) : null}
      </div>
      <DeployErrorBanner state={deployments} />
      {deployments.loading ? (
        <DeploymentsLoading />
      ) : deployments.loadError ? (
        <DeploymentsLoadError state={deployments} />
      ) : deployments.deployments.length === 0 ? (
        <div className="dash-panel dash-log-empty">
          <span className="dash-empty-icon"><LogsIcon className="h-5 w-5" /></span>
          <div>
            <h2>No logs yet</h2>
            <p>No deployment has run, so there is nothing honest to show. Deploy the app and logs will stream here.</p>
          </div>
          <DeployButton state={deployments} label="Deploy now" />
        </div>
      ) : (
        <div className="dash-deploy-main">
          {selected ? (
            <section className="dash-panel" aria-label="Deployment for these logs">
              <DeploymentDetail deployment={selected} />
            </section>
          ) : null}
          <DeploymentLogs
            deployment={selected}
            logs={deployments.logs}
            logsLoading={deployments.logsLoading}
            logsError={deployments.logsError}
          />
        </div>
      )}
    </section>
  );
}

export function ProjectSettings({ app }: { app: JumprApp }) {
  return (
    <section aria-labelledby="settings-title" className="dash-settings-stack">
      <div className="dash-section-head dash-section-head-first">
        <div>
          <h2 id="settings-title">Settings</h2>
          <p>Current saved configuration for this app. Editing is not available yet.</p>
        </div>
        <span className="dash-badge"><LockIcon className="h-3 w-3" />Read-only</span>
      </div>
      <section className="dash-panel" aria-labelledby="general-settings-title">
        <div className="dash-panel-head"><h2 id="general-settings-title" className="dash-panel-title">General</h2></div>
        <dl className="dash-config-rows">
          <div><dt>Name</dt><dd>{app.name}</dd></div>
          <div><dt>Slug</dt><dd className="dash-mono">{app.slug}</dd></div>
          <div><dt>Status</dt><dd>{app.status}</dd></div>
          <div><dt>Created</dt><dd>{formatDate(app.created_at)}</dd></div>
          <div><dt>Updated</dt><dd>{formatDate(app.updated_at)}</dd></div>
        </dl>
      </section>
      <section className="dash-panel" aria-labelledby="build-settings-title">
        <div className="dash-panel-head"><h2 id="build-settings-title" className="dash-panel-title">Build and source</h2></div>
        <ConfigRows app={app} />
      </section>
    </section>
  );
}
