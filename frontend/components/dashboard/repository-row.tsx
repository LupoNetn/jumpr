import { ArrowUpRightIcon, LockIcon } from "@/components/brand/icons";
import type { GitHubRepository } from "@/lib/dashboard";

function relativeDate(value?: string | null) {
  if (!value) return null;
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return null;
  const seconds = Math.round((date.getTime() - Date.now()) / 1000);
  const units: [Intl.RelativeTimeFormatUnit, number][] = [
    ["year", 31536000], ["month", 2592000], ["week", 604800],
    ["day", 86400], ["hour", 3600], ["minute", 60],
  ];
  const formatter = new Intl.RelativeTimeFormat("en", { numeric: "auto" });
  for (const [unit, size] of units) {
    if (Math.abs(seconds) >= size) return formatter.format(Math.round(seconds / size), unit);
  }
  return "just now";
}

export function RepositoryRow({ repo }: { repo: GitHubRepository }) {
  const pushed = relativeDate(repo.pushed_at ?? repo.updated_at);
  return (
    <li className="dashboard-repo group rounded-3xl border border-line bg-panel p-5 transition hover:border-line-strong sm:p-6">
      <div className="flex flex-col gap-5 lg:flex-row lg:items-center lg:justify-between">
        <div className="min-w-0">
          <div className="flex flex-wrap items-center gap-2.5">
            <h3 className="min-w-0 truncate text-lg font-bold tracking-tight" title={repo.full_name}>
              {repo.full_name}
            </h3>
            <span className="inline-flex items-center gap-1 rounded-full border border-line-strong px-2.5 py-1 text-[11px] font-bold uppercase tracking-wide text-muted">
              {repo.private ? <LockIcon className="h-3 w-3" /> : null}
              {repo.private ? "Private" : "Public"}
            </span>
            {repo.archived ? <span className="rounded-full bg-signal/15 px-2.5 py-1 text-[11px] font-bold uppercase tracking-wide text-signal">Archived</span> : null}
            {repo.disabled ? <span className="rounded-full bg-signal/15 px-2.5 py-1 text-[11px] font-bold uppercase tracking-wide text-signal">Disabled</span> : null}
          </div>
          {repo.description ? <p className="mt-2 line-clamp-2 max-w-3xl leading-6 text-muted">{repo.description}</p> : null}
          <dl className="mt-4 flex flex-wrap gap-x-5 gap-y-2 text-sm text-muted">
            <div className="flex gap-1.5"><dt className="font-semibold text-ink-soft">Account</dt><dd>@{repo.account_login}</dd></div>
            <div className="flex gap-1.5"><dt className="font-semibold text-ink-soft">Branch</dt><dd className="font-mono text-[13px]">{repo.default_branch || "—"}</dd></div>
            {repo.language ? <div className="flex gap-1.5"><dt className="font-semibold text-ink-soft">Language</dt><dd>{repo.language}</dd></div> : null}
            {pushed ? <div className="flex gap-1.5"><dt className="font-semibold text-ink-soft">Pushed</dt><dd>{pushed}</dd></div> : null}
          </dl>
        </div>
        <div className="flex shrink-0 flex-wrap items-center gap-2.5">
          <a href={repo.html_url} target="_blank" rel="noreferrer" className="secondary-button !min-h-11 !px-4 text-sm">
            View on GitHub <ArrowUpRightIcon />
          </a>
          <button type="button" disabled aria-describedby={`create-next-${repo.github_repo_id}`} className="inline-flex min-h-11 cursor-not-allowed items-center rounded-full border border-dashed border-line-strong px-4 text-sm font-bold text-muted opacity-75">
            Create app next
          </button>
          <span id={`create-next-${repo.github_repo_id}`} className="sr-only">Project creation is the next step and is not available yet.</span>
        </div>
      </div>
    </li>
  );
}
