import Link from "next/link";
import { GithubIcon } from "@/components/brand/icons";

export function DashboardLoading() {
  return (
    <div aria-label="Loading dashboard" className="dash-stack">
      <div className="dashboard-skeleton dash-skeleton-title" />
      <div className="dashboard-skeleton dash-skeleton-strip" />
      <div className="dashboard-skeleton dash-skeleton-list" />
    </div>
  );
}
export function DashboardSignedOut() {
  return (
    <section className="dash-empty dash-empty-centered">
      <span className="dash-empty-icon"><GithubIcon className="h-5 w-5" /></span>
      <h1>Log in to open your workspace</h1>
      <p>Your GitHub connection and repositories live behind your account.</p>
      <Link href="/login" className="dash-button dash-button-primary">Continue to log in</Link>
    </section>
  );
}
export function DashboardError({ onRetry }: { onRetry: () => void }) {
  return (
    <section className="dash-empty dash-empty-centered">
      <p className="dash-kicker">Backend unavailable</p>
      <h1>Jumpr could not reach its server</h1>
      <p>Check that the backend is running, then try again. Your GitHub connection has not been changed.</p>
      <button type="button" onClick={onRetry} className="dash-button dash-button-primary">Try again</button>
    </section>
  );
}
