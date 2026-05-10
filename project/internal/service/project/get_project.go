package project

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/model"
	"github.com/google/uuid"
)

func (s *service) GetProject(ctx context.Context, projectID uuid.UUID) (*model.Project, error) {
	project, err := s.projectRepository.GetProject(ctx, projectID)
	// ToDo проверка на members, когда они будут и статусы
	if err != nil {
		return nil, err
	}
	return project, nil
}
