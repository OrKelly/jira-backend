package status

import (
	"context"
	"github.com/google/uuid"
)

func (s *service) DeleteStatus(ctx context.Context, statusID uuid.UUID) error {
	_, err := s.statusRepository.GetStatusByUUID(ctx, statusID)
	if err != nil {
		return err
	}
	return s.statusRepository.DeleteStatus(ctx, statusID)
}
