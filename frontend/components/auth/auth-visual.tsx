export function AuthVisual() {
  return (
    <div aria-hidden="true" className="relative hidden min-h-[42rem] overflow-hidden rounded-[2rem] bg-ink text-canvas lg:block">
      <div className="grid-field absolute inset-0 opacity-70" />
      <div className="absolute -left-24 top-24 h-72 w-72 rounded-full bg-accent/30 blur-3xl" />
      <div className="absolute -bottom-28 right-0 h-72 w-72 rounded-full bg-signal/25 blur-3xl" />
      <div className="relative flex h-full flex-col justify-between p-10">
        <p className="font-mono text-xs uppercase tracking-[0.17em] text-canvas/55">
          Identity first / access second
        </p>
        <div>
          <svg viewBox="0 0 560 260" className="w-full" fill="none">
            <path d="M28 218C150 218 178 54 292 54C392 54 420 176 532 176" stroke="var(--line-strong)" strokeDasharray="5 8" />
            <path className="route-line" d="M28 218C150 218 178 54 292 54C392 54 420 176 532 176" stroke="var(--accent)" strokeWidth="3" strokeLinecap="round" />
            <circle cx="28" cy="218" r="8" fill="var(--signal)" />
            <circle cx="292" cy="54" r="8" fill="var(--ink)" stroke="var(--accent)" strokeWidth="3" />
            <circle cx="532" cy="176" r="10" fill="var(--accent)" />
          </svg>
          <div className="mb-8 mt-4 flex justify-between font-mono text-[0.68rem] uppercase tracking-[0.14em] text-canvas/55">
            <span>GitHub identity</span>
            <span>Selected repos</span>
            <span>Healthy route</span>
          </div>
        </div>
        <div>
          <p className="max-w-lg text-4xl font-bold leading-[1.02] tracking-[-0.045em]">
            One identity. Selected repositories. No blank cheque.
          </p>
          <p className="mt-5 max-w-md leading-7 text-canvas/65">
            Login and repository access stay separate, so permission always has a visible edge.
          </p>
        </div>
      </div>
    </div>
  );
}
