import Link from "next/link";
import { ArrowUpRightIcon } from "@/components/brand/icons";
import { Logo } from "@/components/brand/logo";
import { navItems, site } from "@/lib/site";

export function SiteFooter() {
  return (
    <footer className="deep-surface relative overflow-hidden border-t border-deep-soft">
      <div className="grid-field-deep pointer-events-none absolute inset-0 opacity-50" />
      <div className="shell relative py-14 md:py-20">
        <div className="grid gap-12 md:grid-cols-[1.35fr_0.65fr_0.65fr]">
          <div>
            <Logo />
            <p className="mt-6 max-w-md text-lg leading-8 text-deep-muted">
              Pick a repo, push code, get a link. Jumpr is a small deployment
              tool being built in the open.
            </p>
            <p className="mt-8 flex items-center gap-2 font-mono text-xs uppercase tracking-[0.16em] text-deep-muted">
              <span className="h-1.5 w-1.5 rounded-full bg-signal" />
              Still being built
            </p>
          </div>
          <nav aria-label="Explore" className="grid content-start gap-3">
            <p className="mb-2 font-mono text-xs uppercase tracking-[0.16em] text-deep-muted">
              Explore
            </p>
            {navItems.map((item) => (
              <Link
                key={item.href}
                href={item.href}
                className="deep-link w-fit font-medium"
              >
                {item.label}
              </Link>
            ))}
            <Link href="/login" className="deep-link w-fit font-medium">
              Log in
            </Link>
          </nav>
          <div className="grid content-start gap-3">
            <p className="mb-2 font-mono text-xs uppercase tracking-[0.16em] text-deep-muted">
              Project
            </p>
            <a
              href={site.githubUrl}
              target="_blank"
              rel="noreferrer"
              className="deep-link group inline-flex w-fit items-center gap-1.5 font-medium"
            >
              Source code
              <ArrowUpRightIcon className="h-4 w-4 shrink-0 transition-transform group-hover:-translate-y-0.5 group-hover:translate-x-0.5" />
            </a>
            <a
              href={`${site.githubUrl}/pulls`}
              target="_blank"
              rel="noreferrer"
              className="deep-link w-fit font-medium"
            >
              Pull requests
            </a>
            <a
              href={`${site.githubUrl}/issues`}
              target="_blank"
              rel="noreferrer"
              className="deep-link w-fit font-medium"
            >
              Issues
            </a>
          </div>
        </div>
        <div className="mt-14 flex flex-col gap-3 border-t border-deep-text/12 pt-6 text-sm text-deep-muted sm:flex-row sm:items-center sm:justify-between">
          <p>© Jumpr. Built in the open.</p>
          <p className="font-mono text-xs uppercase tracking-[0.14em]">
            Push code. See it live.
          </p>
        </div>
      </div>
    </footer>
  );
}
