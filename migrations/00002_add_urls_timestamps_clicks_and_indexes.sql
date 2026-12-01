-- +goose Up
ALTER TABLE urls
    ALTER COLUMN code SET NOT NULL,
    ADD CONSTRAINT urls_code_key UNIQUE (code),
    ALTER COLUMN original_url SET NOT NULL,
    ADD CONSTRAINT urls_original_url_key UNIQUE (original_url),
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN expires_at timestamptz NULL,
    ADD COLUMN click_count BIGINT NOT NULL DEFAULT 0;

CREATE INDEX urls_expires_at_idx
    ON urls (expires_at)
    WHERE expires_at IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS urls_expires_at_idx;

ALTER TABLE urls
    DROP CONSTRAINT IF EXISTS urls_code_key,
    ALTER COLUMN code DROP NOT NULL,
    DROP CONSTRAINT IF EXISTS urls_original_url_key,
    ALTER COLUMN original_url DROP NOT NULL,
    DROP COLUMN IF EXISTS created_at,
    DROP COLUMN IF EXISTS expires_at,
    DROP COLUMN IF EXISTS click_count;
