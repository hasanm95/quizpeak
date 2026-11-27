-- +goose Up
-- length is in seconds
CREATE TABLE lessons (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title      TEXT NOT NULL,
    length     INT NOT NULL DEFAULT 0,
    video_url  TEXT,
    content    TEXT,
    module_id  BIGINT NOT NULL REFERENCES modules (id) ON DELETE CASCADE,
    sort_order INT NOT NULL DEFAULT 0,
    CHECK (video_url IS NOT NULL OR content IS NOT NULL)
);

-- +goose Down
DROP TABLE lessons;