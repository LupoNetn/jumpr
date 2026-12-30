import { ArrowIcon } from "@/components/brand/icons";
import { ConnectionPanel } from "@/components/dashboard/connection-panel";
import type { RepositoriesState } from "@/components/dashboard/repositories-panel";
import { RepositoryRow } from "@/components/dashboard/repository-row";
import type { DashboardUser, GitHubInstallation } from "@/lib/dashboard";

type Props = {
  user: DashboardUser;
  installations: GitHubInstallation[];
  repositories: RepositoriesState;
  onOpenRepositories: () => void;
  onOpenProjects: () => void;
};

export function OverviewPanel({ user, installations, repositories, onOpenRepositories, onOpenProjects }: Props) {
  const connected = installations.length > 0;
  const repoCount = repositories.status === "ready" ? repositories.repos.length : null;
  const recent = repositories.status === "ready" ? repositories.repos.slice(0, 3) : [];
  return (
    <section aria-labelledby="overview-title">
      <div className="mb-8">
        <p className="eyebrow">Overview</p>
        <h1 id="overview-title" className="mt-3 text-4xl font-bold tracking-[-0.05em] sm:text-5xl">
          {connected ? "Your repos are ready." : "One step to your first deploy."}
        </h1>
        <p className="mt-3 max-w-2xl leading-7 text-muted">
          Signed in as @{user.github_login}. {connected ? "These are the real repositories GitHub has given Jumpr access to." : "Connect GitHub and choose the repositories Jumpr may deploy."}
        </p>
      </div>

      <ConnectionPanel installations={installations} />

      <div className="mt-6 grid gap-4 md:grid-cols-3">
        <Summary label="Connected accounts" value={String(installations.length)} detail={connected ? installations.map((item) => `@${item.account_login}`).join(", ") : "None yet"} />
        <Summary label="Accessible repositories" value={repoCount === null ? "—" : String(repoCount)} detail={repositories.status === "error" ? "GitHub list unavailable" : repositories.status === "ready" ? "From GitHub, refreshed on demand" : "Loading from GitHub"} />
        <div className="rounded-3xl border border-line bg-panel p-6">
          <p className="text-sm font-bold text-muted">Next step</p>
          <p className="mt-3 text-xl font-bold tracking-tight">{connected ? "Pick a repository." : "Connect GitHub."}</p>
          <button type="button" onClick={connected ? onOpenRepositories : onOpenProjects} className="mt-4 inline-flex items-center gap-2 font-bold text-accent-strong hover:underline">
            {connected ? "View repositories" : "See what comes next"} <ArrowIcon />
          </button>
        </div>
      </div>

      {recent.length ? (
        <div className="mt-10">
          <div className="flex flex-wrap items-end justify-between gap-3">
            <div><p className="eyebrow">Recently pushed</p><h2 className="mt-3 text-3xl font-bold tracking-tight">Latest accessible repos</h2></div>
            <button type="button" onClick={onOpenRepositories} className="secondary-button !min-h-11 !px-4 text-sm">View all</button>
          </div>
          <ul className="mt-5 grid gap-3">{recent.map((repo) => <RepositoryRow key={`${repo.github_installation_id}-${repo.github_repo_id}`} repo={repo} />)}</ul>
        </div>
      ) : null}
    </section>
  );
}

function Summary({ label, value, detail }: { label: string; value: string; detail: string }) {
  return (
    <div className="rounded-3xl border border-line bg-panel p-6">
      <p className="text-sm font-bold text-muted">{label}</p>
      <p className="mt-3 text-4xl font-bold tracking-[-0.05em]">{value}</p>
      <p className="mt-2 truncate text-sm text-muted" title={detail}>{detail}</p>
    </div>
  );
}
