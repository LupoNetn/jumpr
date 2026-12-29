import Link from "next/link";
import { ArrowIcon, ArrowUpRightIcon } from "@/components/brand/icons";
import { LogoMark } from "@/components/brand/logo";
import { Reveal } from "@/components/ui/reveal";
import { site } from "@/lib/site";

export function CtaSection() {
  return (
    <section className="pb-24 md:pb-36">
      <div className="shell">
        <Reveal>
          <div className="relative overflow-hidden rounded-[2rem] bg-accent px-6 py-16 text-accent-ink md:px-14 md:py-24">
            <div className="grid-field absolute inset-0 opacity-45" />
            <LogoMark className="absolute -right-8 -top-8 h-44 w-44 rotate-6 opacity-15 md:h-64 md:w-64" />
            <div className="relative max-w-3xl">
              <p className="font-mono text-xs font-bold uppercase tracking-[0.17em]">Start at the source</p>
              <h2 className="mt-5 text-5xl font-bold leading-[0.95] tracking-[-0.055em] md:text-7xl">
                Your next release deserves a landing strip.
              </h2>
              <p className="mt-6 max-w-2xl text-lg leading-8 text-accent-ink/75">
                Sign in with GitHub and follow Jumpr as the deployment path comes
                together, one verified piece at a time.
              </p>
              <div className="mt-9 flex flex-col gap-3 sm:flex-row">
                <Link href="/login" className="inline-flex min-h-[3.25rem] items-center justify-center gap-2 rounded-full bg-accent-ink px-6 font-semibold text-accent transition hover:-translate-y-0.5">
                  Continue with GitHub <ArrowIcon />
                </Link>
                <a href={site.githubUrl} target="_blank" rel="noreferrer" className="inline-flex min-h-[3.25rem] items-center justify-center gap-2 rounded-full border border-accent-ink/30 px-6 font-semibold transition hover:-translate-y-0.5 hover:border-accent-ink">
                  View the source <ArrowUpRightIcon />
                </a>
              </div>
            </div>
          </div>
        </Reveal>
      </div>
    </section>
  );
}
