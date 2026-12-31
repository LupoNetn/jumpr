import Link from "next/link";
import { GithubIcon } from "@/components/brand/icons";
import { relativeDate } from "@/components/dashboard/repository-card";
import type { JumprApp } from "@/lib/dashboard";

export function ProjectCard({ app }: { app: JumprApp }) {
  const created = relativeDate(app.created_at);
  return (
    <li>
      <Link href={`/dashboard/projects/${app.id}`} className="dash-repo-card dash-project-card" aria-label={`Open ${app.name} project`}>
      <div className="dash-repo-card-head">
        <span className="dash-repo-avatar" aria-hidden="true">{app.name.slice(0, 1).toUpperCase()}</span>
        <div className="dash-repo-card-title">
          <h3 title={app.name}>{app.name}</h3>
          <p title={app.slug}><span className="dash-mono">{app.slug}</span></p>
        </div>
        <span className="dash-badge">{app.status}</span>
      </div>
      <p className="dash-repo-card-meta">
        <span className="dash-status-inline"><span className="dash-dot" />Not deployed yet</span>
        {created ? <span className="dash-muted">created {created}</span> : null}
      </p>
      <p className="dash-repo-card-source">
        <GithubIcon className="h-3.5 w-3.5" />
        <span>{app.github_full_name ?? "GitHub repository"}</span>
        <span className="dash-mono">{app.git_branch}</span>
        <span className="dash-repo-card-pushed">Open project →</span>
      </p>
      </Link>
    </li>
  );
}
