import { AccessSection } from "@/components/landing/access-section";
import { CtaSection } from "@/components/landing/cta-section";
import { Hero } from "@/components/landing/hero";
import { PrinciplesSection } from "@/components/landing/principles-section";
import { Ticker } from "@/components/landing/ticker";
import { WorkflowSection } from "@/components/landing/workflow-section";
import { SiteFooter } from "@/components/layout/site-footer";
import { SiteHeader } from "@/components/layout/site-header";

export default function Home() {
  return (
    <>
      <SiteHeader />
      <main>
        <Hero />
        <Ticker />
        <WorkflowSection />
        <PrinciplesSection />
        <AccessSection />
        <CtaSection />
      </main>
      <SiteFooter />
    </>
  );
}
