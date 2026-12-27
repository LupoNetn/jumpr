-- +goose Up

CREATE TABLE users (
    id            UUID PRIMARY KEY,
    github_id     BIGINT NOT NULL UNIQUE,
    github_login  TEXT NOT NULL,
    email         TEXT,
    name          TEXT,
    avatar_url    TEXT,
    role          TEXT NOT NULL DEFAULT 'user',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_login_at TIMESTAMPTZ,

    CHECK (role IN ('user', 'admin'))
);

CREATE TABLE apps (
    id                 UUID PRIMARY KEY,
    owner_id           UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name               TEXT NOT NULL,
    slug               TEXT NOT NULL UNIQUE,
    git_url            TEXT NOT NULL,
    git_branch         TEXT NOT NULL DEFAULT 'main',
    root_dir           TEXT NOT NULL DEFAULT '.',
    build_command      TEXT NOT NULL,
    start_command      TEXT NOT NULL,
    health_path        TEXT NOT NULL DEFAULT '/health',
    status             TEXT NOT NULL DEFAULT 'idle',
    live_deployment_id UUID,
    live_port          INT,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),

    CHECK (status IN ('idle', 'building', 'live', 'stopped', 'crashed')),
    CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    CHECK (slug NOT IN ('api', 'admin', 'www', 'dashboard', 'auth', 'login', 'signup')),
    CHECK (live_port IS NULL OR live_port BETWEEN 1 AND 65535),
    CHECK (status <> 'live' OR (live_deployment_id IS NOT NULL AND live_port IS NOT NULL)),
    CHECK (status <> 'idle' OR (live_deployment_id IS NULL AND live_port IS NULL)),
    CHECK (status NOT IN ('stopped', 'crashed') OR live_port IS NULL)
);

CREATE INDEX apps_owner_id_idx ON apps (owner_id);
CREATE INDEX apps_status_idx ON apps (status);

CREATE TABLE deployments (
    id              UUID PRIMARY KEY,
    app_id          UUID NOT NULL REFERENCES apps(id) ON DELETE CASCADE,
    triggered_by    UUID REFERENCES users(id) ON DELETE SET NULL,
    status          TEXT NOT NULL DEFAULT 'queued',
    trigger         TEXT NOT NULL,
    git_branch      TEXT NOT NULL,
    git_commit      TEXT,
    build_command   TEXT NOT NULL,
    start_command   TEXT NOT NULL,
    root_dir        TEXT NOT NULL DEFAULT '.',
    release_path    TEXT,
    image_digest    TEXT,
    error_code      TEXT,
    error_message   TEXT,
    idempotency_key TEXT UNIQUE,
    queued_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at      TIMESTAMPTZ,
    finished_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    CHECK (status IN ('queued', 'building', 'starting', 'health_checking', 'live', 'failed', 'cancelled')),
    CHECK (trigger IN ('manual', 'git_push', 'rollback'))
);

CREATE INDEX deployments_app_created_idx
    ON deployments (app_id, created_at DESC);

CREATE UNIQUE INDEX one_active_deployment_per_app
    ON deployments (app_id)
    WHERE status IN ('queued', 'building', 'starting', 'health_checking');

ALTER TABLE apps
    ADD CONSTRAINT apps_live_deployment_fk
    FOREIGN KEY (live_deployment_id)
    REFERENCES deployments(id)
    ON DELETE SET NULL;

CREATE TABLE env_vars (
    app_id     UUID NOT NULL REFERENCES apps(id) ON DELETE CASCADE,
    key        TEXT NOT NULL,
    value      TEXT NOT NULL,
    is_secret  BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    PRIMARY KEY (app_id, key),
    CHECK (key ~ '^[A-Z][A-Z0-9_]*$'),
    CHECK (key <> 'PORT')
);

CREATE TABLE deployment_logs (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    deployment_id UUID NOT NULL REFERENCES deployments(id) ON DELETE CASCADE,
    seq           INT NOT NULL,
    phase         TEXT NOT NULL,
    stream        TEXT NOT NULL,
    message       TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),

    UNIQUE (deployment_id, seq),
    CHECK (seq > 0),
    CHECK (phase IN ('build', 'runtime', 'system')),
    CHECK (stream IN ('stdout', 'stderr', 'system'))
);

CREATE INDEX deployment_logs_deployment_seq_idx
    ON deployment_logs (deployment_id, seq);

-- +goose Down

DROP TABLE deployment_logs;
DROP TABLE env_vars;
ALTER TABLE apps DROP CONSTRAINT apps_live_deployment_fk;
DROP TABLE deployments;
DROP TABLE apps;
DROP TABLE users;
