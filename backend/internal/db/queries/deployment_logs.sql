-- name: InsertDeploymentLog :one
INSERT INTO deployment_logs (deployment_id, seq, phase, stream, message)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListDeploymentLogs :many
SELECT * FROM deployment_logs
WHERE deployment_id = $1
ORDER BY seq
LIMIT $2 OFFSET $3;

-- name: ListDeploymentLogsAfterSeq :many
SELECT * FROM deployment_logs
WHERE deployment_id = $1 AND seq > $2
ORDER BY seq
LIMIT $3;

-- name: GetMaxDeploymentLogSeq :one
SELECT COALESCE(MAX(seq), 0)::int AS max_seq FROM deployment_logs
WHERE deployment_id = $1;
