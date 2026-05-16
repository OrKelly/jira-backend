package postgres

import (
	"context"
	sq "github.com/Masterminds/squirrel"
	"github.com/OrKelly/jira-backend/project/internal/model"
	"github.com/OrKelly/jira-backend/project/internal/repository/converter"
	repoModel "github.com/OrKelly/jira-backend/project/internal/repository/model"
	"github.com/google/uuid"
)

func (r *repository) UpdateStatus(ctx context.Context, statusID uuid.UUID, req *model.UpdateStatusRequest) (*model.Status, error) {
	updateBuilder := sq.Update("project_statuses").
		PlaceholderFormat(sq.Dollar).
		Where(sq.Eq{"id": statusID})
	if req.Name != nil {
		updateBuilder = updateBuilder.Set("name", *req.Name)
	}
	if req.Category != nil {
		updateBuilder = updateBuilder.Set("category", *req.Category)
	}
	if req.Color != nil {
		updateBuilder = updateBuilder.Set("color", *req.Color)
	}
	if req.Position != nil {
		updateBuilder = updateBuilder.Set("position", *req.Position)
	}
	if req.IsDefault != nil {
		updateBuilder = updateBuilder.Set("is_default", *req.IsDefault)
	}
	if req.IsResolved != nil {
		updateBuilder = updateBuilder.Set("is_resolved", *req.IsResolved)
	}
	updateBuilder = updateBuilder.Suffix(
		"RETURNING id, project_id, name, category, color, position, is_default, is_resolved")
	query, args, err := updateBuilder.ToSql()
	if err != nil {
		return nil, err
	}
	var repoStatus repoModel.RepoStatus
	err = r.con.QueryRow(ctx, query, args...).Scan(
		&repoStatus.ID,
		&repoStatus.ProjectID,
		&repoStatus.Name,
		&repoStatus.Category,
		&repoStatus.Color,
		&repoStatus.Position,
		&repoStatus.IsDefault,
		&repoStatus.IsResolved,
	)
	if err != nil {
		return nil, err
	}
	return converter.FromRepoStatusToModelStatus(&repoStatus), err
}
