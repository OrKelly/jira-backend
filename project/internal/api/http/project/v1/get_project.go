package v1

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/api/http/converter"
	"github.com/OrKelly/jira-backend/project/internal/model"
	projectV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/project/v1"
	"github.com/go-faster/errors"
	"net/http"
)

// GetProject полуить информацию о проекте
func (a *api) GetProject(ctx context.Context, params projectV1.GetProjectParams) (projectV1.GetProjectRes, error) {
	project, err := a.projectService.GetProject(ctx, params.ProjectID)
	if err != nil {
		if errors.Is(err, model.ErrProjectNotFound) {
			return &projectV1.NotFoundError{
				Code:    http.StatusNotFound,
				Message: "Проект с таким UUID не найден",
			}, nil
		}
		return nil, err
	}
	return converter.FromModelProjectToGetResponse(project), nil
}
