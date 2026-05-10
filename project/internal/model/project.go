package model

import (
	"github.com/google/uuid"
	"time"
)

// Project проект с задачами
type Project struct {
	ID          uuid.UUID
	Name        string
	Description string
	Tags        []string
	IsArchived  bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// UpdateProjectRequest запрос для обновления
type UpdateProjectRequest struct {
	Name        *string
	Description *string
	Tags        *[]string
	IsArchived  *bool
}
