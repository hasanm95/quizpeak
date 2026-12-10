-- +goose Up
ALTER TABLE modules
    ADD COLUMN created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- +goose Down
ALTER TABLE modules
    DROP COLUMN IF EXISTS created_at,
    DROP COLUMN IF EXISTS updated_at;
