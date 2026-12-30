import { ArrowIcon, FolderIcon, GithubIcon } from "@/components/brand/icons";
import { site } from "@/lib/site";

const nextSteps = ["Choose a connected repository", "Set build and start commands", "Deploy and watch the logs"] as const;

export function ProjectsPanel({ connected, onOpenRepositories }: { connected: boolean; onOpenRepositories?: () => void }) {
  return (
    <section aria-labelledby="projects-title">
      <div className="dash-page-head">
        <div><h1 id="projects-title">Projects</h1><p>Apps you create from connected repositories will live here.</p></div>
        <button type="button" disabled className="dash-button dash-button-disabled" aria-describedby="projects-next">Create project next</button>
        <span id="projects-next" className="sr-only">Project creation is not available yet.</span>
      </div>
      <div className="dash-panel dash-project-empty">
        <span className="dash-empty-icon dash-empty-icon-large"><FolderIcon className="h-6 w-6" /></span>
        <h2>No projects yet — your first deploy starts here</h2>
        <p>{connected ? "Your GitHub account is ready. Project creation is the next piece being built, so there is nothing fake to click here yet." : "Connect GitHub first. Once repositories are available, your first project will live here."}</p>
        {!connected ? <a href={site.githubInstallUrl} className="dash-button dash-button-primary"><GithubIcon className="h-4 w-4" />Connect GitHub <ArrowIcon className="h-3.5 w-3.5" /></a>
          : onOpenRepositories ? <button type="button" onClick={onOpenRepositories} className="dash-button dash-button-primary">Choose from repositories <ArrowIcon className="h-3.5 w-3.5" /></button> : null}
        <ol className="dash-steps">
          {nextSteps.map((step, index) => <li key={step}><span>{index + 1}</span>{step}</li>)}
        </ol>
      </div>
    </section>
  );
}
