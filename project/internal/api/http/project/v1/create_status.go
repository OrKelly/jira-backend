package v1

import (
	"context"
	"errors"
	"github.com/OrKelly/jira-backend/project/internal/api/http/converter"
	"github.com/OrKelly/jira-backend/project/internal/model"
	projectV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/project/v1"
	"net/http"
)

// CreateStatus создать новый статус для задач
func (a *api) CreateStatus(
	ctx context.Context,
	req *projectV1.CreateStatusRequest,
	params projectV1.CreateStatusParams,
) (projectV1.CreateStatusRes, error) {
	status := converter.FromStatusCreateRequestToModelStatus(req)
	status.ProjectID = params.ProjectID
	createdStatus, err := a.statusService.CreateStatus(ctx, status)
	if err != nil {
		if errors.Is(err, model.ErrStatusAlreadyExists) {
			return &projectV1.ConflictError{
				Code:    http.StatusConflict,
				Message: "Статус с таким именем уже есть в этом проекте",
			}, nil
		}
		return nil, err
	}
	return converter.FromModelStatusToResponseStatus(createdStatus), nil
}
