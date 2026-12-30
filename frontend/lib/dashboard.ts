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
