package v1

import (
	"context"
	"github.com/OrKelly/jira-backend/project/internal/api/http/converter"
	projectV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/project/v1"
)

// ListStatuses получить список список статусов проекта
func (a *api) ListStatuses(ctx context.Context, params projectV1.ListStatusesParams) (projectV1.ListStatusesRes, error) {
	statuses, err := a.statusService.ListStatuses(ctx, params.ProjectID)
	if err != nil {
		return nil, err
	}
	convertedStatuses := make([]projectV1.Status, len(statuses))
	for i, status := range statuses {
		convertedStatuses[i] = *converter.FromModelStatusToResponseStatus(status)
	}
	return &projectV1.ListStatusResponse{Statuses: convertedStatuses}, nil
}
