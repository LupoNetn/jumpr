import Link from "next/link";
import { GithubIcon } from "@/components/brand/icons";
import { Logo } from "@/components/brand/logo";
import { ThemeToggle } from "@/components/theme/theme-toggle";
import { navItems, site } from "@/lib/site";

export function SiteHeader() {
  return (
    <header className="fixed inset-x-0 top-0 z-50 border-b border-line bg-[var(--header)] backdrop-blur-xl">
      <div className="shell flex h-[4.5rem] items-center justify-between gap-4">
        <Logo />
        <nav
          aria-label="Primary"
          className="hidden items-center gap-8 text-sm font-medium md:flex"
        >
          {navItems.map((item) => (
            <Link key={item.href} href={item.href} className="text-link">
              {item.label}
            </Link>
          ))}
          <a
            href={site.githubUrl}
            target="_blank"
            rel="noreferrer"
            className="text-link"
          >
            GitHub
          </a>
        </nav>
        <div className="flex items-center gap-2.5">
          <ThemeToggle />
          <Link
            href="/login"
            className="inline-flex h-10 items-center gap-2 rounded-full bg-accent px-4 text-sm font-bold text-accent-ink shadow-[0_10px_26px_rgba(140,200,40,0.35)] transition duration-200 hover:-translate-y-0.5"
          >
            <GithubIcon className="h-4 w-4" />
            Log in
          </Link>
        </div>
      </div>
    </header>
  );
}
