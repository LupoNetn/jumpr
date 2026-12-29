import Link from "next/link";
import { ArrowUpRightIcon } from "@/components/brand/icons";
import { Logo } from "@/components/brand/logo";
import { navItems, site } from "@/lib/site";

export function SiteFooter() {
  return (
    <footer className="border-t border-line bg-canvas-soft/55">
      <div className="shell py-14 md:py-20">
        <div className="grid gap-12 md:grid-cols-[1.35fr_0.65fr_0.65fr]">
          <div>
            <Logo />
            <p className="mt-6 max-w-md text-lg leading-8 text-muted">
              A deployment platform for web services, built around selected GitHub
              repositories and releases that earn their traffic.
            </p>
            <p className="mt-8 font-mono text-xs uppercase tracking-[0.16em] text-muted">
              In active development
            </p>
          </div>
          <nav aria-label="Explore" className="grid content-start gap-3">
            <p className="mb-2 font-mono text-xs uppercase tracking-[0.16em] text-muted">Explore</p>
            {navItems.map((item) => (
              <Link key={item.href} href={item.href} className="w-fit text-link font-medium">
                {item.label}
              </Link>
            ))}
            <Link href="/login" className="w-fit text-link font-medium">Login</Link>
          </nav>
          <div className="grid content-start gap-3">
            <p className="mb-2 font-mono text-xs uppercase tracking-[0.16em] text-muted">Project</p>
            <a href={site.githubUrl} target="_blank" rel="noreferrer" className="group inline-flex w-fit items-center gap-1.5 font-medium">
              Source on GitHub
              <ArrowUpRightIcon className="h-4 w-4 shrink-0 transition-transform group-hover:-translate-y-0.5 group-hover:translate-x-0.5" />
            </a>
            <a href={`${site.githubUrl}/pulls`} target="_blank" rel="noreferrer" className="w-fit text-link font-medium">
              Pull requests
            </a>
            <a href={`${site.githubUrl}/issues`} target="_blank" rel="noreferrer" className="w-fit text-link font-medium">
              Issues
            </a>
          </div>
        </div>
        <div className="mt-14 flex flex-col gap-3 border-t border-line pt-6 text-sm text-muted sm:flex-row sm:items-center sm:justify-between">
          <p>© Jumpr. Built in the open.</p>
          <p className="font-mono text-xs uppercase tracking-[0.14em]">Push code. Watch it land.</p>
        </div>
      </div>
    </footer>
  );
}
