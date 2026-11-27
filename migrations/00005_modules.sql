-- +goose Up
CREATE TABLE modules (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title      TEXT NOT NULL,
    course_id  BIGINT NOT NULL REFERENCES courses (id) ON DELETE CASCADE,
    sort_order INT NOT NULL DEFAULT 0
);

-- +goose Down
DROP TABLE modules;