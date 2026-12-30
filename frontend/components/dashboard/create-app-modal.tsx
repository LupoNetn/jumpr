"use client";

import { useEffect, useRef, useState } from "react";
import { CloseIcon, GithubIcon, LockIcon } from "@/components/brand/icons";
import { createApp, slugPreview, type GitHubRepository, type JumprApp } from "@/lib/dashboard";

type Props = {
  repo: GitHubRepository;
  onClose: () => void;
  onCreated: (app: JumprApp) => void;
};

function commandPlaceholders(language?: string | null) {
  switch ((language ?? "").toLowerCase()) {
    case "go":
      return { build: "go build -o app ./...", start: "./app" };
    case "typescript":
    case "javascript":
      return { build: "npm run build", start: "npm start" };
    case "python":
      return { build: "pip install -r requirements.txt", start: "python app.py" };
    case "rust":
      return { build: "cargo build --release", start: "./target/release/app" };
    default:
      return { build: "Build command", start: "Start command" };
  }
}

export function CreateAppModal({ repo, onClose, onCreated }: Props) {
  const [name, setName] = useState(repo.name);
  const [branch, setBranch] = useState(repo.default_branch || "main");
  const [rootDir, setRootDir] = useState(".");
  const [buildCommand, setBuildCommand] = useState("");
  const [startCommand, setStartCommand] = useState("");
  const [healthPath, setHealthPath] = useState("/health");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");
  const nameRef = useRef<HTMLInputElement>(null);
  const placeholders = commandPlaceholders(repo.language);

  useEffect(() => {
    nameRef.current?.focus();
    nameRef.current?.select();
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape" && !submitting) onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose, submitting]);

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    if (submitting) return;
    setSubmitting(true);
    setError("");
    try {
      const app = await createApp({
        github_installation_id: repo.github_installation_id,
        github_repo_id: repo.github_repo_id,
        name: name.trim(),
        git_branch: branch.trim(),
        root_dir: rootDir.trim() || ".",
        build_command: buildCommand.trim(),
        start_command: startCommand.trim(),
        health_path: healthPath.trim() || "/health",
      });
      onCreated(app);
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : "Could not create the app.");
      setSubmitting(false);
    }
  }

  return (
    <div className="dash-modal-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget && !submitting) onClose(); }}>
      <section className="dash-modal" role="dialog" aria-modal="true" aria-labelledby="create-app-title">
        <header className="dash-modal-head">
          <div>
            <p className="dash-kicker">Import repository</p>
            <h2 id="create-app-title">Create app</h2>
            <p className="dash-modal-repo">
              <GithubIcon className="h-3.5 w-3.5" />
              <span>{repo.full_name}</span>
              <span className="dash-badge">{repo.private ? <LockIcon className="h-3 w-3" /> : null}{repo.private ? "Private" : "Public"}</span>
              {repo.language ? <span>{repo.language}</span> : null}
            </p>
          </div>
          <button type="button" className="dash-icon-button" onClick={onClose} disabled={submitting} aria-label="Close create app">
            <CloseIcon className="h-4 w-4" />
          </button>
        </header>

        <form className="dash-modal-form" onSubmit={submit}>
          <label className="dash-field">
            <span>App name</span>
            <input ref={nameRef} value={name} onChange={(e) => setName(e.target.value)} maxLength={80} required autoComplete="off" />
            <small>Slug preview: <span className="dash-mono">{slugPreview(name || repo.name)}</span> · server confirms the final slug</small>
          </label>
          <div className="dash-field-grid">
            <label className="dash-field">
              <span>Branch</span>
              <input value={branch} onChange={(e) => setBranch(e.target.value)} maxLength={255} required autoComplete="off" />
            </label>
            <label className="dash-field">
              <span>Root directory</span>
              <input value={rootDir} onChange={(e) => setRootDir(e.target.value)} maxLength={255} required autoComplete="off" />
            </label>
          </div>
          <label className="dash-field">
            <span>Build command</span>
            <input value={buildCommand} onChange={(e) => setBuildCommand(e.target.value)} maxLength={500} required placeholder={placeholders.build} autoComplete="off" className="dash-mono-input" />
          </label>
          <label className="dash-field">
            <span>Start command</span>
            <input value={startCommand} onChange={(e) => setStartCommand(e.target.value)} maxLength={500} required placeholder={placeholders.start} autoComplete="off" className="dash-mono-input" />
            <small>Your app must listen on the port Jumpr provides in <span className="dash-mono">PORT</span>.</small>
          </label>
          <label className="dash-field">
            <span>Health check path</span>
            <input value={healthPath} onChange={(e) => setHealthPath(e.target.value)} maxLength={255} required autoComplete="off" className="dash-mono-input" />
          </label>

          {error ? <p role="alert" className="dash-form-error">{error}</p> : null}

          <footer className="dash-modal-actions">
            <button type="button" className="dash-button" onClick={onClose} disabled={submitting}>Cancel</button>
            <button type="submit" className="dash-button dash-button-primary" disabled={submitting || !name.trim() || !buildCommand.trim() || !startCommand.trim()}>
              {submitting ? "Verifying with GitHub…" : "Create app"}
            </button>
          </footer>
        </form>
      </section>
    </div>
  );
}
