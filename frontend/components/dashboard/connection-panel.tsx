import { ArrowIcon, CheckIcon, GithubIcon, LockIcon } from "@/components/brand/icons";
import type { RepositoriesState } from "@/components/dashboard/repositories-panel";
import type { GitHubInstallation } from "@/lib/dashboard";
import { site } from "@/lib/site";

function connectedDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return null;
  return new Intl.DateTimeFormat("en", { day: "numeric", month: "short", year: "numeric" }).format(date);
}

export function ConnectionPanel({ installations, repositories }: { installations: GitHubInstallation[]; repositories: RepositoriesState }) {
  const connected = installations.length > 0;
  const repoCount = repositories.status === "ready" ? repositories.repos.length : null;
  return (
    <section aria-labelledby="github-connection-title">
      <div className="dash-page-head">
        <div>
          <h1 id="github-connection-title">GitHub connection</h1>
          <p>Jumpr can access only the repositories you selected on GitHub.</p>
        </div>
        <a href={site.githubInstallUrl} className="dash-button dash-button-primary">
          <GithubIcon className="h-4 w-4" />{connected ? "Manage access" : "Connect GitHub"}<ArrowIcon className="h-3.5 w-3.5" />
        </a>
      </div>

      <div className="dash-overview-grid dash-connection-grid">
        <div className="dash-panel">
          <div className="dash-panel-head">
            <span className="dash-status"><span className={`dash-dot ${connected ? "is-on" : ""}`} />{connected ? "Connected" : "Not connected"}</span>
            <span className="dash-muted">{connected ? `${installations.length} account${installations.length === 1 ? "" : "s"}` : "No account linked"}</span>
          </div>
          {connected ? (
            <ul className="dash-account-list">
              {installations.map((installation) => {
                const date = connectedDate(installation.created_at);
                const count = repositories.status === "ready"
                  ? repositories.repos.filter((repo) => repo.github_installation_id === installation.id).length
                  : null;
                return (
                  <li key={installation.id}>
                    <span className="dash-account-icon"><CheckIcon className="h-3.5 w-3.5" /></span>
                    <span className="dash-account-copy">
                      <strong>@{installation.account_login}</strong>
                      <small>{installation.account_type}{date ? ` · connected ${date}` : ""}{count !== null ? ` · ${count} repositor${count === 1 ? "y" : "ies"} accessible` : ""}</small>
                    </span>
                    <span className="dash-badge">Selected repos only</span>
                  </li>
                );
              })}
            </ul>
          ) : (
            <div className="dash-panel-body">
              <p>GitHub will ask which repositories Jumpr may access. Pick only the ones you want to deploy.</p>
              <p className="dash-note"><LockIcon className="h-4 w-4" />Personal accounts work now. Organization installs are coming next.</p>
            </div>
          )}
        </div>

        <aside className="dash-panel" aria-label="Access summary">
          <div className="dash-panel-head"><h2 className="dash-rail-title">Access summary</h2></div>
          <dl className="dash-rail-rows">
            <div><dt>Status</dt><dd>{connected ? "Connected" : "Not connected"}</dd></div>
            <div><dt>Scope</dt><dd>Selected repositories only</dd></div>
            <div><dt>Repositories</dt><dd>{repoCount !== null ? `${repoCount} accessible` : repositories.status === "error" ? "Unavailable" : connected ? "Loading…" : "None yet"}</dd></div>
            <div><dt>Tokens</dt><dd>Short-lived, backend only</dd></div>
          </dl>
          <div className="dash-rail-actions">
            <a href={site.githubInstallUrl} className="dash-button">{connected ? "Change selected repos" : "Connect GitHub"}</a>
          </div>
        </aside>
      </div>
    </section>
  );
}
