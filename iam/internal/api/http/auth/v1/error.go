package v1

import (
	"context"
	authV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/iam/v1"
	"net/http"
)

func (a *api) NewError(ctx context.Context, err error) *authV1.GenericErrorStatusCode {
	return &authV1.GenericErrorStatusCode{
		StatusCode: http.StatusInternalServerError,
		Response: authV1.GenericError{
			Code:    authV1.NewOptInt(http.StatusInternalServerError),
			Message: authV1.NewOptString(err.Error()),
		},
	}
}
