import { principles } from "@/components/landing/data";
import { SectionHeading } from "@/components/landing/section-heading";
import { Reveal } from "@/components/ui/reveal";

export function PrinciplesSection() {
  return (
    <section
      id="principles"
      className="deep-surface relative scroll-mt-24 overflow-hidden border-y border-deep-soft py-24 md:py-36"
    >
      <div className="grid-field-deep pointer-events-none absolute inset-0 opacity-60" />
      <div className="shell relative">
        <div className="[&_.eyebrow]:text-deep-muted [&_p]:text-deep-muted">
          <SectionHeading
            eyebrow="How we're building it"
            title="No smoke. No mirrors."
            body="Jumpr is young, and we're building it in public. These are the rules we won't break while it grows."
          />
        </div>
        <div className="mt-14 grid gap-px overflow-hidden rounded-[1.75rem] border border-deep-text/12 bg-deep-text/12 shadow-[var(--shadow)] md:mt-20 md:grid-cols-2">
          {principles.map((principle, index) => (
            <Reveal key={principle.title} delay={index * 70} className="bg-deep">
              <article className="group h-full min-h-64 p-7 transition-colors duration-300 hover:bg-deep-soft md:p-10">
                <div className="flex items-center justify-between">
                  <span className="font-mono text-xs font-bold text-accent">
                    0{index + 1}
                  </span>
                  <span className="h-2 w-2 rounded-full bg-signal transition-transform duration-300 group-hover:scale-150" />
                </div>
                <h3 className="mt-14 max-w-md text-3xl font-bold tracking-[-0.04em] text-deep-text">
                  {principle.title}
                </h3>
                <p className="mt-4 max-w-lg leading-7 text-deep-muted">
                  {principle.body}
                </p>
              </article>
            </Reveal>
          ))}
        </div>
      </div>
    </section>
  );
}
