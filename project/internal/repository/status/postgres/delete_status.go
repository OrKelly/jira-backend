package postgres

import (
	"context"
	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
)

// DeleteStatus удаляет статус с указанным UUID
func (r *repository) DeleteStatus(ctx context.Context, statusID uuid.UUID) error {
	deleteBuilder := sq.Delete("project_statuses").PlaceholderFormat(sq.Dollar).Where(sq.Eq{"id": statusID})
	query, args, err := deleteBuilder.ToSql()
	if err != nil {
		return err
	}
	_, err = r.con.Exec(ctx, query, args...)
	return err
}
