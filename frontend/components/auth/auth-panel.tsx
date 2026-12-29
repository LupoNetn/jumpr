import { CheckIcon, GithubIcon, LockIcon } from "@/components/brand/icons";
import { site } from "@/lib/site";

const notes = [
  "GitHub shares your name and email, so Jumpr knows who you are.",
  "Your repos stay private until you connect them yourself.",
  "Jumpr never sees or asks for your GitHub password.",
] as const;

export function AuthPanel() {
  return (
    <section
      aria-labelledby="login-title"
      className="hero-enter mx-auto w-full max-w-xl"
    >
      <p className="eyebrow">Log in</p>
      <h1
        id="login-title"
        className="mt-6 text-5xl font-bold leading-[0.96] tracking-[-0.055em] md:text-7xl"
      >
        Your code&apos;s already on GitHub. Start there.
      </h1>
      <p className="mt-6 max-w-lg text-lg leading-8 text-muted">
        One click and you&apos;re in. Connecting repos comes after, and only
        the ones you pick.
      </p>

      <a
        href={site.githubAuthUrl}
        className="deep-surface group mt-10 flex min-h-16 w-full items-center justify-between rounded-2xl border border-deep-soft px-5 text-left shadow-[var(--shadow)] transition duration-300 hover:-translate-y-1 sm:px-6"
      >
        <span className="flex items-center gap-4">
          <span className="grid h-11 w-11 place-items-center rounded-xl bg-accent text-accent-ink">
            <GithubIcon className="h-6 w-6" />
          </span>
          <span>
            <span className="block font-bold text-deep-text">
              Continue with GitHub
            </span>
            <span className="mt-0.5 block text-sm text-deep-muted">
              GitHub handles the password part
            </span>
          </span>
        </span>
        <span
          aria-hidden="true"
          className="text-2xl text-accent transition-transform duration-300 group-hover:translate-x-1"
        >
          →
        </span>
      </a>

      <div className="tint-surface mt-8 rounded-3xl border border-line p-5 sm:p-6">
        <div className="flex items-center gap-3">
          <span className="grid h-9 w-9 place-items-center rounded-full bg-accent text-accent-ink">
            <LockIcon className="h-4.5 w-4.5" />
          </span>
          <h2 className="font-bold tracking-tight">Before you click</h2>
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
        GitHub will ask you to approve Jumpr first. You can undo that anytime
        in your GitHub settings.
      </p>
    </section>
  );
}
