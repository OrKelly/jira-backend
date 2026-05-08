package postgres

import (
	"context"
	sq "github.com/Masterminds/squirrel"
	"github.com/OrKelly/jira-backend/iam/internal/model"
	"github.com/OrKelly/jira-backend/iam/internal/repository/converter"
	repoModel "github.com/OrKelly/jira-backend/iam/internal/repository/model"
)

func (r *repository) getNotificationMethods(ctx context.Context, userUUID string) ([]model.NotificationMethod, error) {
	builderSelect := sq.Select("provider", "source").
		From("notification_methods").
		PlaceholderFormat(sq.Dollar).
		Where(sq.Eq{"user_uuid": userUUID})

	query, args, err := builderSelect.ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := r.con.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var repoMethods []repoModel.RepositoryNotificationMethod
	for rows.Next() {
		var method repoModel.RepositoryNotificationMethod
		err := rows.Scan(&method.Provider, &method.Source)
		if err != nil {
			return nil, err
		}
		repoMethods = append(repoMethods, method)
	}
	if err != nil {
		return nil, err
	}
	var methods []model.NotificationMethod
	for _, repoMethod := range repoMethods {
		method := converter.FromNotificationMethodRepositoryToNotificationMethodModel(repoMethod)
		methods = append(methods, *method)
	}
	return methods, nil

}
