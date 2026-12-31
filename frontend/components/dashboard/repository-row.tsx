import Link from "next/link";
import { ArrowUpRightIcon, LockIcon, RepoIcon } from "@/components/brand/icons";
import { relativeDate } from "@/components/dashboard/repository-card";
import type { GitHubRepository } from "@/lib/dashboard";

export function RepositoryRow({ repo, importedAppId, onImport }: { repo: GitHubRepository; importedAppId: string | null; onImport: (repo: GitHubRepository) => void }) {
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
          <span className="dash-status-inline"><span className="dash-dot is-on" />Connected</span><span aria-hidden="true">·</span>
          <span>@{repo.account_login}</span><span aria-hidden="true">·</span>
          <span className="dash-mono">{repo.default_branch || "no branch"}</span>
          {repo.language ? <><span aria-hidden="true">·</span><span>{repo.language}</span></> : null}
          {pushed ? <><span aria-hidden="true">·</span><span>pushed {pushed}</span></> : null}
        </p>
      </div>
      <div className="dash-repo-actions">
        <a href={repo.html_url} target="_blank" rel="noreferrer" className="dash-button dash-button-ghost">GitHub <ArrowUpRightIcon className="h-3.5 w-3.5" /></a>
        {importedAppId ? (
          <Link href={`/dashboard/projects/${importedAppId}`} className="dash-button">Imported · Open project</Link>
        ) : (
          <button type="button" onClick={() => onImport(repo)} disabled={repo.archived || repo.disabled} className="dash-button dash-button-primary">
            {repo.archived || repo.disabled ? "Unavailable" : "Import"}
          </button>
        )}
      </div>
    </li>
  );
}
