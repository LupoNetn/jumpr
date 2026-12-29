import Link from "next/link";
import { ArrowIcon, CheckIcon, LockIcon } from "@/components/brand/icons";
import { Reveal } from "@/components/ui/reveal";

const accessRows = [
  ["Log in with GitHub", "Tells Jumpr who you are", "Name and email"],
  ["Connect your repos", "You pick which ones", "Only those repos"],
  ["Jumpr reads the code", "So it can build your app", "Read-only, always"],
] as const;

export function AccessSection() {
  return (
    <section id="access" className="relative scroll-mt-24 overflow-hidden py-24 md:py-36">
      <div className="pointer-events-none absolute -right-40 top-10 h-96 w-96 rounded-full bg-accent/15 blur-[110px]" />
      <div className="shell relative grid gap-12 lg:grid-cols-[0.9fr_1.1fr] lg:gap-20">
        <Reveal>
          <p className="eyebrow">Your GitHub, your call</p>
          <h2 className="section-title mt-5">
            Logging in doesn&apos;t hand over your code.
          </h2>
          <p className="mt-6 max-w-xl text-lg leading-8 text-muted">
            Signing in just tells Jumpr who you are. Connecting repos is a
            second step, and you pick them one by one. Jumpr reads code to
            build it. It never writes to your repos.
          </p>
          <Link href="/login" className="primary-button mt-9">
            Continue with GitHub <ArrowIcon />
          </Link>
        </Reveal>

        <Reveal delay={100}>
          <div className="deep-surface overflow-hidden rounded-[1.75rem] border border-deep-soft shadow-[var(--shadow)]">
            <div className="flex items-center justify-between border-b border-deep-text/12 px-6 py-5">
              <div className="flex items-center gap-3">
                <span className="grid h-10 w-10 place-items-center rounded-full bg-accent text-accent-ink">
                  <LockIcon />
                </span>
                <div>
                  <p className="font-bold tracking-tight text-deep-text">
                    What Jumpr can see
                  </p>
                  <p className="text-sm text-deep-muted">
                    Two steps. You control both.
                  </p>
                </div>
              </div>
              <span className="hidden rounded-full border border-deep-text/15 px-3 py-1 font-mono text-[0.65rem] uppercase tracking-[0.13em] text-deep-muted sm:block">
                Nothing extra
              </span>
            </div>
            <div>
              {accessRows.map(([name, purpose, scope]) => (
                <div
                  key={name}
                  className="grid gap-2 border-b border-deep-text/10 px-6 py-5 transition-colors last:border-b-0 hover:bg-deep-text/[0.04] sm:grid-cols-[1fr_1fr_auto] sm:items-center"
                >
                  <p className="font-semibold text-deep-text">{name}</p>
                  <p className="text-sm text-deep-muted">{purpose}</p>
                  <p className="flex items-center gap-1.5 text-sm font-medium text-deep-text">
                    <CheckIcon className="h-4 w-4 shrink-0 text-accent" /> {scope}
                  </p>
                </div>
              ))}
            </div>
          </div>
        </Reveal>
      </div>
    </section>
  );
}
