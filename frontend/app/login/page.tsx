import type { Metadata } from "next";
import Link from "next/link";
import { AuthPanel } from "@/components/auth/auth-panel";
import { AuthVisual } from "@/components/auth/auth-visual";
import { Logo } from "@/components/brand/logo";
import { ThemeToggle } from "@/components/theme/theme-toggle";

export const metadata: Metadata = {
  title: "Log in",
  description: "Log in to Jumpr with GitHub.",
};

export default function LoginPage() {
  return (
    <main className="relative min-h-screen overflow-hidden">
      <div className="grid-field pointer-events-none absolute inset-0" />
      <div className="glow-drift pointer-events-none absolute right-0 top-0 h-96 w-96 rounded-full bg-accent/25 blur-3xl" />
      <div className="pointer-events-none absolute -left-32 bottom-0 h-80 w-80 rounded-full bg-signal/15 blur-[100px]" />
      <header className="shell relative flex h-20 items-center justify-between">
        <Logo />
        <div className="flex items-center gap-3">
          <Link href="/" className="text-link hidden text-sm font-semibold sm:block">
            Back home
          </Link>
          <ThemeToggle />
        </div>
      </header>
      <div className="shell relative grid items-center gap-12 pb-16 pt-8 lg:grid-cols-[0.92fr_1.08fr] lg:pb-24 lg:pt-12">
        <AuthPanel />
        <AuthVisual />
      </div>
      <footer className="shell relative flex flex-col gap-2 border-t border-line py-6 text-sm text-muted sm:flex-row sm:justify-between">
        <p>Jumpr is still being built.</p>
        <Link href="/" className="text-link w-fit font-semibold">
          Back to the homepage
        </Link>
      </footer>
    </main>
  );
}
