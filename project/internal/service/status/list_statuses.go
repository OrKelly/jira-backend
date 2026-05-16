package status

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/model"
	"github.com/google/uuid"
)

func (s *service) ListStatuses(ctx context.Context, projectID uuid.UUID) ([]*model.Status, error) {
	return s.statusRepository.ListStatuses(ctx, projectID)
}
