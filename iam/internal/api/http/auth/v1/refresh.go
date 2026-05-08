package v1

import (
	"context"
	"errors"
	"github.com/OrKelly/jira-backend/iam/internal/api/http/converter"
	"github.com/OrKelly/jira-backend/iam/internal/model"
	authV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/iam/v1"
	"net/http"
)

func (a *api) TokenRefresh(ctx context.Context, req *authV1.RefreshRequest) (authV1.TokenRefreshRes, error) {
	tokenPair, err := a.service.RefreshToken(ctx, req.GetRefreshToken())
	if err != nil {
		if errors.Is(err, model.ErrInvalidRefreshToken) {
			return &authV1.UnauthorizedError{
				Code:    http.StatusUnauthorized,
				Message: "Токен недейстивителен или его срок жизни истек",
			}, nil
		}
		if errors.Is(err, model.ErrUserNotFound) {
			return &authV1.NotFoundError{
				Code:    http.StatusNotFound,
				Message: "Пользователь не найден",
			}, nil
		}
		return nil, err
	}
	return &authV1.RefreshResponse{Tokens: converter.FromTokenPairModelToResponse(tokenPair)}, nil
}
