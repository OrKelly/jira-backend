package project

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/model"
	"github.com/google/uuid"
)

func (s *service) CreateProject(ctx context.Context, project *model.Project) (*model.Project, error) {
	// ToDo назначение роли пользователю, когда будет ролевая система
	project.ID = uuid.New()
	return s.projectRepository.CreateProject(ctx, project)
}
