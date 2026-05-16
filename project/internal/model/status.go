package model

import "github.com/google/uuid"

// Status статус проекта
type Status struct {
	ID         uuid.UUID
	ProjectID  uuid.UUID
	Name       string
	Category   string
	Color      string
	Position   int
	IsDefault  bool
	IsResolved bool
}

// UpdateStatusRequest запрос для обновления
type UpdateStatusRequest struct {
	Name       *string
	Category   *string
	Color      *string
	Position   *int
	IsDefault  *bool
	IsResolved *bool
}
