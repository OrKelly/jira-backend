package v1

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/api/http/converter"
	"github.com/OrKelly/jira-backend/project/internal/model"
	projectV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/project/v1"
	"github.com/go-faster/errors"
	"net/http"
)

// UpdateProject обновить информацию о проекте
func (a *api) UpdateProject(
	ctx context.Context,
	req *projectV1.UpdateProjectRequest,
	params projectV1.UpdateProjectParams,
) (projectV1.UpdateProjectRes, error) {
	updateReq := converter.FromUpdateRequestToModelUpdateRequest(req)
	updatedProject, err := a.projectService.UpdateProject(ctx, params.ProjectID, updateReq)
	if err != nil {
		if errors.Is(err, model.ErrProjectNotFound) {
			return &projectV1.NotFoundError{
				Code:    http.StatusNotFound,
				Message: "Проект с таким UUID не найден",
			}, nil
		}
		return nil, err
	}
	return converter.FromModelProjectToUpdateResponse(updatedProject), err
}
