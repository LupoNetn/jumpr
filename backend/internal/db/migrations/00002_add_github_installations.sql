-- +goose Up

CREATE TABLE github_installations (
    id              UUID PRIMARY KEY,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    installation_id BIGINT NOT NULL,
    account_id      BIGINT NOT NULL,
    account_login   TEXT NOT NULL,
    account_type    TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    UNIQUE (user_id, installation_id),
    CHECK (account_type IN ('User', 'Organization'))
);

CREATE INDEX github_installations_user_id_idx
    ON github_installations (user_id);

CREATE INDEX github_installations_installation_id_idx
    ON github_installations (installation_id);

ALTER TABLE apps
    ADD COLUMN github_installation_id UUID REFERENCES github_installations(id) ON DELETE SET NULL,
    ADD COLUMN github_repo_id         BIGINT,
    ADD COLUMN github_full_name       TEXT;

CREATE UNIQUE INDEX apps_owner_github_repo_idx
    ON apps (owner_id, github_repo_id)
    WHERE github_repo_id IS NOT NULL;

-- +goose Down

DROP INDEX IF EXISTS apps_owner_github_repo_idx;

ALTER TABLE apps
    DROP COLUMN IF EXISTS github_full_name,
    DROP COLUMN IF EXISTS github_repo_id,
    DROP COLUMN IF EXISTS github_installation_id;

DROP TABLE IF EXISTS github_installations;
