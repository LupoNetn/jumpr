import { CheckIcon, GithubIcon, LockIcon } from "@/components/brand/icons";
import { site } from "@/lib/site";

const notes = [
  "Login reads your GitHub profile and email.",
  "Repository access is separate and selected by you.",
  "Jumpr never asks for your GitHub password.",
] as const;

export function AuthPanel() {
  return (
    <section aria-labelledby="login-title" className="hero-enter mx-auto w-full max-w-xl">
      <p className="eyebrow">Welcome to Jumpr</p>
      <h1 id="login-title" className="mt-6 text-5xl font-bold leading-[0.96] tracking-[-0.055em] md:text-7xl">
        Start where your code already lives.
      </h1>
      <p className="mt-6 max-w-lg text-lg leading-8 text-muted">
        Continue with GitHub to create your Jumpr session. Repository connection
        comes after login, when you choose what Jumpr may access.
      </p>

      <a
        href={site.githubAuthUrl}
        className="group mt-10 flex min-h-16 w-full items-center justify-between rounded-2xl bg-ink px-5 text-left text-canvas shadow-[var(--shadow)] transition hover:-translate-y-1 sm:px-6"
      >
        <span className="flex items-center gap-4">
          <span className="grid h-11 w-11 place-items-center rounded-xl bg-canvas text-ink">
            <GithubIcon className="h-6 w-6" />
          </span>
          <span>
            <span className="block font-bold">Continue with GitHub</span>
            <span className="mt-0.5 block text-sm text-canvas/60">Secure authorization on GitHub</span>
          </span>
        </span>
        <span aria-hidden="true" className="text-2xl transition-transform group-hover:translate-x-1">→</span>
      </a>

      <div className="mt-8 rounded-3xl border border-line bg-panel/80 p-5 backdrop-blur sm:p-6">
        <div className="flex items-center gap-3">
          <span className="grid h-9 w-9 place-items-center rounded-full bg-accent text-accent-ink">
            <LockIcon className="h-4.5 w-4.5" />
          </span>
          <h2 className="font-bold tracking-tight">What this permission means</h2>
        </div>
        <ul className="mt-5 grid gap-3 text-sm leading-6 text-muted">
          {notes.map((note) => (
            <li key={note} className="flex gap-2.5">
              <CheckIcon className="mt-1 h-4 w-4 shrink-0 text-accent-strong" />
              <span>{note}</span>
            </li>
          ))}
        </ul>
      </div>

      <p className="mt-7 text-sm leading-6 text-muted">
        By continuing, GitHub will ask you to authorize Jumpr. You can revoke
        that authorization from your GitHub settings at any time.
      </p>
    </section>
  );
}
