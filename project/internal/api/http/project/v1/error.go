package v1

import (
	"context"
	projectV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/project/v1"
	"net/http"
)

func (a *api) NewError(ctx context.Context, err error) *projectV1.GenericErrorStatusCode {
	return &projectV1.GenericErrorStatusCode{
		StatusCode: http.StatusInternalServerError,
		Response: projectV1.GenericError{
			Code:    projectV1.NewOptInt(http.StatusInternalServerError),
			Message: projectV1.NewOptString(err.Error()),
		},
	}
}
