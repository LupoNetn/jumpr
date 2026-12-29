import { principles } from "@/components/landing/data";
import { SectionHeading } from "@/components/landing/section-heading";
import { Reveal } from "@/components/ui/reveal";

export function PrinciplesSection() {
  return (
    <section id="principles" className="scroll-mt-24 bg-ink py-24 text-canvas md:py-36">
      <div className="shell">
        <div className="[&_.eyebrow]:text-canvas/60 [&_p]:text-canvas/65">
          <SectionHeading
            eyebrow="Operating principles"
            title="Built like infrastructure, not theatre."
            body="The interface can be beautiful without inventing certainty. These are the rules shaping Jumpr while the platform is built in the open."
          />
        </div>
        <div className="mt-14 grid gap-px overflow-hidden rounded-[1.75rem] border border-canvas/15 bg-canvas/15 md:mt-20 md:grid-cols-2">
          {principles.map((principle, index) => (
            <Reveal key={principle.title} delay={index * 70} className="bg-ink">
              <article className="group h-full min-h-64 p-7 transition-colors hover:bg-canvas/[0.045] md:p-10">
                <div className="flex items-center justify-between">
                  <span className="font-mono text-xs font-bold text-signal">0{index + 1}</span>
                  <span className="h-2 w-2 rounded-full bg-signal transition-transform group-hover:scale-150" />
                </div>
                <h3 className="mt-14 max-w-md text-3xl font-bold tracking-[-0.04em]">{principle.title}</h3>
                <p className="mt-4 max-w-lg leading-7 text-canvas/65">{principle.body}</p>
              </article>
            </Reveal>
          ))}
        </div>
      </div>
    </section>
  );
}
