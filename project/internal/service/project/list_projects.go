package project

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/model"
)

func (s *service) ListProjects(ctx context.Context, filters *model.ProjectFilters) ([]*model.Project, int, error) {
	// ToDo фильтр только по доступным пользователю
	return s.projectRepository.ListProjects(ctx, filters)
}
