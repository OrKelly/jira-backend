package v1

import (
	"context"
	"errors"
	"github.com/OrKelly/jira-backend/iam/internal/api/grpc/converter"
	"github.com/OrKelly/jira-backend/iam/internal/model"
	userV1 "github.com/OrKelly/jira-backend/shared/pkg/proto/user/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *api) GetUserByID(ctx context.Context, request *userV1.GetUserByIDRequest) (*userV1.GetUserByIDResponse, error) {
	user, err := a.service.GetUser(ctx, request.GetUserId())
	if err != nil {
		if errors.Is(err, model.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "Пользователь с таким ID не найден")
		}
		return nil, status.Error(codes.Internal, "Internal Server Error")
	}
	return &userV1.GetUserByIDResponse{User: converter.FromModelUserToProtoUser(user)}, nil
}
