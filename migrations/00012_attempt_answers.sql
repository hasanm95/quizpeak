-- +goose Up
CREATE TABLE attempt_answers (
    attempt_id         BIGINT NOT NULL REFERENCES exam_attempts (id) ON DELETE CASCADE,
    question_id        BIGINT NOT NULL REFERENCES questions (id) ON DELETE CASCADE,
    selected_option_id BIGINT NOT NULL,
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (attempt_id, question_id),
    -- the chosen option must belong to the chosen question
    FOREIGN KEY (selected_option_id, question_id)
        REFERENCES options (id, question_id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE attempt_answers;