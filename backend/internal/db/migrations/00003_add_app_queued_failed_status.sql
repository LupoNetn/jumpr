-- +goose Up
-- Apps need 'queued' (deployment created, worker has not picked it up yet)
-- and 'failed' (last deployment failed and nothing is live). The original
-- status checks were unnamed, so drop every check on apps that mentions
-- status and re-add them with stable names and the wider status list.
DO $$
DECLARE
    c record;
BEGIN
    FOR c IN
        SELECT conname
        FROM pg_constraint
        WHERE conrelid = 'apps'::regclass
          AND contype = 'c'
          AND pg_get_constraintdef(oid) LIKE '%status%'
    LOOP
        EXECUTE format('ALTER TABLE apps DROP CONSTRAINT %I', c.conname);
    END LOOP;
END $$;

ALTER TABLE apps
    ADD CONSTRAINT apps_status_check
        CHECK (status IN ('idle', 'queued', 'building', 'live', 'stopped', 'crashed', 'failed')),
    ADD CONSTRAINT apps_live_status_check
        CHECK (status <> 'live' OR (live_deployment_id IS NOT NULL AND live_port IS NOT NULL)),
    ADD CONSTRAINT apps_idle_status_check
        CHECK (status <> 'idle' OR (live_deployment_id IS NULL AND live_port IS NULL)),
    ADD CONSTRAINT apps_not_serving_status_check
        CHECK (status NOT IN ('stopped', 'crashed', 'failed') OR live_port IS NULL);

-- +goose Down
UPDATE apps SET status = 'building' WHERE status = 'queued';
UPDATE apps SET status = 'crashed', live_port = NULL WHERE status = 'failed';

ALTER TABLE apps
    DROP CONSTRAINT apps_status_check,
    DROP CONSTRAINT apps_live_status_check,
    DROP CONSTRAINT apps_idle_status_check,
    DROP CONSTRAINT apps_not_serving_status_check;

ALTER TABLE apps
    ADD CONSTRAINT apps_status_check
        CHECK (status IN ('idle', 'building', 'live', 'stopped', 'crashed')),
    ADD CONSTRAINT apps_live_status_check
        CHECK (status <> 'live' OR (live_deployment_id IS NOT NULL AND live_port IS NOT NULL)),
    ADD CONSTRAINT apps_idle_status_check
        CHECK (status <> 'idle' OR (live_deployment_id IS NULL AND live_port IS NULL)),
    ADD CONSTRAINT apps_not_serving_status_check
        CHECK (status NOT IN ('stopped', 'crashed') OR live_port IS NULL);
