"use client";

import { useCallback, useEffect, useState } from "react";
import { CheckIcon } from "@/components/brand/icons";
import { ConnectionPanel } from "@/components/dashboard/connection-panel";
import { DashboardHeader } from "@/components/dashboard/dashboard-header";
import {
  DashboardError,
  DashboardLoading,
  DashboardSignedOut,
} from "@/components/dashboard/dashboard-state";
import { ProjectsPanel } from "@/components/dashboard/projects-panel";
import {
  fetchDashboard,
  type DashboardResult,
} from "@/lib/dashboard";

type ViewState =
  | { status: "loading" }
  | { status: "error" }
  | DashboardResult;

export function DashboardShell() {
  const [view, setView] = useState<ViewState>({ status: "loading" });
  const [justConnected, setJustConnected] = useState(false);
  const [attempt, setAttempt] = useState(0);

  const retry = useCallback(() => {
    setView({ status: "loading" });
    setAttempt((value) => value + 1);
  }, []);

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    if (params.get("github") === "connected") {
      setJustConnected(true);
      params.delete("github");
      const query = params.toString();
      window.history.replaceState(
        null,
        "",
        `${window.location.pathname}${query ? `?${query}` : ""}${window.location.hash}`,
      );
    }
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    fetchDashboard(controller.signal)
      .then(setView)
      .catch((error: unknown) => {
        if (error instanceof DOMException && error.name === "AbortError") return;
        setView({ status: "error" });
      });
    return () => controller.abort();
  }, [attempt]);

  const user = view.status === "ready" ? view.user : null;
  const connected = view.status === "ready" && view.installations.length > 0;

  return (
    <div className="relative min-h-screen overflow-hidden">
      <div className="grid-field pointer-events-none absolute inset-x-0 top-0 h-[34rem]" />
      <div className="pointer-events-none absolute right-0 top-24 h-80 w-80 rounded-full bg-accent/20 blur-3xl" />
      <DashboardHeader user={user} />
      <main className="shell relative py-10 sm:py-14">
        {view.status === "loading" ? <DashboardLoading /> : null}
        {view.status === "signed-out" ? <DashboardSignedOut /> : null}
        {view.status === "error" ? <DashboardError onRetry={retry} /> : null}
        {view.status === "ready" ? (
          <div id="overview" className="scroll-mt-36">
            {justConnected ? (
              <div
                role="status"
                className="mb-6 flex items-center gap-3 rounded-2xl border border-accent-strong/30 bg-tint px-5 py-4 font-semibold"
              >
                <span className="grid h-8 w-8 shrink-0 place-items-center rounded-full bg-accent text-accent-ink">
                  <CheckIcon />
                </span>
                GitHub connected. Your selected repositories are now available
                to Jumpr.
              </div>
            ) : null}

            <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
              <div>
                <p className="eyebrow">Overview</p>
                <h1 className="mt-3 text-4xl font-bold tracking-[-0.05em] sm:text-5xl">
                  {connected ? "You are set up." : "One step to your first deploy."}
                </h1>
                <p className="mt-3 max-w-2xl leading-7 text-muted">
                  Signed in as @{view.user.github_login}.{" "}
                  {connected
                    ? "Manage which repositories Jumpr can access, then watch this space for project creation."
                    : "Connect GitHub and choose the repositories Jumpr may deploy."}
                </p>
              </div>
            </div>

            <div className="grid gap-10">
              <ConnectionPanel installations={view.installations} />
              <ProjectsPanel connected={connected} />
            </div>
          </div>
        ) : null}
      </main>
      <footer className="shell relative border-t border-line py-6 text-sm text-muted">
        Jumpr is still being built. This dashboard only shows what already
        works.
      </footer>
    </div>
  );
}
