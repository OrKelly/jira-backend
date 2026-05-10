package project

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/model"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

func (s *service) UnArchiveProject(ctx context.Context, projectID uuid.UUID) error {
	// ToDo проверка по ролевой
	project, err := s.projectRepository.GetProject(ctx, projectID)
	if err != nil {
		return err
	}
	if !project.IsArchived {
		return model.ErrProjectNotArchived
	}
	_, err = s.projectRepository.UpdateProject(
		ctx,
		projectID,
		&model.UpdateProjectRequest{IsArchived: lo.ToPtr(false)},
	)
	if err != nil {
		return err
	}
	return nil
}
