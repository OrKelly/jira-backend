package user

import (
	"context"
	"github.com/OrKelly/jira-backend/iam/internal/model"
)

func (s *service) GetUser(ctx context.Context, userUUID string) (*model.User, error) {
	return s.userRepo.GetUserByUUID(ctx, userUUID)
}
