-- +goose Up
CREATE TABLE exams (
    id                 BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title              TEXT NOT NULL,
    description        TEXT,
    time_limit_seconds INT NOT NULL CHECK (time_limit_seconds > 0),
    opens_at           TIMESTAMPTZ NOT NULL,
    is_published       BOOLEAN NOT NULL DEFAULT false,
    created_by         BIGINT NOT NULL REFERENCES users (id),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    course_id          BIGINT NOT NULL REFERENCES courses (id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE exams;