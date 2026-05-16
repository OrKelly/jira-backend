package v1

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/model"
	projectV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/project/v1"
	"github.com/go-faster/errors"
	"net/http"
)

// ArchiveProject хендлер для архивации проекта
func (a *api) ArchiveProject(
	ctx context.Context,
	params projectV1.ArchiveProjectParams,
) (projectV1.ArchiveProjectRes, error) {
	err := a.projectService.ArchiveProject(ctx, params.ProjectID)
	if err != nil {
		if errors.Is(err, model.ErrProjectNotFound) {
			return &projectV1.NotFoundError{
				Code:    http.StatusNotFound,
				Message: "Проект с таким UUID не найден",
			}, nil
		}
		if errors.Is(err, model.ErrProjectAlreadyArchived) {
			return &projectV1.ConflictError{
				Code:    http.StatusConflict,
				Message: "Проект уже находится в архиве",
			}, nil
		}
		return nil, err
	}
	return &projectV1.ArchiveProjectOK{}, nil
}
