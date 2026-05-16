package v1

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/model"
	projectV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/project/v1"
	"github.com/go-faster/errors"
	"net/http"
)

// DeleteStatus удаляет указанный статус
func (a *api) DeleteStatus(ctx context.Context, params projectV1.DeleteStatusParams) (projectV1.DeleteStatusRes, error) {
	err := a.statusService.DeleteStatus(ctx, params.StatusID)
	if err != nil {
		if errors.Is(err, model.ErrStatusNotFound) {
			return &projectV1.NotFoundError{
				Code:    http.StatusNotFound,
				Message: "Указанный вами статус не найден",
			}, nil
		}
		return nil, err
	}
	return &projectV1.DeleteStatusNoContent{}, nil
}
