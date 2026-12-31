"use client";

import { useCallback, useEffect, useRef, useState, useSyncExternalStore } from "react";
import { CheckIcon } from "@/components/brand/icons";
import { DashboardSidebar, DashboardTopbar, type DashboardTab } from "@/components/dashboard/dashboard-header";
import { ConnectionPanel } from "@/components/dashboard/connection-panel";
import { DashboardError, DashboardLoading, DashboardSignedOut } from "@/components/dashboard/dashboard-state";
import { OverviewPanel } from "@/components/dashboard/overview-panel";
import { ProjectsPanel, type AppsState } from "@/components/dashboard/projects-panel";
import { CreateAppModal } from "@/components/dashboard/create-app-modal";
import { CreateSuccessModal } from "@/components/dashboard/create-success-modal";
import { RepositoriesPanel, type RepositoriesState } from "@/components/dashboard/repositories-panel";
import { fetchApps, fetchDashboard, fetchRepositories, logout, type DashboardResult, type GitHubRepository, type JumprApp } from "@/lib/dashboard";

type ViewState = { status: "loading" } | { status: "error" } | DashboardResult;
const validTabs: DashboardTab[] = ["overview", "repositories", "projects", "github"];

function tabFromHash(): DashboardTab {
  const value = window.location.hash.slice(1) as DashboardTab;
  return validTabs.includes(value) ? value : "overview";
}
let connectedSnapshot: boolean | null = null;
function connectedFromUrl() {
  if (connectedSnapshot === null) connectedSnapshot = new URLSearchParams(window.location.search).get("github") === "connected";
  return connectedSnapshot;
}
function subscribeToHash(onChange: () => void) {
  window.addEventListener("hashchange", onChange);
  return () => window.removeEventListener("hashchange", onChange);
}

