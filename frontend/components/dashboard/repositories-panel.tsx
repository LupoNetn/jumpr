"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import { GithubIcon, RefreshIcon, SearchIcon } from "@/components/brand/icons";
import { RepositoryRow } from "@/components/dashboard/repository-row";
import type { GitHubRepository, JumprApp } from "@/lib/dashboard";
import { site } from "@/lib/site";

export type RepositoriesState =
  | { status: "idle" | "loading" }
  | { status: "error" }
  | { status: "ready"; repos: GitHubRepository[] };

type Props = {
  connected: boolean;
  state: RepositoriesState;
  refreshing: boolean;
  query: string;
  onQueryChange: (query: string) => void;
  onRefresh: () => void;
  apps: JumprApp[];
  onImport: (repo: GitHubRepository) => void;
  onOpenProjects: () => void;
};

export function RepositoriesPanel({ connected, state, refreshing, query, onQueryChange, onRefresh, apps, onImport, onOpenProjects }: Props) {
  const [account, setAccount] = useState("all");
  const searchRef = useRef<HTMLInputElement>(null);
  const repos = useMemo(() => state.status === "ready" ? state.repos : [], [state]);
  const accounts = useMemo(() => [...new Set(repos.map((repo) => repo.account_login))].sort(), [repos]);
  const visible = repos.filter((repo) => {
    const matchesAccount = account === "all" || repo.account_login === account;
    const needle = query.trim().toLowerCase();
    return matchesAccount && (!needle || [repo.full_name, repo.description ?? "", repo.language ?? ""].join(" ").toLowerCase().includes(needle));
  });

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "f") {
        event.preventDefault();
        searchRef.current?.focus();
        searchRef.current?.select();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  return (
    <section aria-labelledby="repositories-title">
      <div className="dash-page-head">
        <div>
          <h1 id="repositories-title">Repositories</h1>
          <p>Only repositories you selected on GitHub appear here.</p>
        </div>
        <div className="dash-head-actions">
          <a href={site.githubInstallUrl} className="dash-button">{connected ? "Manage access" : "Connect GitHub"}</a>
          {connected ? <button type="button" onClick={onRefresh} disabled={refreshing} className="dash-button dash-button-primary"><RefreshIcon className={`h-3.5 w-3.5 ${refreshing ? "dash-spin" : ""}`} />{refreshing ? "Refreshing" : "Refresh"}</button> : null}
        </div>
      </div>

      {!connected ? (
        <Empty title="Connect GitHub first" body="GitHub will ask which repositories Jumpr may access. Pick only the ones you want to deploy." action="Connect GitHub" />
      ) : state.status === "loading" || state.status === "idle" ? (
        <div aria-label="Loading repositories" className="dash-panel"><div className="dashboard-skeleton dash-skeleton-row" /><div className="dashboard-skeleton dash-skeleton-row" /><div className="dashboard-skeleton dash-skeleton-row" /></div>
      ) : state.status === "error" ? (
        <div role="alert" className="dash-empty">
          <h2>GitHub did not return your repositories</h2>
          <p>Your connection is still saved. Check the backend logs, then try again.</p>
          <button type="button" onClick={onRefresh} className="dash-button dash-button-primary">Try again</button>
        </div>
      ) : repos.length === 0 ? (
        <Empty title="No repositories selected" body="Your GitHub account is connected, but Jumpr has not been given access to any repository yet." action="Choose repositories" />
      ) : (
        <>
          <div className="dash-toolbar">
            <label className="dash-search">
              <SearchIcon className="h-4 w-4" />
              <span className="sr-only">Search repositories</span>
              <input ref={searchRef} value={query} onChange={(event) => onQueryChange(event.target.value)} type="search" placeholder="Search repositories…" />
              {query ? <button type="button" onClick={() => onQueryChange("")} aria-label="Clear search">×</button> : <kbd>⌘F</kbd>}
            </label>
            {accounts.length > 1 ? (
              <div aria-label="Filter by account" className="dash-segmented">
                {["all", ...accounts].map((value) => (
                  <button key={value} type="button" aria-pressed={account === value} onClick={() => setAccount(value)} className={account === value ? "is-active" : ""}>
                    {value === "all" ? "All accounts" : `@${value}`}
                  </button>
                ))}
              </div>
            ) : null}
            <p aria-live="polite" className="dash-count">{visible.length} of {repos.length}</p>
          </div>
          {visible.length ? (
            <ul className="dash-repo-list">{visible.map((repo) => <RepositoryRow key={`${repo.github_installation_id}-${repo.github_repo_id}`} repo={repo} imported={apps.some((app) => app.github_repo_id === repo.github_repo_id)} onImport={onImport} onOpenProjects={onOpenProjects} />)}</ul>
          ) : (
            <div className="dash-empty"><h2>No repositories match</h2><p>Try a different search or account.</p><button type="button" onClick={() => { onQueryChange(""); setAccount("all"); }} className="dash-button">Clear filters</button></div>
          )}
          <p className="dash-footnote">Import verifies the repository against your GitHub installation again before creating the app.</p>
        </>
      )}
    </section>
  );
}

function Empty({ title, body, action }: { title: string; body: string; action: string }) {
  return (
    <div className="dash-empty dash-empty-centered">
      <span className="dash-empty-icon"><GithubIcon className="h-5 w-5" /></span>
      <h2>{title}</h2><p>{body}</p>
      <a href={site.githubInstallUrl} className="dash-button dash-button-primary">{action}</a>
    </div>
  );
}
