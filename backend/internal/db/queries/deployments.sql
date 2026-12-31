-- name: CreateDeployment :one
INSERT INTO deployments (
    id, app_id, triggered_by, trigger, git_branch,
    build_command, start_command, root_dir, idempotency_key
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING *;

-- name: GetDeploymentByID :one
SELECT * FROM deployments
WHERE id = $1;

-- name: ListDeploymentsByApp :many
SELECT * FROM deployments
WHERE app_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: GetActiveDeploymentByApp :one
SELECT * FROM deployments
WHERE app_id = $1
  AND status IN ('queued', 'building', 'starting', 'health_checking');

-- name: UpdateDeploymentStatus :one
UPDATE deployments
SET status = $2,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: MarkDeploymentStarted :one
UPDATE deployments
SET status = 'building',
    git_commit = $2,
    started_at = now(),
    updated_at = now()
WHERE id = $1 AND status = 'queued'
RETURNING *;

-- name: MarkDeploymentLive :one
UPDATE deployments
SET status = 'live',
    release_path = $2,
    image_digest = $3,
    finished_at = now(),
    updated_at = now()
WHERE id = $1 AND status IN ('building', 'starting', 'health_checking')
RETURNING *;

-- name: MarkDeploymentFailed :one
UPDATE deployments
SET status = 'failed',
    error_code = $2,
    error_message = $3,
    finished_at = now(),
    updated_at = now()
WHERE id = $1 AND status IN ('queued', 'building', 'starting', 'health_checking')
RETURNING *;

-- name: SetDeploymentCommit :one
UPDATE deployments
SET git_commit = $2,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ListQueuedDeployments :many
SELECT * FROM deployments
WHERE status = 'queued'
ORDER BY queued_at ASC, created_at ASC;

-- name: ListInterruptedDeployments :many
SELECT * FROM deployments
WHERE status IN ('building', 'starting', 'health_checking')
ORDER BY created_at ASC;

-- name: ListCurrentLiveDeployments :many
SELECT d.* FROM deployments d
JOIN apps a ON a.live_deployment_id = d.id
WHERE d.status = 'live'
ORDER BY d.created_at ASC;
