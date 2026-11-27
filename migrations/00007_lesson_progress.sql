-- +goose Up
-- last_seen is in seconds
CREATE TABLE lesson_progress (
    user_id      BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    lesson_id    BIGINT NOT NULL REFERENCES lessons (id) ON DELETE CASCADE,
    last_seen    INT NOT NULL DEFAULT 0,
    is_completed BOOLEAN NOT NULL DEFAULT false,
    PRIMARY KEY (user_id, lesson_id)
);

-- +goose Down
DROP TABLE lesson_progress;