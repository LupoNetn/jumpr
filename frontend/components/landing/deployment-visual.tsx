const stages = [
  { label: "Your repo", note: "you pick it", x: "left-[3%]", y: "bottom-[19%] md:bottom-[13%]" },
  { label: "Build", note: "we build it", x: "left-[31%]", y: "top-[21%] md:top-[13%]" },
  { label: "Check", note: "is it up?", x: "left-[58%]", y: "top-[21%] md:top-[13%]" },
  { label: "Live", note: "link ready", x: "right-[2%]", y: "bottom-[19%] md:bottom-[13%]" },
] as const;

export function DeploymentVisual() {
  return (
    <div
      aria-label="Diagram of a repo being built, checked, and then going live"
      role="img"
      className="deep-surface relative min-h-[25rem] overflow-hidden rounded-[2rem] border border-deep-soft shadow-[var(--shadow)] md:min-h-[31rem]"
    >
      <div className="grid-field-deep absolute inset-0 opacity-80" />
      <div className="absolute -right-24 -top-28 h-72 w-72 rounded-full bg-accent/25 blur-3xl" />
      <div className="absolute -bottom-32 left-10 h-64 w-64 rounded-full bg-signal/20 blur-3xl" />

      <div className="absolute left-5 top-5 flex items-center gap-2 rounded-full border border-deep-text/15 bg-deep-text/5 px-3 py-1.5 font-mono text-[0.68rem] uppercase tracking-[0.14em] text-deep-muted backdrop-blur">
        <span className="relative flex h-2 w-2">
          <span className="pulse-ring absolute inline-flex h-full w-full rounded-full bg-accent" />
          <span className="relative inline-flex h-2 w-2 rounded-full bg-accent" />
        </span>
        How a deploy goes
      </div>

      <svg viewBox="0 0 900 360" className="absolute inset-x-0 top-1/2 h-[72%] w-full -translate-y-1/2" fill="none" aria-hidden="true">
        <path d="M54 282 C210 282 238 92 420 92 S650 282 846 282" stroke="rgba(240,238,221,0.28)" strokeWidth="1.5" strokeDasharray="5 8" />
        <path className="route-line" d="M54 282 C210 282 238 92 420 92 S650 282 846 282" stroke="var(--accent)" strokeWidth="3" strokeLinecap="round" />
        <circle cx="54" cy="282" r="7" fill="var(--signal)" />
        <circle cx="420" cy="92" r="7" fill="var(--deep)" stroke="var(--accent)" strokeWidth="3" />
        <circle cx="846" cy="282" r="9" fill="var(--accent)" stroke="var(--accent-ink)" strokeWidth="2" />
        <circle className="route-packet" r="7" fill="var(--accent)" stroke="var(--accent-ink)" strokeWidth="2">
          <animateMotion dur="5.6s" begin="1.1s" repeatCount="indefinite" path="M54 282 C210 282 238 92 420 92 S650 282 846 282" />
        </circle>
      </svg>

      {stages.map((stage) => (
        <div key={stage.label} className={`absolute ${stage.x} ${stage.y} max-w-28`}>
          <p className="font-mono text-[0.66rem] uppercase tracking-[0.15em] text-deep-muted">{stage.note}</p>
          <p className="mt-1 text-sm font-bold tracking-tight text-deep-text sm:text-base">{stage.label}</p>
        </div>
      ))}

      <div className="float-slow absolute bottom-5 left-[18%] hidden rounded-2xl border border-deep-text/12 bg-deep-soft/90 px-4 py-3 shadow-lg backdrop-blur lg:block">
        <p className="font-mono text-[0.65rem] uppercase tracking-[0.15em] text-deep-muted">The simple rule</p>
        <p className="mt-1 text-sm font-semibold text-deep-text">
          If it&apos;s broken, it doesn&apos;t replace the version that works.
        </p>
      </div>
      <div className="absolute bottom-5 right-5 rounded-full bg-accent px-3.5 py-2 font-mono text-[0.68rem] font-bold uppercase tracking-[0.13em] text-accent-ink">
        your link
      </div>
    </div>
  );
}
