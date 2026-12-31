import { GithubIcon, LockIcon, LogsIcon, RocketIcon } from "@/components/brand/icons";
import { relativeDate } from "@/components/dashboard/repository-card";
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

export function ProjectOverview({ app }: { app: JumprApp }) {
  const created = relativeDate(app.created_at);
  const updated = relativeDate(app.updated_at);
  const live = app.status === "live";
  return (
    <div className="dash-project-grid">
      <div className="dash-project-main">
        <section className="dash-panel" aria-labelledby="production-title">
          <div className="dash-panel-head">
            <div>
              <p className="dash-kicker">Production</p>
              <h2 id="production-title" className="dash-panel-title">Production deployment</h2>
            </div>
            <span className="dash-status"><span className={`dash-dot ${live ? "is-on" : ""}`} />{live ? "Live" : "Not deployed"}</span>
          </div>
          <div className="dash-production-body">
            <span className="dash-empty-icon dash-empty-icon-large"><RocketIcon className="h-6 w-6" /></span>
            <div>
              <h3>{live ? "This app is live" : "No production deployment yet"}</h3>
              <p>
                {live
                  ? "Jumpr reports this app as live. Deployment details will appear here when the deploy loop is connected."
                  : "The app is created and idle. Once the deploy engine is connected, the first deployment, its logs, and its live address will appear here."}
              </p>
            </div>
            <button type="button" disabled className="dash-button dash-button-primary dash-button-disabled-primary" title="Deploy engine is the next backend piece">
              <LockIcon className="h-3.5 w-3.5" />Deploy — coming next
            </button>
          </div>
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
          <p className="dash-kicker">Next step</p>
          <h2>Connect the deploy loop</h2>
          <p>Clone, build, start, health-check, then flip this app live. Nothing here is faked before that exists.</p>
          <a href="#deployments" className="dash-button">Open deployments</a>
        </section>
      </aside>
    </div>
  );
}

export function ProjectDeployments({ app }: { app: JumprApp }) {
  return (
    <section aria-labelledby="deployments-title">
      <div className="dash-section-head dash-section-head-first">
        <div>
          <h2 id="deployments-title">Deployments</h2>
          <p>Every deploy attempt for {app.name} will be listed here with its status and logs.</p>
        </div>
        <button type="button" disabled className="dash-button dash-button-primary dash-button-disabled-primary" title="Deploy engine is the next backend piece">
          <LockIcon className="h-3.5 w-3.5" />Deploy — coming next
        </button>
      </div>
      <div className="dash-panel dash-project-empty">
        <span className="dash-empty-icon dash-empty-icon-large"><RocketIcon className="h-6 w-6" /></span>
        <h2>No deployments yet</h2>
        <p>Source is ready: <span className="dash-mono">{app.github_full_name ?? app.slug}</span> on <span className="dash-mono">{app.git_branch}</span>. The first real deployment will appear here after the backend deploy loop is hooked up.</p>
        <ol className="dash-steps">
          <li><span>1</span>Clone the selected repository</li>
          <li><span>2</span>Build and capture logs</li>
          <li><span>3</span>Start, health-check, then go live</li>
        </ol>
      </div>
    </section>
  );
}

export function ProjectLogs({ app }: { app: JumprApp }) {
  return (
    <section aria-labelledby="logs-title">
      <div className="dash-section-head dash-section-head-first">
        <div>
          <h2 id="logs-title">Logs</h2>
          <p>Build and runtime logs for {app.name} will stream here during a deployment.</p>
        </div>
        <span className="dash-badge"><LockIcon className="h-3 w-3" />Waiting on deploy loop</span>
      </div>
      <div className="dash-panel dash-log-empty">
        <span className="dash-empty-icon"><LogsIcon className="h-5 w-5" /></span>
        <div>
          <h2>No logs yet</h2>
          <p>No deployment has run, so there is nothing honest to show. Logs will not be invented here.</p>
        </div>
      </div>
    </section>
  );
}

export function ProjectSettings({ app }: { app: JumprApp }) {
  return (
    <section aria-labelledby="settings-title" className="dash-settings-stack">
      <div className="dash-section-head dash-section-head-first">
        <div>
          <h2 id="settings-title">Settings</h2>
          <p>Current saved configuration for this app. Editing arrives with the deploy loop.</p>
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
