package service

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/model"
	"github.com/google/uuid"
)

// ProjectService сервис для работы с проектами
type ProjectService interface {
	CreateProject(ctx context.Context, project *model.Project) (*model.Project, error)
	ListProjects(ctx context.Context, filters *model.ProjectFilters) ([]*model.Project, int, error)
	GetProject(ctx context.Context, projectID uuid.UUID) (*model.Project, error)
	UpdateProject(ctx context.Context, projectID uuid.UUID, req *model.UpdateProjectRequest) (*model.Project, error)
	ArchiveProject(ctx context.Context, projectID uuid.UUID) error
	UnArchiveProject(ctx context.Context, projectID uuid.UUID) error
}

// StatusService сервис для работы со статусами проекта
type StatusService interface {
	CreateStatus(ctx context.Context, status *model.Status) (*model.Status, error)
	ListStatuses(ctx context.Context, projectID uuid.UUID) ([]*model.Status, error)
	UpdateStatus(ctx context.Context, statusID uuid.UUID, req *model.UpdateStatusRequest) (*model.Status, error)
	DeleteStatus(ctx context.Context, statusID uuid.UUID) error
}
