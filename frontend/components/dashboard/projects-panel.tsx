import { ArrowIcon, FolderIcon, GithubIcon } from "@/components/brand/icons";
import { ProjectCard } from "@/components/dashboard/project-card";
import type { JumprApp } from "@/lib/dashboard";
import { site } from "@/lib/site";

export type AppsState =
  | { status: "idle" | "loading" }
  | { status: "error" }
  | { status: "ready"; apps: JumprApp[] };

const nextSteps = ["Choose a connected repository", "Set build and start commands", "Deploy and watch the logs"] as const;

export function ProjectsPanel({ connected, apps, onOpenRepositories, onRetry }: {
  connected: boolean;
  apps: AppsState;
  onOpenRepositories: () => void;
  onRetry: () => void;
}) {
  const readyApps = apps.status === "ready" ? apps.apps : [];
  return (
    <section aria-labelledby="projects-title">
      <div className="dash-page-head">
        <div>
          <h1 id="projects-title">Projects</h1>
          <p>Apps created from connected repositories live here.</p>
        </div>
        {connected ? (
          <button type="button" onClick={onOpenRepositories} className="dash-button dash-button-primary">
            Import repository <ArrowIcon className="h-3.5 w-3.5" />
          </button>
        ) : null}
      </div>

      {apps.status === "loading" || apps.status === "idle" ? (
        <div aria-label="Loading projects" className="dash-card-grid">
          <div className="dashboard-skeleton dash-skeleton-card" />
          <div className="dashboard-skeleton dash-skeleton-card" />
        </div>
      ) : apps.status === "error" ? (
        <div role="alert" className="dash-empty">
          <h2>Projects could not be loaded</h2>
          <p>Your apps are still saved. Try loading them again.</p>
          <button type="button" onClick={onRetry} className="dash-button dash-button-primary">Try again</button>
        </div>
      ) : readyApps.length ? (
        <ul className="dash-card-grid">
          {readyApps.map((app) => <ProjectCard key={app.id} app={app} />)}
        </ul>
      ) : (
        <div className="dash-panel dash-project-empty">
          <span className="dash-empty-icon dash-empty-icon-large"><FolderIcon className="h-6 w-6" /></span>
          <h2>No projects yet — your first deploy starts here</h2>
          <p>{connected ? "Pick a repository you selected on GitHub, set its build and start commands, and Jumpr will create the app." : "Connect GitHub first. Once repositories are available, your first project will live here."}</p>
          {!connected ? (
            <a href={site.githubInstallUrl} className="dash-button dash-button-primary"><GithubIcon className="h-4 w-4" />Connect GitHub <ArrowIcon className="h-3.5 w-3.5" /></a>
          ) : (
            <button type="button" onClick={onOpenRepositories} className="dash-button dash-button-primary">Choose from repositories <ArrowIcon className="h-3.5 w-3.5" /></button>
          )}
          <ol className="dash-steps">
            {nextSteps.map((step, index) => <li key={step}><span>{index + 1}</span>{step}</li>)}
          </ol>
        </div>
      )}
    </section>
  );
}
