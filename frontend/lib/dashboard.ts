import { site } from "@/lib/site";

export type DashboardUser = {
  id: string;
  github_login: string;
  email?: string | null;
  name?: string | null;
  avatar_url?: string | null;
};

export type GitHubInstallation = {
  id: string;
  account_login: string;
  account_type: string;
  created_at: string;
};

export type DashboardResult =
  | { status: "signed-out" }
  | {
      status: "ready";
      user: DashboardUser;
      installations: GitHubInstallation[];
    };

async function getJson(path: string, signal: AbortSignal) {
  return fetch(`${site.apiBaseUrl}${path}`, {
    credentials: "include",
    headers: { Accept: "application/json" },
    signal,
  });
}

export async function fetchDashboard(
  signal: AbortSignal,
): Promise<DashboardResult> {
  const meResponse = await getJson("/api/v1/auth/me", signal);
  if (meResponse.status === 401) return { status: "signed-out" };
  if (!meResponse.ok) throw new Error("Could not load your account.");

  const me = (await meResponse.json()) as { user: DashboardUser };
  const installationsResponse = await getJson(
    "/api/v1/github/installations",
    signal,
  );
  if (installationsResponse.status === 401) return { status: "signed-out" };
  if (!installationsResponse.ok) {
    throw new Error("Could not check your GitHub connection.");
  }

  const body = (await installationsResponse.json()) as {
    installations?: GitHubInstallation[];
  };
  return {
    status: "ready",
    user: me.user,
    installations: body.installations ?? [],
  };
}

export type GitHubRepository = {
  github_installation_id: string;
  account_login: string;
  account_type: string;
  github_repo_id: number;
  name: string;
  full_name: string;
  private: boolean;
  default_branch: string;
  clone_url: string;
  html_url: string;
  language?: string | null;
  description?: string | null;
  archived: boolean;
  disabled: boolean;
  updated_at?: string | null;
  pushed_at?: string | null;
};

export async function fetchRepositories(
  signal: AbortSignal,
): Promise<GitHubRepository[]> {
  const response = await getJson("/api/v1/github/repos", signal);
  if (response.status === 401) throw new Error("signed-out");
  if (!response.ok) throw new Error("Could not load repositories from GitHub.");
  const body = (await response.json()) as { repos?: GitHubRepository[] };
  return body.repos ?? [];
}

export async function logout() {
  await fetch(`${site.apiBaseUrl}/api/v1/auth/logout`, {
    method: "POST",
    credentials: "include",
    headers: { Accept: "application/json" },
  });
}

export type JumprApp = {
  id: string;
  name: string;
  slug: string;
  status: string;
  git_branch: string;
  root_dir: string;
  build_command: string;
  start_command: string;
  health_path: string;
  github_installation_id?: string | null;
  github_repo_id?: number | null;
  github_full_name?: string | null;
  live_deployment_id?: string | null;
  live_port?: number | null;
  created_at: string;
  updated_at: string;
};

export type CreateAppInput = {
  github_installation_id: string;
  github_repo_id: number;
  name: string;
  git_branch: string;
  root_dir: string;
  build_command: string;
  start_command: string;
  health_path: string;
};

export async function fetchApps(signal: AbortSignal): Promise<JumprApp[]> {
  const response = await getJson("/api/v1/apps", signal);
  if (response.status === 401) throw new Error("signed-out");
  if (!response.ok) throw new Error("Could not load your projects.");
  const body = (await response.json()) as { apps?: JumprApp[] };
  return body.apps ?? [];
}

export async function createApp(input: CreateAppInput): Promise<JumprApp> {
  const response = await fetch(`${site.apiBaseUrl}/api/v1/apps`, {
    method: "POST",
    credentials: "include",
    headers: { Accept: "application/json", "Content-Type": "application/json" },
    body: JSON.stringify(input),
  });
  const body = (await response.json().catch(() => ({}))) as {
    app?: JumprApp;
    error?: string;
  };
  if (!response.ok || !body.app) {
    const fallback =
      response.status === 409
        ? "An app already exists for this repository."
        : response.status === 403
          ? "This repository is not accessible through the selected GitHub installation."
          : response.status === 422
            ? "Archived or disabled repositories cannot be imported."
            : response.status === 502
              ? "GitHub could not verify this repository. Try again."
              : "Could not create the app. Check the fields and try again.";
    throw new Error(body.error || fallback);
  }
  return body.app;
}

const reservedSlugs = new Set([
  "api", "admin", "www", "dashboard", "auth", "login", "signup", "github",
  "settings", "projects", "repositories", "deployments",
]);

export function slugPreview(value: string) {
  let slug = value
    .toLowerCase()
    .trim()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 63)
    .replace(/-+$/g, "");
  if (!slug) slug = "app";
  if (reservedSlugs.has(slug)) slug = `${slug}-app`;
  return slug;
}

export type FetchAppResult =
  | { status: "ready"; app: JumprApp }
  | { status: "signed-out" }
  | { status: "not-found" };

export async function fetchApp(id: string, signal: AbortSignal): Promise<FetchAppResult> {
  const response = await getJson(`/api/v1/apps/${encodeURIComponent(id)}`, signal);
  if (response.status === 401) return { status: "signed-out" };
  if (response.status === 404) return { status: "not-found" };
  if (!response.ok) throw new Error("Could not load this project.");
  const body = (await response.json()) as { app?: JumprApp };
  if (!body.app) throw new Error("Could not load this project.");
  return { status: "ready", app: body.app };
}

export type UpdateAppSettingsInput = {
  name: string;
  git_branch: string;
  root_dir: string;
  build_command: string;
  start_command: string;
  health_path: string;
};

export async function updateAppSettings(
  id: string,
  input: UpdateAppSettingsInput,
): Promise<JumprApp> {
  const response = await fetch(
    `${site.apiBaseUrl}/api/v1/apps/${encodeURIComponent(id)}`,
    {
      method: "PATCH",
      credentials: "include",
      headers: { Accept: "application/json", "Content-Type": "application/json" },
      body: JSON.stringify(input),
    },
  );
  if (response.status === 401) throw new Error("signed-out");
  const body = (await response.json().catch(() => ({}))) as {
    app?: JumprApp;
    error?: string;
  };
  if (!response.ok || !body.app) {
    throw new Error(
      body.error ||
        (response.status === 404
          ? "This project is not in your workspace."
          : "Could not save settings. Check the fields and try again."),
    );
  }
  return body.app;
}
