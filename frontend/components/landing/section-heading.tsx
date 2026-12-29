import { Reveal } from "@/components/ui/reveal";

type SectionHeadingProps = {
  eyebrow: string;
  title: string;
  body: string;
};

export function SectionHeading({ eyebrow, title, body }: SectionHeadingProps) {
  return (
    <Reveal className="grid gap-6 md:grid-cols-[1.15fr_0.85fr] md:items-end">
      <div>
        <p className="eyebrow">{eyebrow}</p>
        <h2 className="section-title mt-5 max-w-3xl">{title}</h2>
      </div>
      <p className="max-w-xl text-lg leading-8 text-muted md:justify-self-end">{body}</p>
    </Reveal>
  );
}
