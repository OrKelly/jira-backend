package v1

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/model"
	projectV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/project/v1"
	"github.com/go-faster/errors"
	"net/http"
)

// UnArchiveProject достать проект из архива
func (a *api) UnArchiveProject(
	ctx context.Context,
	params projectV1.UnArchiveProjectParams,
) (projectV1.UnArchiveProjectRes, error) {
	err := a.projectService.UnArchiveProject(ctx, params.ProjectID)
	if err != nil {
		if errors.Is(err, model.ErrProjectNotFound) {
			return &projectV1.NotFoundError{
				Code:    http.StatusNotFound,
				Message: "Проект с таким UUID не найден",
			}, nil
		}
		if errors.Is(err, model.ErrProjectNotArchived) {
			return &projectV1.ConflictError{
				Code:    http.StatusConflict,
				Message: "Проект не находится в архиве",
			}, nil
		}
		return nil, err
	}
	return &projectV1.UnArchiveProjectOK{}, nil
}
