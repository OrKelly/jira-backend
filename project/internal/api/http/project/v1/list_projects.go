package v1

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/api/http/converter"
	projectV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/project/v1"
)

// ListProjects получить список доступных пользователю проектов
func (a *api) ListProjects(ctx context.Context, params projectV1.ListProjectsParams) (projectV1.ListProjectsRes, error) {
	projects, total, err := a.projectService.ListProjects(ctx, converter.FromListParamsToModelFilters(params))
	if err != nil {
		return nil, err
	}
	convertedProjects := make([]projectV1.Project, len(projects))
	for i, project := range projects {
		convertedProjects[i] = converter.FromModelProjectToListProject(project)
	}
	return &projectV1.ListProjectResponse{
		Projects: convertedProjects,
		Total:    total,
		Page:     params.Page.Value,
		PageSize: params.PageSize.Value,
	}, nil
}
