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

// ListStatuses получает все статусы указанного проекта
func (r *repository) ListStatuses(ctx context.Context, projectID uuid.UUID) ([]*model.Status, error) {
	selectBuilder := sq.Select(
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
		OrderBy("position").
		Where(sq.Eq{"project_id": projectID})
	query, args, err := selectBuilder.ToSql()
	if err != nil {
		return nil, err
	}
	var repoStatuses []*repoModel.RepoStatus
	rows, err := r.con.Query(ctx, query, args...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var repoStatus repoModel.RepoStatus
		err = rows.Scan(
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
		repoStatuses = append(repoStatuses, &repoStatus)
	}
	statuses := make([]*model.Status, len(repoStatuses))
	for i, repoStatus := range repoStatuses {
		statuses[i] = converter.FromRepoStatusToModelStatus(repoStatus)
	}
	return statuses, nil
}
