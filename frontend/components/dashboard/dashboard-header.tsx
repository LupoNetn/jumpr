"use client";

import { useState } from "react";
import Link from "next/link";
import { FolderIcon, GithubIcon, GridIcon, RepoIcon } from "@/components/brand/icons";
import { LogoMark } from "@/components/brand/logo";
import { ThemeToggle } from "@/components/theme/theme-toggle";
import type { DashboardUser, GitHubInstallation } from "@/lib/dashboard";
import { site } from "@/lib/site";

export type DashboardTab = "overview" | "repositories" | "projects" | "github";
export const dashboardTabs: { id: DashboardTab; label: string; shortLabel: string }[] = [
  { id: "overview", label: "Overview", shortLabel: "Overview" },
  { id: "repositories", label: "Repositories", shortLabel: "Repos" },
  { id: "projects", label: "Projects", shortLabel: "Projects" },
  { id: "github", label: "GitHub connection", shortLabel: "GitHub" },
];
const icons = { overview: GridIcon, repositories: RepoIcon, projects: FolderIcon, github: GithubIcon };

type Props = {
  user: DashboardUser | null;
  installations: GitHubInstallation[];
  activeTab: DashboardTab;
  onTabChange: (tab: DashboardTab) => void;
  onLogout: () => void;
};

function Avatar({ user, className = "dash-avatar" }: { user: DashboardUser; className?: string }) {
  const [failed, setFailed] = useState(false);
  const name = user.name?.trim() || user.github_login;
  if (user.avatar_url && !failed) {
    // eslint-disable-next-line @next/next/no-img-element
    return <img src={user.avatar_url} alt="" onError={() => setFailed(true)} className={className} />;
  }
  return <span className={`${className} dash-avatar-fallback`}>{name.slice(0, 1).toUpperCase()}</span>;
}

export function DashboardSidebar({ user, installations, activeTab, onTabChange }: Omit<Props, "onLogout">) {
  const connected = installations.length > 0;
  return (
    <aside className="dash-sidebar">
      <div className="dash-brand">
        <Link href="/" className="dash-brand-link" aria-label="Jumpr home">
          <LogoMark className="h-7 w-7 rounded-md" />
          <span>jumpr</span>
        </Link>
        <span className="dash-env">Workspace</span>
      </div>
      <div className="dash-workspace">
        {user ? <Avatar user={user} /> : <span className="dash-avatar dash-avatar-fallback">J</span>}
        <span className="dash-workspace-copy">
          <strong>{user ? `@${user.github_login}` : "Not signed in"}</strong>
          <small>{user ? user.name?.trim() || "Personal workspace" : "Log in to continue"}</small>
        </span>
        <span className={`dash-dot ${connected ? "is-on" : ""}`} aria-hidden="true" />
      </div>
      <nav aria-label="Dashboard" className="dash-nav">
        <p className="dash-nav-label">Deploy</p>
        {dashboardTabs.map((tab) => {
          const Icon = icons[tab.id];
          const active = activeTab === tab.id;
          return (
            <a key={tab.id} href={`#${tab.id}`} aria-current={active ? "page" : undefined} aria-label={tab.label}
              onClick={(event) => { event.preventDefault(); onTabChange(tab.id); }}
              className={`dash-nav-item ${active ? "is-active" : ""}`}>
              <Icon className="h-4 w-4" /><span className="dash-nav-label-full">{tab.label}</span><span className="dash-nav-label-short">{tab.shortLabel}</span>
              {tab.id === "github" ? <span className={`dash-dot ${connected ? "is-on" : ""}`} aria-label={connected ? "Connected" : "Not connected"} /> : null}
            </a>
          );
        })}
      </nav>
      <div className="dash-sidebar-foot">
        <p><span className={`dash-dot ${connected ? "is-on" : ""}`} />{connected ? `${installations.length} GitHub account${installations.length === 1 ? "" : "s"} connected` : "GitHub not connected"}</p>
        <a href={site.githubInstallUrl}>{connected ? "Manage access" : "Connect GitHub"}</a>
      </div>
    </aside>
  );
}

export function DashboardTopbar({ user, activeTab, onLogout }: Pick<Props, "user" | "activeTab" | "onLogout">) {
  const label = dashboardTabs.find((tab) => tab.id === activeTab)?.label ?? "Overview";
  return (
    <header className="dash-topbar">
      <nav aria-label="Breadcrumb" className="dash-breadcrumb">
        <span>{user ? `@${user.github_login}` : "Jumpr"}</span><span aria-hidden="true">/</span>
        <strong aria-current="page">{label}</strong>
      </nav>
      <div className="dash-top-actions">
        <ThemeToggle className="dash-icon-button" />
        {user ? (<>
          <span className="dash-user-chip"><Avatar user={user} className="dash-avatar dash-avatar-small" /><span>{user.github_login}</span></span>
          <button type="button" onClick={onLogout} className="dash-text-button">Log out</button>
        </>) : <Link href="/login" className="dash-button dash-button-primary">Log in</Link>}
      </div>
    </header>
  );
}
