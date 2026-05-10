-- +goose Up
CREATE TABLE projects (
                          id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                          name        VARCHAR(255) NOT NULL,
                          description TEXT,
                          tags        TEXT[] DEFAULT '{}',
                          is_archived BOOLEAN DEFAULT FALSE,
                          created_at  TIMESTAMP DEFAULT NOW(),
                          updated_at  TIMESTAMP DEFAULT NOW()
);


-- +goose Down
DROP TABLE IF EXISTS projects;
