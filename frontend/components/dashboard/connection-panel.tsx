import { ArrowIcon, CheckIcon, GithubIcon, LockIcon } from "@/components/brand/icons";
import type { GitHubInstallation } from "@/lib/dashboard";
import { site } from "@/lib/site";

function connectedDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return null;
  return new Intl.DateTimeFormat("en", {
    day: "numeric",
    month: "short",
    year: "numeric",
  }).format(date);
}

export function ConnectionPanel({
  installations,
}: {
  installations: GitHubInstallation[];
}) {
  const connected = installations.length > 0;

  return (
    <section
      aria-labelledby="github-connection-title"
      className="deep-surface overflow-hidden rounded-[1.75rem] border border-deep-soft p-6 shadow-[var(--shadow)] sm:p-8"
    >
      <div className="flex flex-col gap-8 lg:flex-row lg:items-end lg:justify-between">
        <div className="max-w-2xl">
          <div className="flex items-center gap-3">
            <span className="grid h-11 w-11 place-items-center rounded-2xl bg-accent text-accent-ink">
              <GithubIcon className="h-6 w-6" />
            </span>
            <span
              className={`inline-flex items-center gap-2 rounded-full border px-3 py-1 text-xs font-bold ${
                connected
                  ? "border-accent/40 bg-accent/10 text-accent"
                  : "border-deep-text/15 text-deep-muted"
              }`}
            >
              <span
                className={`h-2 w-2 rounded-full ${connected ? "bg-accent" : "bg-signal"}`}
              />
              {connected ? "Connected" : "Not connected"}
            </span>
          </div>
          <h2
            id="github-connection-title"
            className="mt-6 text-3xl font-bold tracking-[-0.04em] text-deep-text sm:text-4xl"
          >
            {connected
              ? "GitHub is connected."
              : "Connect the repos Jumpr can deploy."}
          </h2>
          <p className="mt-3 max-w-xl leading-7 text-deep-muted">
            {connected
              ? "Jumpr can see only the repositories you selected on GitHub. You can change that selection whenever you want."
              : "GitHub will ask which repositories Jumpr may access. Pick only the ones you want to deploy. Nothing else is shared."}
          </p>

          {connected ? (
            <ul className="mt-6 grid gap-3 sm:grid-cols-2">
              {installations.map((installation) => {
                const date = connectedDate(installation.created_at);
                return (
                  <li
                    key={installation.id}
                    className="rounded-2xl border border-deep-text/10 bg-deep-text/[0.04] p-4"
                  >
                    <div className="flex items-center gap-2 font-bold text-deep-text">
                      <CheckIcon className="h-4 w-4 text-accent" />
                      <span className="truncate">@{installation.account_login}</span>
                    </div>
                    <p className="mt-1 text-sm text-deep-muted">
                      {installation.account_type}
                      {date ? ` · connected ${date}` : ""}
                    </p>
                  </li>
                );
              })}
            </ul>
          ) : (
            <p className="mt-6 flex items-start gap-2 text-sm leading-6 text-deep-muted">
              <LockIcon className="mt-0.5 h-4 w-4 shrink-0 text-accent" />
              Personal accounts work now. Organization installs are coming
              next.
            </p>
          )}
        </div>

        <a
          href={site.githubInstallUrl}
          className="group inline-flex min-h-14 shrink-0 items-center justify-center gap-3 rounded-full bg-accent px-6 font-bold text-accent-ink shadow-[0_16px_40px_rgba(140,200,40,0.32)] transition hover:-translate-y-0.5"
        >
          <GithubIcon className="h-5 w-5" />
          {connected ? "Manage GitHub access" : "Connect GitHub"}
          <ArrowIcon className="h-4 w-4 transition-transform group-hover:translate-x-1" />
        </a>
      </div>
    </section>
  );
}
