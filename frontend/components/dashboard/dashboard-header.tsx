"use client";

import { useState } from "react";
import Link from "next/link";
import { Logo } from "@/components/brand/logo";
import { ThemeToggle } from "@/components/theme/theme-toggle";
import type { DashboardUser } from "@/lib/dashboard";

export type DashboardTab = "overview" | "repositories" | "projects";
const tabs: { id: DashboardTab; label: string }[] = [
  { id: "overview", label: "Overview" },
  { id: "repositories", label: "Repositories" },
  { id: "projects", label: "Projects" },
];

type Props = {
  user: DashboardUser | null;
  activeTab: DashboardTab;
  onTabChange: (tab: DashboardTab) => void;
  onLogout: () => void;
};

export function DashboardHeader({ user, activeTab, onTabChange, onLogout }: Props) {
  const displayName = user?.name?.trim() || user?.github_login;
  const [avatarFailed, setAvatarFailed] = useState(false);
  return (
    <header className="sticky top-0 z-40 border-b border-line bg-[var(--header)] backdrop-blur-xl">
      <div className="shell flex h-16 items-center justify-between gap-3">
        <div className="flex min-w-0 items-center gap-4">
          <Logo />
          <span className="hidden h-6 w-px bg-line-strong sm:block" />
          <span className="hidden truncate text-sm font-semibold text-muted sm:block">Dashboard</span>
        </div>
        <div className="flex items-center gap-2">
          <ThemeToggle />
          {user ? (
            <>
              <div className="hidden min-w-0 items-center gap-2.5 rounded-full border border-line bg-panel py-1 pl-1 pr-3 min-[480px]:flex">
                {user.avatar_url && !avatarFailed ? (
                  // eslint-disable-next-line @next/next/no-img-element
                  <img src={user.avatar_url} alt="" onError={() => setAvatarFailed(true)} className="h-8 w-8 rounded-full object-cover" />
                ) : <span className="grid h-8 w-8 place-items-center rounded-full bg-accent text-xs font-black text-accent-ink">{displayName?.slice(0, 1).toUpperCase()}</span>}
                <span className="max-w-36 truncate text-sm font-bold">{displayName}</span>
              </div>
              <button type="button" onClick={onLogout} className="h-10 rounded-full px-3 text-sm font-bold text-muted transition hover:bg-panel hover:text-ink">Log out</button>
            </>
          ) : <Link href="/login" className="inline-flex h-10 items-center rounded-full bg-accent px-4 text-sm font-bold text-accent-ink">Log in</Link>}
        </div>
      </div>
      <nav aria-label="Dashboard" className="shell flex gap-1 overflow-x-auto">
        {tabs.map((tab) => (
          <a key={tab.id} href={`#${tab.id}`} aria-current={activeTab === tab.id ? "page" : undefined} onClick={(event) => { event.preventDefault(); onTabChange(tab.id); }} className={`whitespace-nowrap border-b-2 px-3 py-3 text-sm transition ${activeTab === tab.id ? "border-ink font-bold" : "border-transparent font-semibold text-muted hover:text-ink"}`}>
            {tab.label}
          </a>
        ))}
      </nav>
    </header>
  );
}
