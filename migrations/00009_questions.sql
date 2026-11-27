-- +goose Up
CREATE TABLE questions (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    exam_id    BIGINT NOT NULL REFERENCES exams (id) ON DELETE CASCADE,
    title      TEXT NOT NULL,
    points     INT NOT NULL DEFAULT 1 CHECK (points > 0),
    sort_order INT NOT NULL
);

-- +goose Down
DROP TABLE questions;