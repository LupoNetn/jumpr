"use client";

import { useMemo, useState } from "react";
import { GithubIcon } from "@/components/brand/icons";
import { RepositoryRow } from "@/components/dashboard/repository-row";
import type { GitHubRepository } from "@/lib/dashboard";
import { site } from "@/lib/site";

export type RepositoriesState =
  | { status: "idle" | "loading" }
  | { status: "error" }
  | { status: "ready"; repos: GitHubRepository[] };

type Props = {
  connected: boolean;
  state: RepositoriesState;
  refreshing: boolean;
  onRefresh: () => void;
};

export function RepositoriesPanel({ connected, state, refreshing, onRefresh }: Props) {
  const [query, setQuery] = useState("");
  const [account, setAccount] = useState("all");
  const repos = useMemo(() => state.status === "ready" ? state.repos : [], [state]);
  const accounts = useMemo(() => [...new Set(repos.map((repo) => repo.account_login))].sort(), [repos]);
  const visible = repos.filter((repo) => {
    const matchesAccount = account === "all" || repo.account_login === account;
    const needle = query.trim().toLowerCase();
    return matchesAccount && (!needle || [repo.full_name, repo.description ?? "", repo.language ?? ""].join(" ").toLowerCase().includes(needle));
  });

  return (
    <section aria-labelledby="repositories-title">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <p className="eyebrow">Repositories</p>
          <h1 id="repositories-title" className="mt-3 text-4xl font-bold tracking-[-0.05em] sm:text-5xl">Repos Jumpr can access</h1>
          <p className="mt-3 max-w-2xl leading-7 text-muted">Only repositories you selected on GitHub appear here. Change the selection on GitHub, then refresh.</p>
        </div>
        <div className="flex flex-wrap gap-2.5">
          <a href={site.githubInstallUrl} className="secondary-button !min-h-12">{connected ? "Manage access" : "Connect GitHub"}</a>
          {connected ? <button type="button" onClick={onRefresh} disabled={refreshing} className="primary-button !min-h-12 disabled:cursor-wait disabled:opacity-70">{refreshing ? "Refreshing…" : "Refresh repos"}</button> : null}
        </div>
      </div>

      {!connected ? (
        <Empty title="Connect GitHub first." body="GitHub will ask which repositories Jumpr may access. Pick only the ones you want to deploy." action="Connect GitHub" />
      ) : state.status === "loading" || state.status === "idle" ? (
        <div aria-label="Loading repositories" className="mt-8 grid gap-3">{[0,1,2].map((i) => <div key={i} className="dashboard-skeleton h-36 rounded-3xl" />)}</div>
      ) : state.status === "error" ? (
        <div role="alert" className="mt-8 rounded-3xl border border-signal/40 bg-panel p-7 sm:p-8">
          <h2 className="text-2xl font-bold">GitHub did not return your repositories.</h2>
          <p className="mt-2 leading-7 text-muted">Your connection is still saved. Check the backend logs, then try again.</p>
          <button type="button" onClick={onRefresh} className="primary-button mt-6">Try again</button>
        </div>
      ) : repos.length === 0 ? (
        <Empty title="No repositories selected." body="Your GitHub account is connected, but Jumpr has not been given access to any repository yet." action="Choose repositories" />
      ) : (
        <>
          <div className="mt-8 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <label className="relative block w-full max-w-md">
              <span className="sr-only">Search repositories</span>
              <input value={query} onChange={(event) => setQuery(event.target.value)} type="search" placeholder="Search repositories" className="h-12 w-full rounded-full border border-line bg-panel px-5 font-medium outline-none transition placeholder:text-muted focus:border-accent-strong" />
            </label>
            <p aria-live="polite" className="text-sm font-semibold text-muted">{visible.length} of {repos.length} {repos.length === 1 ? "repository" : "repositories"}</p>
          </div>
          {accounts.length > 1 ? (
            <div aria-label="Filter by account" className="mt-4 flex flex-wrap gap-2">
              {["all", ...accounts].map((value) => (
                <button key={value} type="button" aria-pressed={account === value} onClick={() => setAccount(value)} className={`rounded-full border px-4 py-2 text-sm font-bold transition ${account === value ? "border-ink bg-ink text-canvas" : "border-line bg-panel text-muted hover:text-ink"}`}>
                  {value === "all" ? "All accounts" : `@${value}`}
                </button>
              ))}
            </div>
          ) : null}
          {visible.length ? <ul className="mt-5 grid gap-3">{visible.map((repo) => <RepositoryRow key={`${repo.github_installation_id}-${repo.github_repo_id}`} repo={repo} />)}</ul> : (
            <div className="mt-5 rounded-3xl border border-line bg-panel p-8 text-center"><h2 className="text-xl font-bold">No repositories match.</h2><p className="mt-2 text-muted">Try a different search or account.</p></div>
          )}
          <p className="mt-5 text-sm leading-6 text-muted">Project creation is next. The disabled button is deliberate: Jumpr will not pretend a repo is deployable before that flow exists.</p>
        </>
      )}
    </section>
  );
}

function Empty({ title, body, action }: { title: string; body: string; action: string }) {
  return (
    <div className="deep-surface mt-8 rounded-[1.75rem] border border-deep-soft p-7 sm:p-10">
      <span className="grid h-12 w-12 place-items-center rounded-2xl bg-accent text-accent-ink"><GithubIcon className="h-6 w-6" /></span>
      <h2 className="mt-6 text-3xl font-bold tracking-tight text-deep-text">{title}</h2>
      <p className="mt-3 max-w-xl leading-7 text-deep-muted">{body}</p>
      <a href={site.githubInstallUrl} className="primary-button mt-7">{action}</a>
    </div>
  );
}
