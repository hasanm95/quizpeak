-- +goose Up
CREATE TABLE exam_attempts (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    exam_id      BIGINT NOT NULL REFERENCES exams (id) ON DELETE CASCADE,
    student_id   BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    started_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at   TIMESTAMPTZ NOT NULL,
    submitted_at TIMESTAMPTZ,
    status       VARCHAR(50) NOT NULL DEFAULT 'in_progress'
                 CHECK (status IN ('in_progress', 'submitted', 'expired')),
    score        INT,
    -- one attempt per student per exam
    UNIQUE (exam_id, student_id)
);

-- +goose Down
DROP TABLE exam_attempts;