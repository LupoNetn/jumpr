import { tickerItems } from "@/components/landing/data";

export function Ticker() {
  const repeated = [...tickerItems, ...tickerItems];
  return (
    <div
      aria-hidden="true"
      className="deep-surface mt-16 overflow-hidden border-y border-deep-soft py-4 md:mt-24"
    >
      <div className="ticker-track flex w-max items-center gap-8 pr-8">
        {repeated.map((item, index) => (
          <span
            key={`${item}-${index}`}
            className="flex items-center gap-8 font-mono text-xs font-semibold uppercase tracking-[0.17em] text-deep-muted"
          >
            {item} <span className="h-1.5 w-1.5 rounded-full bg-accent" />
          </span>
        ))}
      </div>
    </div>
  );
}
