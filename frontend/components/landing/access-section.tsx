import Link from "next/link";
import { ArrowIcon, CheckIcon, LockIcon } from "@/components/brand/icons";
import { Reveal } from "@/components/ui/reveal";

const accessRows = [
  ["GitHub login", "Proves who you are", "Profile and email"],
  ["GitHub App", "Connects repositories", "Only repos you select"],
  ["Repository permission", "Lets Jumpr read code", "Contents, read-only"],
] as const;

export function AccessSection() {
  return (
    <section id="access" className="scroll-mt-24 py-24 md:py-36">
      <div className="shell grid gap-12 lg:grid-cols-[0.9fr_1.1fr] lg:gap-20">
        <Reveal>
          <p className="eyebrow">Access, separated</p>
          <h2 className="section-title mt-5">Login is not a blank cheque.</h2>
          <p className="mt-6 max-w-xl text-lg leading-8 text-muted">
            Signing in with GitHub identifies you. It does not hand Jumpr your
            repositories. Repo access comes later through a GitHub App installation
            where you choose exactly what Jumpr may read.
          </p>
          <Link href="/login" className="primary-button mt-9">
            Continue with GitHub <ArrowIcon />
          </Link>
        </Reveal>

        <Reveal delay={100}>
          <div className="overflow-hidden rounded-[1.75rem] border border-line bg-panel shadow-[var(--shadow)]">
            <div className="flex items-center justify-between border-b border-line px-6 py-5">
              <div className="flex items-center gap-3">
                <span className="grid h-10 w-10 place-items-center rounded-full bg-accent text-accent-ink">
                  <LockIcon />
                </span>
                <div>
                  <p className="font-bold tracking-tight">Permission boundary</p>
                  <p className="text-sm text-muted">Two steps, two different jobs</p>
                </div>
              </div>
              <span className="hidden rounded-full border border-line px-3 py-1 font-mono text-[0.65rem] uppercase tracking-[0.13em] text-muted sm:block">
                Least access
              </span>
            </div>
            <div>
              {accessRows.map(([name, purpose, scope]) => (
                <div key={name} className="grid gap-2 border-b border-line px-6 py-5 last:border-b-0 sm:grid-cols-[1fr_1fr_auto] sm:items-center">
                  <p className="font-semibold">{name}</p>
                  <p className="text-sm text-muted">{purpose}</p>
                  <p className="flex items-center gap-1.5 text-sm font-medium">
                    <CheckIcon className="h-4 w-4 shrink-0 text-accent-strong" /> {scope}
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
