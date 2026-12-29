export function AuthVisual() {
  return (
    <div
      aria-hidden="true"
      className="deep-surface relative hidden min-h-[42rem] overflow-hidden rounded-[2rem] border border-deep-soft shadow-[var(--shadow)] lg:block"
    >
      <div className="grid-field-deep absolute inset-0 opacity-70" />
      <div className="absolute -left-24 top-24 h-72 w-72 rounded-full bg-accent/25 blur-3xl" />
      <div className="absolute -bottom-28 right-0 h-72 w-72 rounded-full bg-signal/20 blur-3xl" />
      <div className="relative flex h-full flex-col justify-between p-10">
        <p className="font-mono text-xs uppercase tracking-[0.17em] text-deep-muted">
          Log in first. Connect repos after.
        </p>
        <div>
          <svg viewBox="0 0 560 260" className="w-full" fill="none">
            <path
              d="M28 218C150 218 178 54 292 54C392 54 420 176 532 176"
              stroke="rgba(240,238,221,0.28)"
              strokeDasharray="5 8"
            />
            <path
              className="route-line"
              d="M28 218C150 218 178 54 292 54C392 54 420 176 532 176"
              stroke="var(--accent)"
              strokeWidth="3"
              strokeLinecap="round"
            />
            <circle cx="28" cy="218" r="8" fill="var(--signal)" />
            <circle
              cx="292"
              cy="54"
              r="8"
              fill="var(--deep)"
              stroke="var(--accent)"
              strokeWidth="3"
            />
            <circle cx="532" cy="176" r="10" fill="var(--accent)" />
            <circle
              className="route-packet"
              r="6"
              fill="var(--accent)"
              stroke="var(--accent-ink)"
              strokeWidth="2"
            >
              <animateMotion
                dur="5.6s"
                begin="1.1s"
                repeatCount="indefinite"
                path="M28 218C150 218 178 54 292 54C392 54 420 176 532 176"
              />
            </circle>
          </svg>
          <div className="mb-8 mt-4 flex justify-between font-mono text-[0.68rem] uppercase tracking-[0.14em] text-deep-muted">
            <span>You log in</span>
            <span>You pick repos</span>
            <span>Your app goes live</span>
          </div>
        </div>
        <div>
          <p className="max-w-lg text-4xl font-bold leading-[1.02] tracking-[-0.045em] text-deep-text">
            You choose what Jumpr can see. Nothing else.
          </p>
          <p className="mt-5 max-w-md leading-7 text-deep-muted">
            Logging in and connecting code are two different things here. We
            keep them that way on purpose.
          </p>
        </div>
      </div>
    </div>
  );
}
