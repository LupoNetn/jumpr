import { ArrowUpRightIcon, LockIcon, RepoIcon } from "@/components/brand/icons";
import type { GitHubRepository } from "@/lib/dashboard";

function relativeDate(value?: string | null) {
  if (!value) return null;
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return null;
  const seconds = Math.round((date.getTime() - Date.now()) / 1000);
  const units: [Intl.RelativeTimeFormatUnit, number][] = [["year",31536000],["month",2592000],["week",604800],["day",86400],["hour",3600],["minute",60]];
  const formatter = new Intl.RelativeTimeFormat("en", { numeric: "auto" });
  for (const [unit, size] of units) if (Math.abs(seconds) >= size) return formatter.format(Math.round(seconds / size), unit);
  return "just now";
}

export function RepositoryRow({ repo }: { repo: GitHubRepository }) {
  const pushed = relativeDate(repo.pushed_at ?? repo.updated_at);
  return (
    <li className="dash-repo-row">
      <span className="dash-repo-icon"><RepoIcon className="h-4 w-4" /></span>
      <div className="dash-repo-main">
        <div className="dash-repo-title">
          <h3 title={repo.full_name}>{repo.full_name}</h3>
          <span className="dash-badge">{repo.private ? <LockIcon className="h-3 w-3" /> : null}{repo.private ? "Private" : "Public"}</span>
          {repo.archived ? <span className="dash-badge dash-badge-warn">Archived</span> : null}
          {repo.disabled ? <span className="dash-badge dash-badge-warn">Disabled</span> : null}
        </div>
        {repo.description ? <p className="dash-repo-desc">{repo.description}</p> : null}
        <p className="dash-repo-meta">
          <span>@{repo.account_login}</span><span aria-hidden="true">·</span>
          <span className="dash-mono">{repo.default_branch || "no branch"}</span>
          {repo.language ? <><span aria-hidden="true">·</span><span>{repo.language}</span></> : null}
          {pushed ? <><span aria-hidden="true">·</span><span>pushed {pushed}</span></> : null}
        </p>
      </div>
      <div className="dash-repo-actions">
        <a href={repo.html_url} target="_blank" rel="noreferrer" className="dash-button dash-button-ghost">GitHub <ArrowUpRightIcon className="h-3.5 w-3.5" /></a>
        <button type="button" disabled aria-describedby={`create-next-${repo.github_repo_id}`} className="dash-button dash-button-disabled">Create app next</button>
        <span id={`create-next-${repo.github_repo_id}`} className="sr-only">Project creation is the next step and is not available yet.</span>
      </div>
    </li>
  );
}
