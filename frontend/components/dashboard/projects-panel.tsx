import { ArrowIcon } from "@/components/brand/icons";
import { site } from "@/lib/site";

const nextSteps = [
  "Choose one of your connected repositories",
  "Set its build and start commands",
  "Deploy it and watch the logs",
] as const;

export function ProjectsPanel({ connected, onOpenRepositories }: { connected: boolean; onOpenRepositories?: () => void }) {
  return (
    <section aria-labelledby="projects-title">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <p className="eyebrow">Projects</p>
          <h2
            id="projects-title"
            className="mt-3 text-4xl font-bold tracking-[-0.05em] sm:text-5xl"
          >
            Your projects
          </h2>
        </div>
        <span className="rounded-full border border-line bg-panel px-3 py-1 text-xs font-bold text-muted">
          Coming next
        </span>
      </div>

      <div className="tint-surface mt-6 rounded-[1.75rem] border border-line p-6 sm:p-8">
        <div className="grid gap-8 lg:grid-cols-[1fr_0.9fr] lg:items-center">
          <div>
            <div
              aria-hidden="true"
              className="grid h-14 w-14 place-items-center rounded-2xl border border-line-strong bg-panel text-2xl font-light"
            >
              +
            </div>
            <h3 className="mt-5 text-2xl font-bold tracking-tight">
              No projects yet.
            </h3>
            <p className="mt-2 max-w-lg leading-7 text-muted">
              {connected
                ? "Your GitHub account is ready. Project creation is the next piece being built, so there is nothing fake to click here yet."
                : "Connect GitHub first. Once your repositories are available, this is where your first project will live."}
            </p>
            {!connected ? (
              <a href={site.githubInstallUrl} className="primary-button mt-6">Connect GitHub <ArrowIcon /></a>
            ) : onOpenRepositories ? (
              <button type="button" onClick={onOpenRepositories} className="primary-button mt-6">Choose from your repositories <ArrowIcon /></button>
            ) : null}
          </div>

          <ol className="grid gap-3">
            {nextSteps.map((step, index) => (
              <li
                key={step}
                className="flex items-center gap-4 rounded-2xl border border-line bg-panel/80 p-4"
              >
                <span className="grid h-9 w-9 shrink-0 place-items-center rounded-full bg-deep font-mono text-xs font-bold text-accent">
                  {index + 1}
                </span>
                <span className="font-semibold">{step}</span>
              </li>
            ))}
          </ol>
        </div>
      </div>
    </section>
  );
}
