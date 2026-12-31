"use client";

import { useCallback, useEffect, useRef, useState, useSyncExternalStore } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ArrowIcon, GithubIcon } from "@/components/brand/icons";
import { DashboardSidebar, DashboardTopbar } from "@/components/dashboard/dashboard-header";
import { DashboardError, DashboardLoading, DashboardSignedOut } from "@/components/dashboard/dashboard-state";
import { DeployButton, deploymentStatusLabel } from "@/components/project/deployment-ui";
import { ProjectDeployments, ProjectLogs, ProjectOverview, type ProjectTab } from "@/components/project/project-panels";
import { ProjectSettings } from "@/components/project/project-settings";
import { useProjectDeployments } from "@/components/project/use-project-deployments";
import { fetchApp, fetchDashboard, logout, type DashboardResult, type JumprApp } from "@/lib/dashboard";

type ViewState =
  | { status: "loading" }
  | { status: "error" }
  | { status: "signed-out" }
  | { status: "not-found" }
  | { status: "ready"; dashboard: Extract<DashboardResult, { status: "ready" }>; app: JumprApp };

const tabs: { id: ProjectTab; label: string }[] = [
  { id: "overview", label: "Overview" },
  { id: "deployments", label: "Deployments" },
  { id: "logs", label: "Logs" },
  { id: "settings", label: "Settings" },
];

function tabFromHash(): ProjectTab {
  const value = window.location.hash.slice(1) as ProjectTab;
  return tabs.some((tab) => tab.id === value) ? value : "overview";
}
function subscribeToHash(onChange: () => void) {
  window.addEventListener("hashchange", onChange);
  return () => window.removeEventListener("hashchange", onChange);
}

