"use client";

import { ArrowIcon, FolderIcon, GithubIcon, PlusIcon, RefreshIcon, SearchIcon } from "@/components/brand/icons";
import type { RepositoriesState } from "@/components/dashboard/repositories-panel";
import { RepositoryCard } from "@/components/dashboard/repository-card";
import type { DashboardUser, GitHubInstallation, GitHubRepository } from "@/lib/dashboard";
import type { AppsState } from "@/components/dashboard/projects-panel";
import { ProjectCard } from "@/components/dashboard/project-card";
import { site } from "@/lib/site";

type Props = {
  user: DashboardUser;
  installations: GitHubInstallation[];
  repositories: RepositoriesState;
  apps: AppsState;
  query: string;
  refreshing: boolean;
  onQueryChange: (query: string) => void;
  onRefresh: () => void;
  onOpenRepositories: () => void;
  onOpenProjects: () => void;
  onOpenGitHub: () => void;
  onImport: (repo: GitHubRepository) => void;
};

export function OverviewPanel({ user, installations, repositories, apps, query, refreshing, onQueryChange, onRefresh, onOpenRepositories, onOpenProjects, onOpenGitHub, onImport }: Props) {
  const connected = installations.length > 0;
  const repos = repositories.status === "ready" ? repositories.repos : [];
  const needle = query.trim().toLowerCase();
  const visible = needle
    ? repos.filter((repo) => [repo.full_name, repo.description ?? "", repo.language ?? ""].join(" ").toLowerCase().includes(needle))
    : repos;
  const recent = visible.slice(0, 6);
  const readyApps = apps.status === "ready" ? apps.apps : [];

  return (
    <section aria-labelledby="overview-title">
      <div className="dash-overview-hero">
        <h1 id="overview-title">{connected ? "What will you deploy?" : "Connect GitHub to get started"}</h1>
        <p>
          Signed in as @{user.github_login}.{" "}
          {connected
            ? "These are the repositories you selected on GitHub. Import one to create an app."
            : "Choose the repositories Jumpr may deploy. Nothing else is shared."}
        </p>
        <form
          className="dash-command"
          role="search"
          onSubmit={(event) => { event.preventDefault(); onOpenRepositories(); }}
        >
          <SearchIcon className="h-4 w-4" />
          <label className="sr-only" htmlFor="dash-command-input">Search your repositories</label>
          <input
            id="dash-command-input"
            value={query}
            onChange={(event) => onQueryChange(event.target.value)}
            type="search"
            placeholder="Search your repositories…"
            autoComplete="off"
          />
          {query ? <button type="button" aria-label="Clear search" onClick={() => onQueryChange("")}>×</button> : null}
          <kbd>⌘K</kbd>
        </form>
        <div className="dash-quick-actions" aria-label="Quick actions">
          <button type="button" onClick={onOpenRepositories} disabled={!connected} className={`dash-pill ${connected ? "" : "is-disabled"}`}>
            <PlusIcon className="h-3.5 w-3.5" />Import from GitHub
          </button>
          <a href={site.githubInstallUrl} className="dash-pill">
            <GithubIcon className="h-3.5 w-3.5" />{connected ? "Manage access" : "Connect GitHub"}
          </a>
          {connected ? (
            <button type="button" onClick={onRefresh} disabled={refreshing} className="dash-pill">
              <RefreshIcon className={`h-3.5 w-3.5 ${refreshing ? "dash-spin" : ""}`} />{refreshing ? "Refreshing" : "Refresh repos"}
            </button>
          ) : null}
          <button type="button" onClick={onOpenProjects} className="dash-pill">
            <FolderIcon className="h-3.5 w-3.5" />View projects
          </button>
        </div>
      </div>

      <div className="dash-overview-grid">
        <div className="dash-overview-main">
          <div className="dash-section-head">
            <div>
              <h2>{needle ? "Matching repositories" : "Recent repositories"}</h2>
              <p>Latest repositories GitHub has given Jumpr access to.</p>
            </div>
            {repos.length ? <button type="button" onClick={onOpenRepositories} className="dash-button">View all</button> : null}
          </div>

          {repositories.status === "loading" || repositories.status === "idle" ? (
            <div aria-label="Loading repositories" className="dash-card-grid">
              <div className="dashboard-skeleton dash-skeleton-card" />
              <div className="dashboard-skeleton dash-skeleton-card" />
              <div className="dashboard-skeleton dash-skeleton-card" />
              <div className="dashboard-skeleton dash-skeleton-card" />
            </div>
          ) : repositories.status === "error" ? (
            <div role="alert" className="dash-empty">
              <h3>Repositories could not be loaded</h3>
              <p>Your GitHub connection is still saved. Open repositories to retry.</p>
              <button type="button" onClick={onOpenRepositories} className="dash-button">Open repositories</button>
            </div>
          ) : recent.length ? (
            <ul className="dash-card-grid">
              {recent.map((repo) => <RepositoryCard key={`${repo.github_installation_id}-${repo.github_repo_id}`} repo={repo} imported={readyApps.some((app) => app.github_repo_id === repo.github_repo_id)} onImport={onImport} onOpenProjects={onOpenProjects} />)}
            </ul>
          ) : (
            <div className="dash-empty">
              <h3>{needle ? "No repositories match" : connected ? "No repositories selected" : "No repositories yet"}</h3>
              <p>{needle ? "Try a different search." : connected ? "Choose repositories on GitHub, then refresh the list." : "Connect GitHub and select the repositories you want to deploy."}</p>
              <div className="dash-empty-actions">
                {needle ? (
                  <button type="button" onClick={() => onQueryChange("")} className="dash-button dash-button-primary">Clear search</button>
                ) : (
                  <a href={site.githubInstallUrl} className="dash-button dash-button-primary">{connected ? "Choose repositories" : "Connect GitHub"}</a>
                )}
                <button type="button" onClick={onOpenProjects} className="dash-button">View projects</button>
              </div>
            </div>
          )}

          <div className="dash-section-head">
            <div>
              <h2>Projects</h2>
              <p>Apps created from these repositories live here.</p>
            </div>
          </div>
          {apps.status === "loading" || apps.status === "idle" ? (
            <div aria-label="Loading projects" className="dash-card-grid"><div className="dashboard-skeleton dash-skeleton-card" /><div className="dashboard-skeleton dash-skeleton-card" /></div>
          ) : apps.status === "error" ? (
            <div role="alert" className="dash-empty dash-empty-compact"><h3>Projects could not be loaded</h3><p>Open Projects to try again.</p><button type="button" onClick={onOpenProjects} className="dash-button">Open projects</button></div>
          ) : readyApps.length ? (
            <ul className="dash-card-grid">{readyApps.slice(0, 4).map((app) => <ProjectCard key={app.id} app={app} />)}</ul>
          ) : (
            <div className="dash-empty dash-empty-compact">
              <h3>No projects yet</h3>
              <p>Import a repository above to create your first app.</p>
              <button type="button" onClick={onOpenRepositories} className="dash-inline-link">Choose a repository <ArrowIcon className="h-3 w-3" /></button>
            </div>
          )}
        </div>

        <aside className="dash-overview-rail" aria-label="Workspace status">
          <div className="dash-panel">
            <div className="dash-panel-head">
              <h2 className="dash-rail-title">GitHub connection</h2>
              <span className="dash-status"><span className={`dash-dot ${connected ? "is-on" : ""}`} />{connected ? "Connected" : "Not connected"}</span>
            </div>
            <dl className="dash-rail-rows">
              <div><dt>Account</dt><dd>{connected ? installations.map((i) => `@${i.account_login}`).join(", ") : "No account linked"}</dd></div>
              <div><dt>Scope</dt><dd>Selected repositories only</dd></div>
              <div>
                <dt>Repositories</dt>
                <dd>{repositories.status === "ready" ? `${repos.length} accessible` : repositories.status === "error" ? "Unavailable" : "Loading…"}</dd>
              </div>
              <div><dt>Projects</dt><dd>{apps.status === "ready" ? `${readyApps.length} created` : apps.status === "error" ? "Unavailable" : "Loading…"}</dd></div>
            </dl>
            <div className="dash-rail-actions">
              <a href={site.githubInstallUrl} className="dash-button">{connected ? "Manage access" : "Connect GitHub"}</a>
              <button type="button" onClick={onOpenGitHub} className="dash-button dash-button-ghost">Details</button>
            </div>
          </div>

          <div className="dash-panel dash-next-card">
            <p className="dash-kicker">Next step</p>
            <h2>{connected ? readyApps.length ? "Deploy is next" : "Pick a repository" : "Connect GitHub"}</h2>
            <p>{connected ? readyApps.length ? "Your app is created. The deploy loop is the next piece being built." : "Importing verifies the repo with GitHub, then creates the app." : "GitHub will ask which repositories Jumpr may access."}</p>
            {connected ? (
              <button type="button" onClick={onOpenRepositories} className="dash-button dash-button-primary">Open repositories <ArrowIcon className="h-3.5 w-3.5" /></button>
            ) : (
              <a href={site.githubInstallUrl} className="dash-button dash-button-primary"><GithubIcon className="h-4 w-4" />Connect GitHub</a>
            )}
          </div>
        </aside>
      </div>
    </section>
  );
}
