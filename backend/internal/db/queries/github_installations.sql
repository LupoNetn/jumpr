-- name: UpsertGitHubInstallation :one
INSERT INTO github_installations (
    id, user_id, installation_id, account_id, account_login, account_type
) VALUES (
    $1, $2, $3, $4, $5, $6
)
ON CONFLICT (user_id, installation_id) DO UPDATE SET
    account_id    = EXCLUDED.account_id,
    account_login = EXCLUDED.account_login,
    account_type  = EXCLUDED.account_type,
    updated_at    = now()
RETURNING *;

-- name: GetGitHubInstallationByID :one
SELECT * FROM github_installations
WHERE id = $1;

-- name: GetGitHubInstallationByIDAndUser :one
SELECT * FROM github_installations
WHERE id = $1 AND user_id = $2;

-- name: GetGitHubInstallationByUserAndInstallationID :one
SELECT * FROM github_installations
WHERE user_id = $1 AND installation_id = $2;

-- name: ListGitHubInstallationsByUser :many
SELECT * FROM github_installations
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: DeleteGitHubInstallationByUserAndInstallationID :exec
DELETE FROM github_installations
WHERE user_id = $1 AND installation_id = $2;

-- name: DeleteGitHubInstallationsByInstallationID :exec
DELETE FROM github_installations
WHERE installation_id = $1;
