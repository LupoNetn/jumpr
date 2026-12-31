"use client";

import { useState } from "react";
import Link from "next/link";
import {
  CloseIcon, FolderIcon, GithubIcon, GlobeIcon, GridIcon, LockIcon,
  LogsIcon, MenuIcon, PlusIcon, RefreshIcon, RepoIcon, RocketIcon,
  SearchIcon, SettingsIcon,
} from "@/components/brand/icons";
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
const comingNext = [
  { label: "Deployments", Icon: RocketIcon },
  { label: "Domains", Icon: GlobeIcon },
  { label: "Logs", Icon: LogsIcon },
  { label: "Settings", Icon: SettingsIcon },
];

type Props = {
  user: DashboardUser | null;
  installations: GitHubInstallation[];
  activeTab: DashboardTab;
  sidebarOpen: boolean;
  refreshing: boolean;
  onTabChange: (tab: DashboardTab) => void;
  onFind: () => void;
  onToggleSidebar: (open: boolean) => void;
  onRefresh: () => void;
  onImportRepositories: () => void;
  onLogout: () => void;
  breadcrumbLabel?: string;
  projectMode?: boolean;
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

export function DashboardSidebar({ user, installations, activeTab, sidebarOpen, onTabChange, onFind, onToggleSidebar, projectMode = false }: Omit<Props, "refreshing" | "onRefresh" | "onImportRepositories" | "onLogout" | "breadcrumbLabel">) {
  const connected = installations.length > 0;
  const navItem = (tab: (typeof dashboardTabs)[number]) => {
    const Icon = icons[tab.id];
    const active = activeTab === tab.id;
    return (
      <a key={tab.id} href={projectMode ? `/dashboard#${tab.id}` : `#${tab.id}`} aria-current={active ? "page" : undefined}
        onClick={(event) => { if (!projectMode) event.preventDefault(); onTabChange(tab.id); onToggleSidebar(false); }}
        className={`dash-nav-item ${active ? "is-active" : ""}`}>
        <Icon className="h-4 w-4" />
        <span className="dash-nav-item-label">{tab.label}</span>
        {tab.id === "github" ? <span className={`dash-dot ${connected ? "is-on" : ""}`} aria-label={connected ? "Connected" : "Not connected"} /> : null}
      </a>
    );
  };
  return (
    <>
      {sidebarOpen ? <button type="button" aria-label="Close navigation" className="dash-scrim" onClick={() => onToggleSidebar(false)} /> : null}
      <aside className={`dash-sidebar ${sidebarOpen ? "is-open" : ""}`} aria-label="Workspace">
        <div className="dash-brand">
          <Link href="/" className="dash-brand-link" aria-label="Jumpr home">
            <LogoMark className="h-7 w-7 rounded-md" />
            <span>jumpr</span>
          </Link>
          <span className="dash-plan-pill">Personal</span>
          <button type="button" className="dash-icon-button dash-sidebar-close" aria-label="Close navigation" onClick={() => onToggleSidebar(false)}>
            <CloseIcon />
          </button>
        </div>

        <div className="dash-workspace">
          {user ? <Avatar user={user} /> : <span className="dash-avatar dash-avatar-fallback">J</span>}
          <span className="dash-workspace-copy">
            <strong>{user ? `@${user.github_login}` : "Not signed in"}</strong>
            <small>{user ? user.name?.trim() || "Personal workspace" : "Log in to continue"}</small>
          </span>
          <span className={`dash-dot ${connected ? "is-on" : ""}`} aria-hidden="true" />
        </div>

        <button type="button" className="dash-find" onClick={() => { onFind(); onToggleSidebar(false); }}>
          <SearchIcon className="h-4 w-4" />
          <span>Find repositories</span>
          <kbd>⌘K</kbd>
        </button>

        <nav aria-label="Dashboard" className="dash-nav">
          <p className="dash-nav-label">Workspace</p>
          {dashboardTabs.slice(0, 3).map(navItem)}
          <p className="dash-nav-label dash-nav-label-spaced">Connection</p>
          {dashboardTabs.slice(3).map(navItem)}
          <p className="dash-nav-label dash-nav-label-spaced">Coming next</p>
          {comingNext.map(({ label, Icon }) => (
            <span key={label} className="dash-nav-item is-disabled" aria-disabled="true" title={`${label} live inside each project for now`}>
              <Icon className="h-4 w-4" />
              <span className="dash-nav-item-label">{label}</span>
              <span className="dash-next-pill"><LockIcon className="h-3 w-3" />Next</span>
            </span>
          ))}
        </nav>

        <div className="dash-sidebar-foot">
          <p><span className={`dash-dot ${connected ? "is-on" : ""}`} />{connected ? `${installations.length} GitHub account${installations.length === 1 ? "" : "s"} connected` : "GitHub not connected"}</p>
          <a href={site.githubInstallUrl}>{connected ? "Manage GitHub access" : "Connect GitHub"}</a>
          {user ? <p className="dash-sidebar-user">{user.github_login} · personal workspace</p> : null}
        </div>
      </aside>
    </>
  );
}

export function DashboardTopbar({ user, installations, activeTab, refreshing, onToggleSidebar, onRefresh, onImportRepositories, onLogout, breadcrumbLabel }: Pick<Props, "user" | "installations" | "activeTab" | "refreshing" | "onToggleSidebar" | "onRefresh" | "onImportRepositories" | "onLogout" | "breadcrumbLabel">) {
  const label = breadcrumbLabel ?? dashboardTabs.find((tab) => tab.id === activeTab)?.label ?? "Overview";
  const connected = installations.length > 0;
  return (
    <header className="dash-topbar">
      <div className="dash-top-left">
        <button type="button" className="dash-icon-button dash-menu-button" aria-label="Open navigation" onClick={() => onToggleSidebar(true)}>
          <MenuIcon />
        </button>
        <nav aria-label="Breadcrumb" className="dash-breadcrumb">
          <span className="dash-crumb-account">{user ? `@${user.github_login}` : "Jumpr"}</span>
          <span aria-hidden="true">/</span>
          <span className="dash-crumb-env">Production</span>
          <span aria-hidden="true">/</span>
          <strong aria-current="page">{label}</strong>
        </nav>
      </div>
      <div className="dash-top-actions">
        {user && connected ? (
          <button type="button" onClick={onRefresh} disabled={refreshing} className="dash-icon-button" aria-label="Refresh repositories" title="Refresh repositories">
            <RefreshIcon className={refreshing ? "dash-spin" : ""} />
          </button>
        ) : null}
        <ThemeToggle className="dash-icon-button" />
        {user ? (
          connected ? (
            <button type="button" onClick={onImportRepositories} className="dash-button dash-button-primary">
              <PlusIcon className="h-3.5 w-3.5" />Import repository
            </button>
          ) : (
            <a href={site.githubInstallUrl} className="dash-button dash-button-primary"><GithubIcon className="h-4 w-4" />Connect GitHub</a>
          )
        ) : <Link href="/login" className="dash-button dash-button-primary">Log in</Link>}
        {user ? (<>
          <span className="dash-user-chip"><Avatar user={user} className="dash-avatar dash-avatar-small" /><span>{user.github_login}</span></span>
          <button type="button" onClick={onLogout} className="dash-text-button">Log out</button>
        </>) : null}
      </div>
    </header>
  );
}
