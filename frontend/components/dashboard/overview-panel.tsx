import { ArrowIcon, GithubIcon } from "@/components/brand/icons";
import type { RepositoriesState } from "@/components/dashboard/repositories-panel";
import { RepositoryRow } from "@/components/dashboard/repository-row";
import type { DashboardUser, GitHubInstallation } from "@/lib/dashboard";
import { site } from "@/lib/site";

type Props = {
  user: DashboardUser;
  installations: GitHubInstallation[];
  repositories: RepositoriesState;
  onOpenRepositories: () => void;
  onOpenProjects: () => void;
  onOpenGitHub: () => void;
};

export function OverviewPanel({ user, installations, repositories, onOpenRepositories, onOpenProjects, onOpenGitHub }: Props) {
  const connected = installations.length > 0;
  const repoCount = repositories.status === "ready" ? repositories.repos.length : null;
  const recent = repositories.status === "ready" ? repositories.repos.slice(0, 4) : [];
  return (
    <section aria-labelledby="overview-title">
      <div className="dash-page-head">
        <div>
          <h1 id="overview-title">Overview</h1>
          <p>Signed in as @{user.github_login}. {connected ? "Your selected repositories are ready for project creation." : "Connect GitHub to choose repositories Jumpr can deploy."}</p>
        </div>
        {connected ? (
          <button type="button" onClick={onOpenRepositories} className="dash-button dash-button-primary">View repositories <ArrowIcon className="h-3.5 w-3.5" /></button>
        ) : (
          <a href={site.githubInstallUrl} className="dash-button dash-button-primary"><GithubIcon className="h-4 w-4" />Connect GitHub</a>
        )}
      </div>

      <div className="dash-stat-strip" aria-label="Workspace status">
        <div><span>GitHub</span><strong><span className={`dash-dot ${connected ? "is-on" : ""}`} />{connected ? "Connected" : "Not connected"}</strong><small>{connected ? installations.map((i) => `@${i.account_login}`).join(", ") : "No account linked"}</small></div>
        <div><span>Repositories</span><strong>{repoCount === null ? "—" : repoCount}</strong><small>{repositories.status === "error" ? "GitHub list unavailable" : repositories.status === "ready" ? "Accessible to Jumpr" : "Loading from GitHub"}</small></div>
        <div><span>Projects</span><strong>0</strong><small>Creation comes next</small></div>
        <div><span>Next step</span><strong className="dash-stat-text">{connected ? "Pick a repository" : "Connect GitHub"}</strong><button type="button" onClick={connected ? onOpenRepositories : onOpenGitHub} className="dash-inline-link">{connected ? "Open repositories" : "Review connection"} <ArrowIcon className="h-3 w-3" /></button></div>
      </div>

      <div className="dash-section-head">
        <div><h2>Recently pushed</h2><p>Latest repositories GitHub has given Jumpr access to.</p></div>
        {recent.length ? <button type="button" onClick={onOpenRepositories} className="dash-button">View all</button> : null}
      </div>
      {repositories.status === "loading" || repositories.status === "idle" ? (
        <div aria-label="Loading repositories" className="dash-panel"><div className="dashboard-skeleton dash-skeleton-row" /><div className="dashboard-skeleton dash-skeleton-row" /><div className="dashboard-skeleton dash-skeleton-row" /></div>
      ) : repositories.status === "error" ? (
        <div role="alert" className="dash-empty"><h3>Repositories could not be loaded</h3><p>Your GitHub connection is still saved. Open repositories to retry.</p><button type="button" onClick={onOpenRepositories} className="dash-button">Open repositories</button></div>
      ) : recent.length ? (
        <ul className="dash-repo-list">{recent.map((repo) => <RepositoryRow key={`${repo.github_installation_id}-${repo.github_repo_id}`} repo={repo} />)}</ul>
      ) : (
        <div className="dash-empty">
          <h3>{connected ? "No repositories selected" : "No repositories yet"}</h3>
          <p>{connected ? "Choose repositories on GitHub, then refresh the list." : "Connect GitHub and select the repositories you want to deploy."}</p>
          <div className="dash-empty-actions">
            <a href={site.githubInstallUrl} className="dash-button dash-button-primary">{connected ? "Choose repositories" : "Connect GitHub"}</a>
            <button type="button" onClick={onOpenProjects} className="dash-button">View projects</button>
          </div>
        </div>
      )}
    </section>
  );
}
