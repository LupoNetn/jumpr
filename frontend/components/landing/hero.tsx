import Link from "next/link";
import { ArrowIcon, CheckIcon } from "@/components/brand/icons";
import { DeploymentVisual } from "@/components/landing/deployment-visual";

const assurances = [
  "You choose the repos",
  "Broken deploys don't go live",
  "Every deploy has logs",
];

export function Hero() {
  return (
    <section className="relative overflow-hidden pt-36 md:pt-44">
      <div className="grid-field pointer-events-none absolute inset-0" />
      <div className="glow-drift pointer-events-none absolute left-1/2 top-0 h-[28rem] w-[46rem] -translate-x-1/2 rounded-full bg-accent/20 blur-[110px]" />
      <div className="pointer-events-none absolute -left-40 top-64 h-80 w-80 rounded-full bg-signal/15 blur-[100px]" />
      <div className="shell relative">
        <div className="hero-enter max-w-5xl">
          <p className="eyebrow">Still being built, in the open</p>
          <h1 className="display mt-7">
            Push code.
            <span className="block text-muted">
              See it{" "}
              <span className="relative inline-block text-ink">
                live.
                <span className="absolute -bottom-1 left-0 h-[0.09em] w-full rounded-full bg-accent" />
              </span>
            </span>
          </h1>
          <p className="mt-8 max-w-2xl text-lg leading-8 text-muted md:text-xl md:leading-9">
            Pick a GitHub repo. Jumpr builds your app, runs it, and gives you a
            link to share. If a deploy breaks, the version that works stays up.
          </p>
        </div>

        <div className="hero-enter-late mt-10 flex flex-col gap-3 sm:flex-row sm:items-center">
          <Link href="/login" className="primary-button">
            Start with GitHub <ArrowIcon />
          </Link>
          <Link href="#workflow" className="secondary-button">
            See how it works
          </Link>
          <ul className="flex flex-wrap gap-x-5 gap-y-2 pt-2 text-sm font-medium text-muted sm:ml-3 sm:pt-0">
            {assurances.map((item) => (
              <li key={item} className="flex items-center gap-1.5">
                <CheckIcon className="h-3.5 w-3.5 text-accent-strong" /> {item}
              </li>
            ))}
          </ul>
        </div>

        <div className="hero-enter-late mt-14 md:mt-20">
          <DeploymentVisual />
        </div>
      </div>
    </section>
  );
}