export function ProjectShell({ appId }: { appId: string }) {
  const router = useRouter();
  const [view, setView] = useState<ViewState>({ status: "loading" });
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const activeTab = useSyncExternalStore(subscribeToHash, tabFromHash, () => "overview" as ProjectTab);

  const changeProjectTab = useCallback((tab: ProjectTab) => {
    window.history.pushState(null, "", `#${tab}`);
    window.dispatchEvent(new HashChangeEvent("hashchange"));
  }, []);

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
        event.preventDefault();
        router.push("/dashboard#overview");
      }
      if (event.key === "Escape") setSidebarOpen(false);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [router]);

  useEffect(() => {
    const controller = new AbortController();
    Promise.all([fetchDashboard(controller.signal), fetchApp(appId, controller.signal)])
      .then(([dashboard, appResult]) => {
        if (dashboard.status === "signed-out" || appResult.status === "signed-out") {
          setView({ status: "signed-out" });
          return;
        }
        if (appResult.status === "not-found") {
          setView({ status: "not-found" });
          return;
        }
        setView({ status: "ready", dashboard, app: appResult.app });
      })
      .catch((error: unknown) => {
        if (error instanceof DOMException && error.name === "AbortError") return;
        setView({ status: "error" });
      });
    return () => controller.abort();
  }, [appId, attempt]);

  const retry = useCallback(() => {
    setView({ status: "loading" });
    setAttempt((value) => value + 1);
  }, []);

  const user = view.status === "ready" ? view.dashboard.user : null;
  const installations = view.status === "ready" ? view.dashboard.installations : [];
  const app = view.status === "ready" ? view.app : null;

  const handleLogout = async () => {
    try { await logout(); } finally { setView({ status: "signed-out" }); }
  };

  const handleSignedOut = useCallback(() => {
    setView({ status: "signed-out" });
  }, []);
  const deployments = useProjectDeployments(appId, handleSignedOut);

  const handleSettingsSaved = useCallback((updated: JumprApp) => {
    setView((current) =>
      current.status === "ready" ? { ...current, app: updated } : current,
    );
  }, []);

  // Deployments poll while active, but the app object was fetched once, so
  // its status went stale (for example stuck on "building" after a failed
  // deployment). Refetch the app whenever the latest deployment changes
  // state, so header, overview and settings always show the real status.
  const latestDeploymentKey = deployments.latest
    ? `${deployments.latest.id}:${deployments.latest.status}`
    : null;
  const seenDeploymentKey = useRef<string | null | undefined>(undefined);
  useEffect(() => {
    if (seenDeploymentKey.current === undefined) {
      seenDeploymentKey.current = latestDeploymentKey;
      return;
    }
    if (seenDeploymentKey.current === latestDeploymentKey) return;
    seenDeploymentKey.current = latestDeploymentKey;
    const controller = new AbortController();
    fetchApp(appId, controller.signal)
      .then((result) => {
        if (result.status === "ready") handleSettingsSaved(result.app);
        if (result.status === "signed-out") handleSignedOut();
      })
      .catch(() => undefined);
    return () => controller.abort();
  }, [appId, latestDeploymentKey, handleSettingsSaved, handleSignedOut]);

  return (
    <div className="dashboard-app">
      <DashboardSidebar
        user={user}
        installations={installations}
        activeTab="projects"
        sidebarOpen={sidebarOpen}
        projectMode
        onTabChange={() => undefined}
        onFind={() => router.push("/dashboard#overview")}
        onToggleSidebar={setSidebarOpen}
      />
      <div className="dash-column">
        <DashboardTopbar
          user={user}
          installations={installations}
          activeTab="projects"
          breadcrumbLabel={app ? app.name : "Project"}
          refreshing={false}
          onToggleSidebar={setSidebarOpen}
          onRefresh={() => undefined}
          onImportRepositories={() => router.push("/dashboard#repositories")}
          onLogout={handleLogout}
        />
        <main className="dash-main">
          {view.status === "loading" ? <DashboardLoading /> : null}
          {view.status === "signed-out" ? <DashboardSignedOut /> : null}
          {view.status === "error" ? <DashboardError onRetry={retry} /> : null}
          {view.status === "not-found" ? (
            <section className="dash-empty dash-empty-centered">
              <p className="dash-kicker">Project not found</p>
              <h1>This project is not in your workspace</h1>
              <p>It may have been deleted, or it belongs to another account. Your other projects are still available.</p>
              <Link href="/dashboard#projects" className="dash-button dash-button-primary">Back to projects</Link>
            </section>
          ) : null}

          {app ? (
            <>
              <Link href="/dashboard#projects" className="dash-back-link">
                <ArrowIcon className="h-3.5 w-3.5 dash-back-arrow" />Projects
              </Link>
              <header className="dash-project-head">
                <span className="dash-project-avatar" aria-hidden="true">{app.name.slice(0, 1).toUpperCase()}</span>
                <div className="dash-project-title">
                  <div className="dash-project-name-row">
                    <h1 title={app.name}>{app.name}</h1>
                    <span className="dash-badge">
                      {deployments.latest
                        ? deploymentStatusLabel(deployments.latest.status)
                        : app.status}
                    </span>
                  </div>
                  <p>
                    <span className="dash-mono">{app.slug}</span>
                    <span aria-hidden="true">·</span>
                    <GithubIcon className="h-3.5 w-3.5" />
                    <span>{app.github_full_name ?? "GitHub repository"}</span>
                    <span className="dash-mono">{app.git_branch}</span>
                  </p>
                </div>
                <DeployButton state={deployments} />
              </header>

              <nav className="dash-project-tabs" aria-label="Project">
                {tabs.map((tab) => (
                  <a
                    key={tab.id}
                    href={`#${tab.id}`}
                    aria-current={activeTab === tab.id ? "page" : undefined}
                    className={activeTab === tab.id ? "is-active" : ""}
                    onClick={(event) => { event.preventDefault(); changeProjectTab(tab.id); }}
                  >
                    {tab.label}
                  </a>
                ))}
              </nav>

              {activeTab === "overview" ? (
                <ProjectOverview
                  app={app}
                  deployments={deployments}
                  onOpenDeployments={() => changeProjectTab("deployments")}
                />
              ) : null}
              {activeTab === "deployments" ? <ProjectDeployments app={app} deployments={deployments} /> : null}
              {activeTab === "logs" ? <ProjectLogs app={app} deployments={deployments} /> : null}
              {activeTab === "settings" ? (
                <ProjectSettings app={app} onSaved={handleSettingsSaved} onSignedOut={handleSignedOut} />
              ) : null}
            </>
          ) : null}
        </main>
        <footer className="dash-footer">Jumpr shows only what already works — real deployments, real logs.</footer>
      </div>
    </div>
  );
}

