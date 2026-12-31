import { Suspense } from "react";
import type { Metadata } from "next";
import { ProjectShell } from "@/components/project/project-shell";

export const metadata: Metadata = {
  title: "Project",
  description: "Project overview, deployments, logs, and settings in Jumpr.",
};

async function ProjectRoute({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return <ProjectShell appId={id} />;
}

export default function ProjectPage({ params }: { params: Promise<{ id: string }> }) {
  return (
    <Suspense fallback={null}>
      <ProjectRoute params={params} />
    </Suspense>
  );
}
