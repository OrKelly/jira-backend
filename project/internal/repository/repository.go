package repository

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/model"
	"github.com/google/uuid"
)

// ProjectRepository интерфейс репозитория для работы с проектами
type ProjectRepository interface {
	CreateProject(ctx context.Context, project *model.Project) (*model.Project, error)
	ListProjects(ctx context.Context, filters *model.ProjectFilters) ([]*model.Project, int, error)
	GetProject(ctx context.Context, projectID uuid.UUID) (*model.Project, error)
	UpdateProject(ctx context.Context, projectID uuid.UUID, project *model.UpdateProjectRequest) (*model.Project, error)
}

// StatusRepository интерфейс репозитория для работы с проектами
type StatusRepository interface {
	CreateStatus(ctx context.Context, status *model.Status) (*model.Status, error)
	ListStatuses(ctx context.Context, projectID uuid.UUID) ([]*model.Status, error)
	UpdateStatus(ctx context.Context, statusID uuid.UUID, req *model.UpdateStatusRequest) (*model.Status, error)
	GetStatusByUUID(ctx context.Context, statusID uuid.UUID) (*model.Status, error)
	DeleteStatus(ctx context.Context, statusID uuid.UUID) error
}
