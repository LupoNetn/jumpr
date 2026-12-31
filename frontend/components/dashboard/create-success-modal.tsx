"use client";

import { useEffect, useRef } from "react";
import Link from "next/link";
import { CheckIcon, GithubIcon, RocketIcon } from "@/components/brand/icons";
import type { JumprApp } from "@/lib/dashboard";

export function CreateSuccessModal({ app, onClose }: { app: JumprApp; onClose: () => void }) {
  const deployRef = useRef<HTMLAnchorElement>(null);

  useEffect(() => {
    deployRef.current?.focus();
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  return (
    <div className="dash-modal-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
      <section className="dash-modal dash-success-modal" role="dialog" aria-modal="true" aria-labelledby="app-created-title">
        <div className="dash-success-body">
          <span className="dash-success-icon"><CheckIcon className="h-5 w-5" /></span>
          <p className="dash-kicker">Repository imported</p>
          <h2 id="app-created-title">App created</h2>
          <p className="dash-success-copy">
            <strong>{app.name}</strong> is ready in your workspace. It has not been deployed yet.
          </p>
          <dl className="dash-success-rows">
            <div><dt>Slug</dt><dd className="dash-mono">{app.slug}</dd></div>
            <div>
              <dt>Source</dt>
              <dd><GithubIcon className="h-3.5 w-3.5" />{app.github_full_name ?? "GitHub repository"}<span className="dash-mono">{app.git_branch}</span></dd>
            </div>
            <div><dt>Status</dt><dd><span className="dash-badge">{app.status}</span></dd></div>
          </dl>
          <p className="dash-success-note">Deploy now opens the project deployment view. The deploy engine is the next backend piece, so the button there stays honest until it is hooked up.</p>
        </div>
        <footer className="dash-modal-actions dash-success-actions">
          <Link href={`/dashboard/projects/${app.id}`} className="dash-button">View project</Link>
          <Link ref={deployRef} href={`/dashboard/projects/${app.id}#deployments`} className="dash-button dash-button-primary">
            <RocketIcon className="h-4 w-4" />Deploy now
          </Link>
        </footer>
      </section>
    </div>
  );
}