export function DashboardShell() {
  const [view, setView] = useState<ViewState>({ status: "loading" });
  const [repositories, setRepositories] = useState<RepositoriesState>({ status: "idle" });
  const [apps, setApps] = useState<AppsState>({ status: "idle" });
  const [importRepo, setImportRepo] = useState<GitHubRepository | null>(null);
  const [createdApp, setCreatedApp] = useState<JumprApp | null>(null);
  const [refreshing, setRefreshing] = useState(false);
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [repoQuery, setRepoQuery] = useState("");
  const justConnected = useSyncExternalStore(subscribeToHash, connectedFromUrl, () => false);
  const [attempt, setAttempt] = useState(0);
  const activeTab = useSyncExternalStore(subscribeToHash, tabFromHash, () => "overview" as DashboardTab);
  const repoRequest = useRef<AbortController | null>(null);
  const appsRequest = useRef<AbortController | null>(null);

  const loadRepositories = useCallback(async (connected: boolean) => {
    if (!connected) { setRepositories({ status: "ready", repos: [] }); return; }
    repoRequest.current?.abort();
    const controller = new AbortController();
    repoRequest.current = controller;
    setRefreshing(true);
    setRepositories((current) => current.status === "ready" ? current : { status: "loading" });
    try {
      const repos = await fetchRepositories(controller.signal);
      setRepositories({ status: "ready", repos });
    } catch (error) {
      if (error instanceof DOMException && error.name === "AbortError") return;
      if (error instanceof Error && error.message === "signed-out") setView({ status: "signed-out" });
      else setRepositories({ status: "error" });
    } finally {
      if (repoRequest.current === controller) setRefreshing(false);
    }
  }, []);

  const loadApps = useCallback(async () => {
    appsRequest.current?.abort();
    const controller = new AbortController();
    appsRequest.current = controller;
    setApps((current) => current.status === "ready" ? current : { status: "loading" });
    try {
      setApps({ status: "ready", apps: await fetchApps(controller.signal) });
    } catch (error) {
      if (error instanceof DOMException && error.name === "AbortError") return;
      if (error instanceof Error && error.message === "signed-out") setView({ status: "signed-out" });
      else setApps({ status: "error" });
    }
  }, []);

  const retry = useCallback(() => { setView({ status: "loading" }); setRepositories({ status: "idle" }); setApps({ status: "idle" }); setAttempt((v) => v + 1); }, []);
  const changeTab = useCallback((tab: DashboardTab) => {
    window.history.pushState(null, "", `#${tab}`);
    window.dispatchEvent(new HashChangeEvent("hashchange"));
    window.scrollTo({ top: 0, behavior: "smooth" });
  }, []);

  const focusCommand = useCallback(() => {
    if (tabFromHash() !== "overview") changeTab("overview");
    window.setTimeout(() => document.getElementById("dash-command-input")?.focus(), 60);
  }, [changeTab]);

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
        event.preventDefault();
        focusCommand();
      }
      if (event.key === "Escape") setSidebarOpen(false);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [focusCommand]);

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    if (params.get("github") === "connected") {
      params.delete("github");
      const query = params.toString();
      window.history.replaceState(null, "", `${window.location.pathname}${query ? `?${query}` : ""}${window.location.hash}`);
    }
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    fetchDashboard(controller.signal)
      .then((result) => {
        setView(result);
        if (result.status === "ready") { void loadRepositories(result.installations.length > 0); void loadApps(); }
      })
      .catch((error: unknown) => {
        if (error instanceof DOMException && error.name === "AbortError") return;
        setView({ status: "error" });
      });
    return () => controller.abort();
  }, [attempt, loadApps, loadRepositories]);

  const user = view.status === "ready" ? view.user : null;
  const connected = view.status === "ready" && view.installations.length > 0;
  const handleLogout = async () => {
    try { await logout(); } finally { setView({ status: "signed-out" }); setRepositories({ status: "idle" }); setApps({ status: "idle" }); setImportRepo(null); setCreatedApp(null); }
  };

  const installations = view.status === "ready" ? view.installations : [];
  return (
    <div className="dashboard-app">
      <DashboardSidebar user={user} installations={installations} activeTab={activeTab} sidebarOpen={sidebarOpen} onTabChange={changeTab} onFind={focusCommand} onToggleSidebar={setSidebarOpen} />
      <div className="dash-column">
        <DashboardTopbar user={user} installations={installations} activeTab={activeTab} refreshing={refreshing} onToggleSidebar={setSidebarOpen} onRefresh={() => void loadRepositories(connected)} onImportRepositories={() => changeTab("repositories")} onLogout={handleLogout} />
        <main className="dash-main">
          {view.status === "loading" ? <DashboardLoading /> : null}
          {view.status === "signed-out" ? <DashboardSignedOut /> : null}
          {view.status === "error" ? <DashboardError onRetry={retry} /> : null}
          {view.status === "ready" ? (
            <>
              {justConnected ? (
                <div role="status" className="dash-banner">
                  <span className="dash-banner-icon"><CheckIcon /></span>
                  GitHub connected. Loading the repositories you selected.
                </div>
              ) : null}
              {activeTab === "overview" ? <OverviewPanel user={view.user} installations={view.installations} repositories={repositories} apps={apps} query={repoQuery} refreshing={refreshing} onQueryChange={setRepoQuery} onRefresh={() => void loadRepositories(connected)} onOpenRepositories={() => changeTab("repositories")} onOpenProjects={() => changeTab("projects")} onOpenGitHub={() => changeTab("github")} onImport={setImportRepo} /> : null}
              {activeTab === "repositories" ? <RepositoriesPanel connected={connected} state={repositories} refreshing={refreshing} query={repoQuery} onQueryChange={setRepoQuery} onRefresh={() => void loadRepositories(connected)} apps={apps.status === "ready" ? apps.apps : []} onImport={setImportRepo} /> : null}
              {activeTab === "projects" ? <ProjectsPanel connected={connected} apps={apps} onOpenRepositories={() => changeTab("repositories")} onRetry={() => void loadApps()} /> : null}
              {activeTab === "github" ? <ConnectionPanel installations={view.installations} repositories={repositories} /> : null}
            </>
          ) : null}
        </main>
        {importRepo ? (
          <CreateAppModal
            repo={importRepo}
            onClose={() => setImportRepo(null)}
            onCreated={(app: JumprApp) => {
              setApps((current) => ({ status: "ready", apps: [app, ...(current.status === "ready" ? current.apps.filter((item) => item.id !== app.id) : [])] }));
              setImportRepo(null);
              setCreatedApp(app);
            }}
          />
        ) : null}
        {createdApp ? <CreateSuccessModal app={createdApp} onClose={() => { setCreatedApp(null); changeTab("projects"); }} /> : null}
        <footer className="dash-footer">Jumpr shows only what already works — real deployments, real logs.</footer>
      </div>
    </div>
  );
}
