package v1

import (
	"context"
	"errors"
	"github.com/OrKelly/jira-backend/iam/internal/api/http/converter"
	"github.com/OrKelly/jira-backend/iam/internal/model"
	authV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/iam/v1"
	"net/http"
)

func (a *api) UserRegister(ctx context.Context, req *authV1.RegisterRequest) (authV1.UserRegisterRes, error) {
	registerInfo := converter.FromRegisterRequestToRequestModel(req)
	user, err := a.service.Register(ctx, registerInfo)
	if err != nil {
		if errors.Is(err, model.ErrUserAlreadyExists) {
			return &authV1.ConflictError{
				Code:    http.StatusConflict,
				Message: "Пользователь с таким email уже существует",
			}, nil
		}
		return &authV1.InternalServerError{
			Code:    http.StatusInternalServerError,
			Message: "Произошла ошибка при обработке запроса. Повторите попытку позже.",
		}, nil
	}
	return &authV1.RegisterResponse{UserUUID: user.ID}, nil
}
