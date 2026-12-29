const stages = [
  { label: "Repository", note: "selected", x: "left-[3%]", y: "bottom-[19%] md:bottom-[13%]" },
  { label: "Build", note: "isolated", x: "left-[31%]", y: "top-[21%] md:top-[13%]" },
  { label: "Health", note: "verified", x: "left-[58%]", y: "top-[21%] md:top-[13%]" },
  { label: "Live route", note: "healthy only", x: "right-[2%]", y: "bottom-[19%] md:bottom-[13%]" },
] as const;

export function DeploymentVisual() {
  return (
    <div
      aria-label="Abstract diagram of a repository moving through build and health checks before receiving live traffic"
      role="img"
      className="relative min-h-[25rem] overflow-hidden rounded-[2rem] border border-line bg-panel shadow-[var(--shadow)] md:min-h-[31rem]"
    >
      <div className="grid-field absolute inset-0 opacity-80" />
      <div className="absolute -right-24 -top-28 h-72 w-72 rounded-full bg-accent/25 blur-3xl" />
      <div className="absolute -bottom-32 left-10 h-64 w-64 rounded-full bg-signal/20 blur-3xl" />

      <div className="absolute left-5 top-5 flex items-center gap-2 rounded-full border border-line bg-panel/85 px-3 py-1.5 font-mono text-[0.68rem] uppercase tracking-[0.14em] text-muted backdrop-blur">
        <span className="relative flex h-2 w-2">
          <span className="pulse-ring absolute inline-flex h-full w-full rounded-full bg-accent-strong" />
          <span className="relative inline-flex h-2 w-2 rounded-full bg-accent-strong" />
        </span>
        Deployment path
      </div>

      <svg viewBox="0 0 900 360" className="absolute inset-x-0 top-1/2 h-[72%] w-full -translate-y-1/2" fill="none" aria-hidden="true">
        <path d="M54 282 C210 282 238 92 420 92 S650 282 846 282" stroke="var(--line-strong)" strokeWidth="1.5" strokeDasharray="5 8" />
        <path className="route-line" d="M54 282 C210 282 238 92 420 92 S650 282 846 282" stroke="var(--accent-strong)" strokeWidth="3" strokeLinecap="round" />
        <circle cx="54" cy="282" r="7" fill="var(--signal)" />
        <circle cx="420" cy="92" r="7" fill="var(--panel)" stroke="var(--accent-strong)" strokeWidth="3" />
        <circle cx="846" cy="282" r="9" fill="var(--accent)" stroke="var(--accent-ink)" strokeWidth="2" />
        <circle className="route-packet" r="7" fill="var(--accent)" stroke="var(--accent-ink)" strokeWidth="2">
          <animateMotion dur="5.6s" begin="1.1s" repeatCount="indefinite" path="M54 282 C210 282 238 92 420 92 S650 282 846 282" />
        </circle>
      </svg>

      {stages.map((stage) => (
        <div key={stage.label} className={`absolute ${stage.x} ${stage.y} max-w-28`}>
          <p className="font-mono text-[0.66rem] uppercase tracking-[0.15em] text-muted">{stage.note}</p>
          <p className="mt-1 text-sm font-bold tracking-tight sm:text-base">{stage.label}</p>
        </div>
      ))}

      <div className="float-slow absolute bottom-5 left-[18%] hidden lg:block rounded-2xl border border-line bg-panel-strong/90 px-4 py-3 shadow-lg backdrop-blur ">
        <p className="font-mono text-[0.65rem] uppercase tracking-[0.15em] text-muted">Release rule</p>
        <p className="mt-1 text-sm font-semibold">No health, no traffic.</p>
      </div>
      <div className="absolute bottom-5 right-5 rounded-full bg-ink px-3.5 py-2 font-mono text-[0.68rem] font-semibold uppercase tracking-[0.13em] text-canvas">
        jumpr route
      </div>
    </div>
  );
}
