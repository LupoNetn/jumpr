import { site } from "@/lib/site";

// Deployment API client.
//
// Contract (backend worker/logs endpoints land in parallel):
//   POST /api/v1/apps/:id/deployments                         -> { deployment }
//   GET  /api/v1/apps/:id/deployments                         -> { deployments } newest first
//   GET  /api/v1/apps/:id/deployments/:deploymentId           -> { deployment }
//   GET  /api/v1/apps/:id/deployments/:deploymentId/logs?after_seq=N
//                                                             -> { logs } ordered by seq
// Cookie auth, same as the rest of the dashboard (see lib/dashboard.ts).
// Responses are normalized defensively so a bare object/array body, or a
// slightly different wrapper key, still renders instead of breaking the page.

export type DeploymentStatus =
  | "queued"
  | "building"
  | "starting"
  | "health_checking"
  | "live"
  | "failed"
  | "cancelled";

export type Deployment = {
  id: string;
  app_id?: string;
  status: DeploymentStatus | string;
  trigger: string;
  git_branch: string;
  git_commit?: string | null;
  error_code?: string | null;
  error_message?: string | null;
  queued_at?: string | null;
  started_at?: string | null;
  finished_at?: string | null;
  created_at: string;
  updated_at?: string | null;
};

export type DeploymentLog = {
  seq: number;
  phase: string;
  stream: string;
  message: string;
  created_at?: string | null;
};

export const ACTIVE_DEPLOYMENT_STATUSES = [
  "queued",
  "building",
  "starting",
  "health_checking",
] as const;

export function isActiveDeployment(deployment: Pick<Deployment, "status">) {
  return (ACTIVE_DEPLOYMENT_STATUSES as readonly string[]).includes(
    deployment.status,
  );
}

export function isTerminalDeployment(deployment: Pick<Deployment, "status">) {
  return !isActiveDeployment(deployment);
}

export class DeploymentApiError extends Error {
  status: number;

  constructor(message: string, status: number) {
    super(message);
    this.name = "DeploymentApiError";
    this.status = status;
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function asString(value: unknown): string | null {
  return typeof value === "string" && value.length > 0 ? value : null;
}

function normalizeDeployment(value: unknown): Deployment | null {
  if (!isRecord(value)) return null;
  const id = asString(value.id);
  if (!id) return null;
  return {
    id,
    app_id: asString(value.app_id) ?? undefined,
    status: asString(value.status) ?? "queued",
    trigger: asString(value.trigger) ?? "manual",
    git_branch: asString(value.git_branch) ?? "",
    git_commit: asString(value.git_commit),
    error_code: asString(value.error_code),
    error_message: asString(value.error_message),
    queued_at: asString(value.queued_at),
    started_at: asString(value.started_at),
    finished_at: asString(value.finished_at),
    created_at: asString(value.created_at) ?? asString(value.queued_at) ?? "",
    updated_at: asString(value.updated_at),
  };
}

function normalizeLog(value: unknown, fallbackSeq: number): DeploymentLog | null {
  if (!isRecord(value)) return null;
  const message =
    typeof value.message === "string"
      ? value.message
      : typeof value.line === "string"
        ? value.line
        : null;
  if (message === null) return null;
  const rawSeq = value.seq ?? value.sequence ?? value.id;
  const seq = typeof rawSeq === "number" ? rawSeq : Number(rawSeq);
  return {
    seq: Number.isFinite(seq) ? seq : fallbackSeq,
    phase: asString(value.phase) ?? "system",
    stream: asString(value.stream) ?? "stdout",
    message,
    created_at: asString(value.created_at),
  };
}

async function readBody(response: Response): Promise<unknown> {
  return response.json().catch(() => ({}));
}

function errorMessage(body: unknown, fallback: string) {
  if (isRecord(body)) {
    const message = asString(body.error) ?? asString(body.message);
    if (message) return message;
  }
  return fallback;
}

async function getJson(path: string, signal?: AbortSignal) {
  const response = await fetch(`${site.apiBaseUrl}${path}`, {
    credentials: "include",
    headers: { Accept: "application/json" },
    signal,
  });
  const body = await readBody(response);
  if (response.status === 401) {
    throw new DeploymentApiError("signed-out", 401);
  }
  if (!response.ok) {
    throw new DeploymentApiError(
      errorMessage(body, "Could not load deployments."),
      response.status,
    );
  }
  return body;
}

function deploymentsPath(appId: string) {
  return `/api/v1/apps/${encodeURIComponent(appId)}/deployments`;
}

export async function createDeployment(appId: string): Promise<Deployment> {
  const response = await fetch(`${site.apiBaseUrl}${deploymentsPath(appId)}`, {
    method: "POST",
    credentials: "include",
    headers: { Accept: "application/json", "Content-Type": "application/json" },
    body: JSON.stringify({}),
  });
  const body = await readBody(response);
  if (response.status === 401) {
    throw new DeploymentApiError("signed-out", 401);
  }
  const deployment = normalizeDeployment(
    isRecord(body) ? (body.deployment ?? body) : body,
  );
  if (!response.ok || !deployment) {
    const fallback =
      response.status === 409
        ? "A deployment is already in progress for this app. Wait for it to finish, then deploy again."
        : response.status === 404
          ? "This project could not be found. It may have been deleted."
          : "Could not start the deployment. Try again.";
    // Prefer the human fallback for 409: the backend message
    // ("app already has an active deployment") is accurate but terse.
    throw new DeploymentApiError(
      response.status === 409 ? fallback : errorMessage(body, fallback),
      response.status,
    );
  }
  return deployment;
}

export async function fetchDeployments(
  appId: string,
  signal?: AbortSignal,
): Promise<Deployment[]> {
  const body = await getJson(deploymentsPath(appId), signal);
  const list = Array.isArray(body)
    ? body
    : isRecord(body) && Array.isArray(body.deployments)
      ? body.deployments
      : [];
  return list
    .map((item) => normalizeDeployment(item))
    .filter((item): item is Deployment => item !== null);
}

export async function fetchDeployment(
  appId: string,
  deploymentId: string,
  signal?: AbortSignal,
): Promise<Deployment> {
  const body = await getJson(
    `${deploymentsPath(appId)}/${encodeURIComponent(deploymentId)}`,
    signal,
  );
  const deployment = normalizeDeployment(
    isRecord(body) ? (body.deployment ?? body) : body,
  );
  if (!deployment) {
    throw new DeploymentApiError("Could not load this deployment.", 502);
  }
  return deployment;
}

export async function fetchDeploymentLogs(
  appId: string,
  deploymentId: string,
  afterSeq: number,
  signal?: AbortSignal,
): Promise<DeploymentLog[]> {
  const body = await getJson(
    `${deploymentsPath(appId)}/${encodeURIComponent(deploymentId)}/logs?after_seq=${encodeURIComponent(String(afterSeq))}`,
    signal,
  );
  const list = Array.isArray(body)
    ? body
    : isRecord(body) && Array.isArray(body.logs)
      ? body.logs
      : [];
  return list
    .map((item, index) => normalizeLog(item, afterSeq + index + 1))
    .filter((item): item is DeploymentLog => item !== null)
    .sort((a, b) => a.seq - b.seq);
}
