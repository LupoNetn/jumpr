import { workflow } from "@/components/landing/data";
import { SectionHeading } from "@/components/landing/section-heading";
import { Reveal } from "@/components/ui/reveal";

export function WorkflowSection() {
  return (
    <section
      id="workflow"
      className="relative scroll-mt-24 bg-gradient-to-b from-transparent via-canvas-soft/45 to-transparent py-24 md:py-36"
    >
      <div className="shell">
        <SectionHeading
          eyebrow="How it works"
          title="Four steps. No mystery."
          body="Here's exactly what happens between picking a repo and getting a link. No black box, and no dashboard full of numbers we made up."
        />
        <div className="mt-14 border-t border-line md:mt-20">
          {workflow.map((step, index) => (
            <Reveal key={step.number} delay={index * 70}>
              <article className="group grid gap-5 border-b border-line py-8 transition-all duration-300 hover:bg-tint/70 md:grid-cols-[7rem_1fr_1fr_11rem] md:items-start md:px-5 md:py-10">
                <p className="font-mono text-sm font-bold text-signal transition-transform duration-300 group-hover:translate-x-1">
                  {step.number}
                </p>
                <h3 className="max-w-sm text-2xl font-bold tracking-[-0.035em] md:text-3xl">
                  {step.title}
                </h3>
                <p className="max-w-xl leading-7 text-muted">{step.body}</p>
                <p className="w-fit whitespace-nowrap rounded-full border border-line bg-sand/60 px-3 py-1.5 font-mono text-[0.68rem] font-semibold uppercase tracking-[0.13em] text-muted transition group-hover:border-accent-strong group-hover:bg-accent group-hover:text-accent-ink md:justify-self-end">
                  {step.detail}
                </p>
              </article>
            </Reveal>
          ))}
        </div>
      </div>
    </section>
  );
}
