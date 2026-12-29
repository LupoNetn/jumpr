import { workflow } from "@/components/landing/data";
import { SectionHeading } from "@/components/landing/section-heading";
import { Reveal } from "@/components/ui/reveal";

export function WorkflowSection() {
  return (
    <section id="workflow" className="scroll-mt-24 py-24 md:py-36">
      <div className="shell">
        <SectionHeading
          eyebrow="The path"
          title="A deployment should have a shape."
          body="Not a black box, not a prayer, and not a dashboard full of decorative numbers. Jumpr follows one legible path from repository to route."
        />
        <div className="mt-14 border-t border-line md:mt-20">
          {workflow.map((step, index) => (
            <Reveal key={step.number} delay={index * 70}>
              <article className="group grid gap-5 border-b border-line py-8 transition-colors hover:bg-panel/55 md:grid-cols-[7rem_1fr_1fr_11rem] md:items-start md:px-5 md:py-10">
                <p className="font-mono text-sm font-semibold text-signal">{step.number}</p>
                <h3 className="max-w-sm text-2xl font-bold tracking-[-0.035em] md:text-3xl">{step.title}</h3>
                <p className="max-w-xl leading-7 text-muted">{step.body}</p>
                <p className="w-fit whitespace-nowrap rounded-full border border-line px-3 py-1.5 font-mono text-[0.68rem] font-semibold uppercase tracking-[0.13em] text-muted transition group-hover:border-accent-strong group-hover:text-ink md:justify-self-end">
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
