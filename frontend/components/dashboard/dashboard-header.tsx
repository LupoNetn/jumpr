import Link from "next/link";
import { Logo } from "@/components/brand/logo";
import { ThemeToggle } from "@/components/theme/theme-toggle";
import type { DashboardUser } from "@/lib/dashboard";

export function DashboardHeader({ user }: { user: DashboardUser | null }) {
  const displayName = user?.name?.trim() || user?.github_login;

  return (
    <header className="sticky top-0 z-40 border-b border-line bg-[var(--header)] backdrop-blur-xl">
      <div className="shell flex h-16 items-center justify-between gap-4">
        <div className="flex min-w-0 items-center gap-5">
          <Logo />
          <span className="hidden h-6 w-px bg-line-strong sm:block" />
          <span className="hidden truncate text-sm font-semibold text-muted sm:block">
            Dashboard
          </span>
        </div>
        <div className="flex items-center gap-2.5">
          <ThemeToggle />
          {user ? (
            <div className="flex min-w-0 items-center gap-2.5 rounded-full border border-line bg-panel py-1 pl-1 pr-3">
              {user.avatar_url ? (
                // GitHub avatar URLs are user data, so this stays a plain image.
                // eslint-disable-next-line @next/next/no-img-element
                <img
                  src={user.avatar_url}
                  alt=""
                  className="h-8 w-8 rounded-full object-cover"
                />
              ) : (
                <span className="grid h-8 w-8 place-items-center rounded-full bg-accent text-xs font-black text-accent-ink">
                  {displayName?.slice(0, 1).toUpperCase()}
                </span>
              )}
              <span className="max-w-28 truncate text-sm font-bold sm:max-w-40">
                {displayName}
              </span>
            </div>
          ) : (
            <Link
              href="/login"
              className="inline-flex h-10 items-center rounded-full bg-accent px-4 text-sm font-bold text-accent-ink transition hover:-translate-y-0.5"
            >
              Log in
            </Link>
          )}
        </div>
      </div>
      <nav aria-label="Dashboard" className="shell flex gap-1 overflow-x-auto">
        <a
          href="#overview"
          className="border-b-2 border-ink px-3 py-3 text-sm font-bold"
        >
          Overview
        </a>
        <a
          href="#projects"
          className="border-b-2 border-transparent px-3 py-3 text-sm font-semibold text-muted transition hover:text-ink"
        >
          Projects
        </a>
      </nav>
    </header>
  );
}
