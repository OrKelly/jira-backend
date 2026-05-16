package status

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/model"
	"github.com/google/uuid"
)

func (s *service) UpdateStatus(ctx context.Context, statusID uuid.UUID, req *model.UpdateStatusRequest) (*model.Status, error) {
	_, err := s.statusRepository.GetStatusByUUID(ctx, statusID)
	if err != nil {
		return nil, err
	}
	// ToDo проверка по ролевой
	status, err := s.statusRepository.UpdateStatus(ctx, statusID, req)
	if err != nil {
		return nil, err
	}
	return status, nil
}
