"use client";

import { useState } from "react";
import { CheckIcon } from "@/components/brand/icons";
import { updateAppSettings, type JumprApp } from "@/lib/dashboard";

type SettingsForm = {
  name: string;
  git_branch: string;
  root_dir: string;
  build_command: string;
  start_command: string;
  health_path: string;
};

function formFromApp(app: JumprApp): SettingsForm {
  return {
    name: app.name,
    git_branch: app.git_branch,
    root_dir: app.root_dir,
    build_command: app.build_command,
    start_command: app.start_command,
    health_path: app.health_path,
  };
}

function formatDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat("en", { dateStyle: "medium", timeStyle: "short" }).format(date);
}

const fields: {
  key: keyof SettingsForm;
  label: string;
  hint?: string;
  mono?: boolean;
  maxLength: number;
}[] = [
  { key: "name", label: "Name", maxLength: 80 },
  { key: "git_branch", label: "Branch", mono: true, maxLength: 255 },
  {
    key: "root_dir",
    label: "Root directory",
    hint: "Folder inside the repository to build from. Use . for the repository root.",
    mono: true,
    maxLength: 255,
  },
  { key: "build_command", label: "Build command", mono: true, maxLength: 500 },
  {
    key: "start_command",
    label: "Start command",
    hint: "Must listen on the PORT environment variable Jumpr provides.",
    mono: true,
    maxLength: 500,
  },
  {
    key: "health_path",
    label: "Health check path",
    hint: "Jumpr calls this path after starting the app. It must return a success status before the deployment goes live.",
    mono: true,
    maxLength: 255,
  },
];

export function ProjectSettings({
  app,
  onSaved,
  onSignedOut,
}: {
  app: JumprApp;
  onSaved: (app: JumprApp) => void;
  onSignedOut: () => void;
}) {
  const [form, setForm] = useState<SettingsForm>(() => formFromApp(app));
  const [savedForm, setSavedForm] = useState<SettingsForm>(() => formFromApp(app));
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [saved, setSaved] = useState(false);

  // If the app refreshes underneath us (for example after a deployment
  // settles) and the user has no unsaved edits, follow the saved values.
  const [seenApp, setSeenApp] = useState(app);
  if (seenApp !== app) {
    setSeenApp(app);
    const next = formFromApp(app);
    if (JSON.stringify(form) === JSON.stringify(savedForm)) setForm(next);
    setSavedForm(next);
  }

  const dirty = JSON.stringify(form) !== JSON.stringify(savedForm);

  const update = (key: keyof SettingsForm, value: string) => {
    setForm((current) => ({ ...current, [key]: value }));
    setSaved(false);
    setError(null);
  };

  const discard = () => {
    setForm(savedForm);
    setError(null);
    setSaved(false);
  };

  const save = async (event: React.FormEvent) => {
    event.preventDefault();
    if (!dirty || saving) return;
    setSaving(true);
    setError(null);
    setSaved(false);
    try {
      const updated = await updateAppSettings(app.id, form);
      const next = formFromApp(updated);
      setForm(next);
      setSavedForm(next);
      setSaved(true);
      onSaved(updated);
    } catch (saveError) {
      if (saveError instanceof Error && saveError.message === "signed-out") {
        onSignedOut();
        return;
      }
      setError(
        saveError instanceof Error
          ? saveError.message
          : "Could not save settings. Check the fields and try again.",
      );
    } finally {
      setSaving(false);
    }
  };

  return (
    <section aria-labelledby="settings-title" className="dash-settings-stack">
      <div className="dash-section-head dash-section-head-first">
        <div>
          <h2 id="settings-title">Settings</h2>
          <p>Saved changes apply on the next deployment. The live version keeps running as it is.</p>
        </div>
        {dirty ? <span className="dash-badge">Unsaved changes</span> : null}
      </div>

      <section className="dash-panel" aria-labelledby="general-settings-title">
        <div className="dash-panel-head">
          <h2 id="general-settings-title" className="dash-panel-title">General</h2>
        </div>
        <dl className="dash-config-rows">
          <div><dt>Slug</dt><dd className="dash-mono">{app.slug}</dd></div>
          <div><dt>Repository</dt><dd className="dash-mono">{app.github_full_name ?? "GitHub repository"}</dd></div>
          <div><dt>Status</dt><dd>{app.status}</dd></div>
          <div><dt>Created</dt><dd>{formatDate(app.created_at)}</dd></div>
          <div><dt>Updated</dt><dd>{formatDate(app.updated_at)}</dd></div>
        </dl>
      </section>

      <section className="dash-panel" aria-labelledby="build-settings-title">
        <div className="dash-panel-head">
          <h2 id="build-settings-title" className="dash-panel-title">Build and source</h2>
        </div>
        <form className="dash-settings-form" onSubmit={save}>
          {fields.map((field) => (
            <label key={field.key} className="dash-field">
              <span>{field.label}</span>
              <input
                value={form[field.key]}
                onChange={(event) => update(field.key, event.target.value)}
                maxLength={field.maxLength}
                required
                autoComplete="off"
                spellCheck={false}
                className={field.mono ? "dash-mono-input" : undefined}
                aria-label={field.label}
              />
              {field.hint ? <small>{field.hint}</small> : null}
            </label>
          ))}

          {error ? <p role="alert" className="dash-form-error">{error}</p> : null}
          {saved && !dirty ? (
            <p role="status" className="dash-settings-saved">
              <span className="dash-banner-icon"><CheckIcon /></span>
              Settings saved. Deploy again to use them.
            </p>
          ) : null}

          <div className="dash-settings-actions">
            <button
              type="button"
              className="dash-button dash-button-ghost"
              onClick={discard}
              disabled={!dirty || saving}
            >
              Discard
            </button>
            <button
              type="submit"
              className="dash-button dash-button-primary"
              disabled={!dirty || saving}
            >
              {saving ? "Saving…" : "Save changes"}
            </button>
          </div>
        </form>
      </section>
    </section>
  );
}
