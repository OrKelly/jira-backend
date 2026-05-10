package project

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/model"
	"github.com/google/uuid"
)

func (s *service) UpdateProject(
	ctx context.Context,
	projectID uuid.UUID,
	req *model.UpdateProjectRequest,
) (*model.Project, error) {
	_, err := s.projectRepository.GetProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	// ToDo проверка по ролевой, есть ли доступ к проекту, когда будут роли и пользователи ролей
	project, err := s.projectRepository.UpdateProject(ctx, projectID, req)
	if err != nil {
		return nil, err
	}
	return project, nil
}
