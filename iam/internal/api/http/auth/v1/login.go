package v1

import (
	"context"
	"errors"
	"github.com/OrKelly/jira-backend/iam/internal/api/http/converter"
	"github.com/OrKelly/jira-backend/iam/internal/model"
	authV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/iam/v1"
	"net/http"
)

func (a *api) UserAuthentication(ctx context.Context, req *authV1.LoginRequest) (authV1.UserAuthenticationRes, error) {
	loginInfo := converter.FromLoginRequestToRequestModel(req)
	tokenPair, err := a.service.Login(ctx, loginInfo)
	if err != nil {
		if errors.Is(err, model.ErrInvalidCredentials) {
			return &authV1.UnauthorizedError{
				Code:    http.StatusUnauthorized,
				Message: "Указана неверная связка логин/пароль",
			}, nil
		}
		return nil, err
	}
	return &authV1.LoginResponse{Tokens: converter.FromTokenPairModelToResponse(tokenPair)}, nil
}
