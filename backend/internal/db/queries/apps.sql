-- name: CreateApp :one
INSERT INTO apps (
    id, owner_id, name, slug, git_url, git_branch, root_dir,
    build_command, start_command, health_path
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING *;

-- name: GetAppByIDAndOwner :one
SELECT * FROM apps
WHERE id = $1 AND owner_id = $2;

-- name: ListAppsByOwner :many
SELECT * FROM apps
WHERE owner_id = $1
ORDER BY created_at DESC;

-- name: GetAppBySlug :one
SELECT * FROM apps
WHERE slug = $1;

-- name: SetAppLiveDeployment :one
UPDATE apps
SET live_deployment_id = $2,
    live_port = $3,
    status = 'live',
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: SetAppStatus :one
UPDATE apps
SET status = $2,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ClearAppLivePort :one
UPDATE apps
SET live_port = NULL,
    status = $2,
    updated_at = now()
WHERE id = $1
RETURNING *;
