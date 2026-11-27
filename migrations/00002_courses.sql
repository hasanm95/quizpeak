-- +goose Up
CREATE TABLE courses (
    id    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title TEXT NOT NULL
);

-- +goose Down
DROP TABLE courses;