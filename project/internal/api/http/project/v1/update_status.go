package v1

import (
	"context"
	"errors"
	"github.com/OrKelly/jira-backend/project/internal/api/http/converter"
	"github.com/OrKelly/jira-backend/project/internal/model"
	projectV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/project/v1"
	"net/http"
)

// UpdateStatus обновляет информацию о статусе
func (a *api) UpdateStatus(
	ctx context.Context,
	req *projectV1.UpdateStatusRequest,
	params projectV1.UpdateStatusParams,
) (projectV1.UpdateStatusRes, error) {
	updateReq := converter.FromUpdateRequestToModelUpdateRequestStatus(req)
	updatedStatus, err := a.statusService.UpdateStatus(ctx, params.StatusID, updateReq)
	if err != nil {
		if errors.Is(err, model.ErrStatusNotFound) {
			return &projectV1.NotFoundError{
				Code:    http.StatusNotFound,
				Message: "Указанный вами статус не найден",
			}, nil
		}
		return nil, err
	}
	return converter.FromModelStatusToResponseStatus(updatedStatus), nil
}
