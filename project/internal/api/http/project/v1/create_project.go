package v1

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/api/http/converter"
	projectV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/project/v1"
)

// CreateProject завести новый проект
func (a *api) CreateProject(
	ctx context.Context,
	req *projectV1.CreateProjectRequest,
) (projectV1.CreateProjectRes, error) {
	project := converter.FromRequestCreateToModelProject(req)
	createdProject, err := a.projectService.CreateProject(ctx, project)
	if err != nil {
		return nil, err
	}
	return &projectV1.CreateProjectResponse{
		ProjectID: createdProject.ID,
	}, nil
}
