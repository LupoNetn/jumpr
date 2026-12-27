-- name: UpsertEnvVar :one
INSERT INTO env_vars (app_id, key, value, is_secret)
VALUES ($1, $2, $3, $4)
ON CONFLICT (app_id, key) DO UPDATE SET
    value = EXCLUDED.value,
    is_secret = EXCLUDED.is_secret,
    updated_at = now()
RETURNING *;

-- name: ListEnvVarsByApp :many
SELECT * FROM env_vars
WHERE app_id = $1
ORDER BY key;

-- name: DeleteEnvVar :execrows
DELETE FROM env_vars
WHERE app_id = $1 AND key = $2;
