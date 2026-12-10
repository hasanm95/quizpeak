-- +goose Up
ALTER TABLE options
    ADD COLUMN created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- +goose Down
ALTER TABLE options
    DROP COLUMN IF EXISTS created_at,
    DROP COLUMN IF EXISTS created_by;

