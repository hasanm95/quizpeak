-- +goose Up
CREATE TABLE options (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    question_id BIGINT NOT NULL REFERENCES questions (id) ON DELETE CASCADE,
    option_text TEXT NOT NULL,
    is_correct  BOOLEAN NOT NULL DEFAULT false,
    -- needed so attempt_answers can prove the option belongs to the question
    UNIQUE (id, question_id)
);

-- +goose Down
DROP TABLE options;