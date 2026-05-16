package status

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/model"
	"github.com/google/uuid"
)

func (s *service) CreateStatus(ctx context.Context, status *model.Status) (*model.Status, error) {
	// ToDo проверка по ролевой
	status.ID = uuid.New()
	return s.statusRepository.CreateStatus(ctx, status)
}
