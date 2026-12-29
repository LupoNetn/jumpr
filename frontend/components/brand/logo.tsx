import Link from "next/link";

export function LogoMark({ className = "h-9 w-9" }: { className?: string }) {
  return (
    <span
      aria-hidden="true"
      className={`relative inline-grid shrink-0 place-items-center overflow-hidden rounded-[0.7rem] border border-deep-text/15 bg-deep text-accent ${className}`}
    >
      <svg viewBox="0 0 36 36" className="h-[78%] w-[78%]" fill="none">
        <path
          d="M7 27C13 27 15.5 22.5 18 17.5C20.2 13 22.4 9 28 9"
          stroke="currentColor"
          strokeWidth="3.4"
          strokeLinecap="round"
        />
        <path
          d="M24.5 9H28v3.5"
          stroke="currentColor"
          strokeWidth="3.4"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
        <circle cx="7" cy="27" r="2.3" fill="var(--signal)" />
      </svg>
    </span>
  );
}

export function Logo() {
  return (
    <Link href="/" className="group inline-flex items-center gap-2.5" aria-label="Jumpr home">
      <LogoMark />
      <span className="text-[1.35rem] font-bold tracking-[-0.045em]">jumpr</span>
      <span className="mb-3 h-1.5 w-1.5 rounded-full bg-signal transition-transform group-hover:scale-150" />
    </Link>
  );
}
