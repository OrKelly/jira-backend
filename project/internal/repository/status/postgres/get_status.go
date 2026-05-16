package postgres

import (
	"context"
	"database/sql"
	"errors"
	sq "github.com/Masterminds/squirrel"
	"github.com/OrKelly/jira-backend/project/internal/model"
	"github.com/OrKelly/jira-backend/project/internal/repository/converter"
	repoModel "github.com/OrKelly/jira-backend/project/internal/repository/model"
	"github.com/google/uuid"
)

// GetStatusByUUID получает статус по его UUID
func (r *repository) GetStatusByUUID(ctx context.Context, statusID uuid.UUID) (*model.Status, error) {
	builderSelect := sq.Select(
		"id",
		"project_id",
		"name",
		"category",
		"color",
		"position",
		"is_default",
		"is_resolved",
	).
		PlaceholderFormat(sq.Dollar).
		From("project_statuses").
		Where(sq.Eq{"id": statusID}).
		Limit(1)
	query, args, err := builderSelect.ToSql()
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
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrStatusNotFound
		}
	}
	return converter.FromRepoStatusToModelStatus(&repoStatus), nil
}
