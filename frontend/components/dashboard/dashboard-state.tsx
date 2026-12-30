import Link from "next/link";
import { GithubIcon } from "@/components/brand/icons";

export function DashboardLoading() {
  return (
    <div aria-label="Loading dashboard" className="grid gap-6">
      <div className="dashboard-skeleton h-10 w-64 rounded-full" />
      <div className="dashboard-skeleton h-72 rounded-[1.75rem]" />
      <div className="grid gap-4 md:grid-cols-3"><div className="dashboard-skeleton h-36 rounded-3xl" /><div className="dashboard-skeleton h-36 rounded-3xl" /><div className="dashboard-skeleton h-36 rounded-3xl" /></div>
    </div>
  );
}

export function DashboardSignedOut() {
  return (
    <section className="deep-surface mx-auto max-w-2xl rounded-[1.75rem] border border-deep-soft p-7 text-center shadow-[var(--shadow)] sm:p-10">
      <span className="mx-auto grid h-14 w-14 place-items-center rounded-2xl bg-accent text-accent-ink">
        <GithubIcon className="h-7 w-7" />
      </span>
      <h1 className="mt-6 text-4xl font-bold tracking-[-0.045em] text-deep-text">
        Log in to open your dashboard.
      </h1>
      <p className="mx-auto mt-3 max-w-md leading-7 text-deep-muted">
        Your projects and GitHub connection live behind your account.
      </p>
      <Link
        href="/login"
        className="mt-7 inline-flex min-h-12 items-center justify-center rounded-full bg-accent px-6 font-bold text-accent-ink transition hover:-translate-y-0.5"
      >
        Continue to log in
      </Link>
    </section>
  );
}

export function DashboardError({ onRetry }: { onRetry: () => void }) {
  return (
    <section className="mx-auto max-w-2xl rounded-[1.75rem] border border-line bg-panel p-7 text-center shadow-[var(--shadow)] sm:p-10">
      <p className="eyebrow justify-center">Backend unavailable</p>
      <h1 className="mt-5 text-4xl font-bold tracking-[-0.045em]">
        Jumpr could not reach its server.
      </h1>
      <p className="mx-auto mt-3 max-w-md leading-7 text-muted">
        Check that the backend is running, then try again. Your GitHub
        connection has not been changed.
      </p>
      <button type="button" onClick={onRetry} className="primary-button mt-7">
        Try again
      </button>
    </section>
  );
}
