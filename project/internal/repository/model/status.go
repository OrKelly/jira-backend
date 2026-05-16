package model

import "github.com/google/uuid"

type RepoStatus struct {
	ID         uuid.UUID `db:"id"`
	ProjectID  uuid.UUID `db:"project_id"`
	Name       string    `db:"name"`
	Category   string    `db:"category"`
	Color      string    `db:"color"`
	Position   int       `db:"position"`
	IsDefault  bool      `db:"is_default"`
	IsResolved bool      `db:"is_resolved"`
}
