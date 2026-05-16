package postgres

import (
	"context"
	"errors"
	sq "github.com/Masterminds/squirrel"
	"github.com/OrKelly/jira-backend/project/internal/model"
	"github.com/jackc/pgx/v5/pgconn"
)

// CreateStatus создает новый статус проекта
func (r *repository) CreateStatus(ctx context.Context, status *model.Status) (*model.Status, error) {
	builderInsert := sq.Insert("project_statuses").
		PlaceholderFormat(sq.Dollar).
		Columns(
			"id",
			"project_id",
			"name",
			"category",
			"color",
			"position",
			"is_default",
			"is_resolved",
		).
		Values(
			status.ID,
			status.ProjectID,
			status.Name,
			status.Category,
			status.Color,
			status.Position,
			status.IsDefault,
			status.IsResolved,
		)
	query, args, err := builderInsert.ToSql()
	if err != nil {
		return nil, err
	}
	_, err = r.con.Exec(ctx, query, args...)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, model.ErrStatusAlreadyExists
		}
		return nil, err
	}
	return status, nil
}
