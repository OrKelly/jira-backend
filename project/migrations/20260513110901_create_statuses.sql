-- +goose Up
CREATE TABLE IF NOT EXISTS  project_statuses (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID NOT NULL,
    name        VARCHAR(255) NOT NULL,
    category    VARCHAR(255) NOT NULL,
    color       VARCHAR(8) NOT NULL,
    position    INT NOT NULL,
    is_default  BOOLEAN DEFAULT FALSE,
    is_resolved BOOLEAN DEFAULT FALSE,
    CONSTRAINT fk_project_statuses_project FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
    CONSTRAINT unique_project_status_name UNIQUE (project_id, name)
);

CREATE INDEX IF NOT EXISTS idx_project_statuses_project_id ON project_statuses (project_id);
CREATE INDEX IF NOT EXISTS idx_project_statuses_name ON project_statuses (name);
CREATE INDEX IF NOT EXISTS idx_project_statuses_category ON project_statuses (category);

-- +goose Down
DROP TABLE IF EXISTS project_statuses;
DROP INDEX IF EXISTS idx_project_statuses_project_id;
DROP INDEX IF EXISTS idx_project_statuses_name;
DROP INDEX IF EXISTS idx_project_statuses_category;
