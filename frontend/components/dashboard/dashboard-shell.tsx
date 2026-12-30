"use client";

import { useCallback, useEffect, useRef, useState, useSyncExternalStore } from "react";
import { CheckIcon } from "@/components/brand/icons";
import { DashboardHeader, type DashboardTab } from "@/components/dashboard/dashboard-header";
import { DashboardError, DashboardLoading, DashboardSignedOut } from "@/components/dashboard/dashboard-state";
import { OverviewPanel } from "@/components/dashboard/overview-panel";
import { ProjectsPanel } from "@/components/dashboard/projects-panel";
import { RepositoriesPanel, type RepositoriesState } from "@/components/dashboard/repositories-panel";
import { fetchDashboard, fetchRepositories, logout, type DashboardResult } from "@/lib/dashboard";

type ViewState = { status: "loading" } | { status: "error" } | DashboardResult;
const validTabs: DashboardTab[] = ["overview", "repositories", "projects"];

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
  const [refreshing, setRefreshing] = useState(false);
  const justConnected = useSyncExternalStore(subscribeToHash, connectedFromUrl, () => false);
  const [attempt, setAttempt] = useState(0);
  const activeTab = useSyncExternalStore(subscribeToHash, tabFromHash, () => "overview" as DashboardTab);
  const repoRequest = useRef<AbortController | null>(null);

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

  const retry = useCallback(() => { setView({ status: "loading" }); setRepositories({ status: "idle" }); setAttempt((v) => v + 1); }, []);
  const changeTab = useCallback((tab: DashboardTab) => {
    window.history.pushState(null, "", `#${tab}`);
    window.dispatchEvent(new HashChangeEvent("hashchange"));
    window.scrollTo({ top: 0, behavior: "smooth" });
  }, []);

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
        if (result.status === "ready") void loadRepositories(result.installations.length > 0);
      })
      .catch((error: unknown) => {
        if (error instanceof DOMException && error.name === "AbortError") return;
        setView({ status: "error" });
      });
    return () => controller.abort();
  }, [attempt, loadRepositories]);

  const user = view.status === "ready" ? view.user : null;
  const connected = view.status === "ready" && view.installations.length > 0;
  const handleLogout = async () => {
    try { await logout(); } finally { setView({ status: "signed-out" }); setRepositories({ status: "idle" }); }
  };

  return (
    <div className="relative min-h-screen overflow-hidden">
      <div className="grid-field pointer-events-none absolute inset-x-0 top-0 h-[30rem]" />
      <div className="pointer-events-none absolute right-0 top-24 h-80 w-80 rounded-full bg-accent/20 blur-3xl" />
      <DashboardHeader user={user} activeTab={activeTab} onTabChange={changeTab} onLogout={handleLogout} />
      <main className="shell relative py-9 sm:py-12">
        {view.status === "loading" ? <DashboardLoading /> : null}
        {view.status === "signed-out" ? <DashboardSignedOut /> : null}
        {view.status === "error" ? <DashboardError onRetry={retry} /> : null}
        {view.status === "ready" ? (
          <>
            {justConnected ? (
              <div role="status" className="mb-7 flex items-center gap-3 rounded-2xl border border-accent-strong/30 bg-tint px-5 py-4 font-semibold">
                <span className="grid h-8 w-8 shrink-0 place-items-center rounded-full bg-accent text-accent-ink"><CheckIcon /></span>
                GitHub connected. Loading the repositories you selected.
              </div>
            ) : null}
            {activeTab === "overview" ? <OverviewPanel user={view.user} installations={view.installations} repositories={repositories} onOpenRepositories={() => changeTab("repositories")} onOpenProjects={() => changeTab("projects")} /> : null}
            {activeTab === "repositories" ? <RepositoriesPanel connected={connected} state={repositories} refreshing={refreshing} onRefresh={() => void loadRepositories(connected)} /> : null}
            {activeTab === "projects" ? <ProjectsPanel connected={connected} onOpenRepositories={() => changeTab("repositories")} /> : null}
          </>
        ) : null}
      </main>
      <footer className="shell relative border-t border-line py-6 text-sm text-muted">Jumpr shows only what already works. Project creation and deploys come next.</footer>
    </div>
  );
}
