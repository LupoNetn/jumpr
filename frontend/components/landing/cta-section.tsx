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
          <div className="cta-surface relative overflow-hidden rounded-[2rem] px-6 py-16 text-accent-ink shadow-[var(--shadow)] md:px-14 md:py-24">
            <div className="grid-field absolute inset-0 opacity-45" />
            <LogoMark className="absolute -right-8 -top-8 h-44 w-44 rotate-6 opacity-20 md:h-64 md:w-64" />
            <div className="relative max-w-3xl">
              <p className="font-mono text-xs font-bold uppercase tracking-[0.17em]">
                Try it early
              </p>
              <h2 className="mt-5 text-5xl font-bold leading-[0.95] tracking-[-0.055em] md:text-7xl">
                Your next push could just be live.
              </h2>
              <p className="mt-6 max-w-2xl text-lg leading-8 text-accent-ink/75">
                Jumpr is still being built. The best way to follow along is
                from the inside, so sign in with GitHub and watch it take
                shape.
              </p>
              <div className="mt-9 flex flex-col gap-3 sm:flex-row">
                <Link
                  href="/login"
                  className="inline-flex min-h-[3.35rem] items-center justify-center gap-2 rounded-full bg-accent-ink px-6 font-semibold text-accent transition duration-200 hover:-translate-y-0.5 hover:shadow-xl"
                >
                  Continue with GitHub <ArrowIcon />
                </Link>
                <a
                  href={site.githubUrl}
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex min-h-[3.35rem] items-center justify-center gap-2 rounded-full border border-accent-ink/35 px-6 font-semibold transition duration-200 hover:-translate-y-0.5 hover:border-accent-ink hover:bg-accent-ink/5"
                >
                  Read the code <ArrowUpRightIcon />
                </a>
              </div>
            </div>
          </div>
        </Reveal>
      </div>
    </section>
  );
}
