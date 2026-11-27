-- +goose Up
CREATE TABLE course_instructors (
    instructor_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    course_id     BIGINT NOT NULL REFERENCES courses (id) ON DELETE CASCADE,
    PRIMARY KEY (instructor_id, course_id)
);

-- +goose Down
DROP TABLE course_instructors;