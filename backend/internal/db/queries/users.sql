-- name: UpsertGitHubUser :one
INSERT INTO users (
    id, github_id, github_login, email, name, avatar_url, last_login_at
) VALUES (
    $1, $2, $3, $4, $5, $6, now()
)
ON CONFLICT (github_id) DO UPDATE SET
    github_login = EXCLUDED.github_login,
    email = EXCLUDED.email,
    name = EXCLUDED.name,
    avatar_url = EXCLUDED.avatar_url,
    last_login_at = now(),
    updated_at = now()
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1;
