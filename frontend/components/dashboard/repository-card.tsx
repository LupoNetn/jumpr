import Link from "next/link";
import { ArrowUpRightIcon, GithubIcon, LockIcon } from "@/components/brand/icons";
import type { GitHubRepository } from "@/lib/dashboard";

export function relativeDate(value?: string | null) {
  if (!value) return null;
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return null;
  const seconds = Math.round((date.getTime() - Date.now()) / 1000);
  const units: [Intl.RelativeTimeFormatUnit, number][] = [["year", 31536000], ["month", 2592000], ["week", 604800], ["day", 86400], ["hour", 3600], ["minute", 60]];
  const formatter = new Intl.RelativeTimeFormat("en", { numeric: "auto" });
  for (const [unit, size] of units) if (Math.abs(seconds) >= size) return formatter.format(Math.round(seconds / size), unit);
  return "just now";
}

export function RepositoryCard({ repo, importedAppId, onImport }: { repo: GitHubRepository; importedAppId: string | null; onImport: (repo: GitHubRepository) => void }) {
  const pushed = relativeDate(repo.pushed_at ?? repo.updated_at);
  return (
    <li className="dash-repo-card">
      <div className="dash-repo-card-head">
        <span className="dash-repo-avatar" aria-hidden="true">{repo.name.slice(0, 1).toUpperCase()}</span>
        <div className="dash-repo-card-title">
          <h3 title={repo.name}>{repo.name}</h3>
          <p title={repo.full_name}>{repo.full_name}</p>
        </div>
        <a href={repo.html_url} target="_blank" rel="noreferrer" className="dash-icon-button dash-repo-card-link" aria-label={`Open ${repo.full_name} on GitHub`}>
          <ArrowUpRightIcon className="h-3.5 w-3.5" />
        </a>
      </div>
      <p className="dash-repo-card-meta">
        <span className="dash-status-inline"><span className="dash-dot is-on" />Connected</span>
        <span className="dash-badge">{repo.private ? <LockIcon className="h-3 w-3" /> : null}{repo.private ? "Private" : "Public"}</span>
        {repo.archived ? <span className="dash-badge dash-badge-warn">Archived</span> : null}
      </p>
      <p className="dash-repo-card-source">
        <GithubIcon className="h-3.5 w-3.5" />
        <span className="dash-mono">{repo.default_branch || "no branch"}</span>
        {repo.language ? <span>{repo.language}</span> : null}
        {pushed ? <span className="dash-repo-card-pushed">pushed {pushed}</span> : null}
      </p>
      {importedAppId ? (
        <Link href={`/dashboard/projects/${importedAppId}`} className="dash-button">Imported · Open project</Link>
      ) : (
        <button type="button" onClick={() => onImport(repo)} disabled={repo.archived || repo.disabled} className="dash-button dash-button-primary">
          {repo.archived || repo.disabled ? "Unavailable" : "Import repository"}
        </button>
      )}
    </li>
  );
}
