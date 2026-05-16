package converter

import (
	"github.com/OrKelly/jira-backend/project/internal/model"
	projectV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/project/v1"
)

func FromStatusCreateRequestToModelStatus(req *projectV1.CreateStatusRequest) *model.Status {
	return &model.Status{
		Name:       req.Name,
		Category:   req.Category,
		Color:      req.Color,
		Position:   req.Position,
		IsDefault:  req.IsDefault,
		IsResolved: req.IsResolved,
	}
}

func FromModelStatusToResponseStatus(status *model.Status) *projectV1.Status {
	return &projectV1.Status{
		ID:         status.ID,
		Name:       status.Name,
		Category:   status.Category,
		Color:      status.Color,
		Position:   status.Position,
		IsDefault:  status.IsDefault,
		IsResolved: status.IsResolved,
	}
}

func FromUpdateRequestToModelUpdateRequestStatus(req *projectV1.UpdateStatusRequest) *model.UpdateStatusRequest {
	updateRequest := &model.UpdateStatusRequest{}
	if req.Name.Set {
		updateRequest.Name = &req.Name.Value
	}
	if req.Category.Set {
		updateRequest.Category = &req.Category.Value
	}
	if req.Color.Set {
		updateRequest.Color = &req.Color.Value
	}
	if req.Position.Set {
		updateRequest.Position = &req.Position.Value
	}
	if req.IsDefault.Set {
		updateRequest.IsDefault = &req.IsDefault.Value
	}
	if req.IsResolved.Set {
		updateRequest.IsResolved = &req.IsResolved.Value
	}
	return updateRequest
}
