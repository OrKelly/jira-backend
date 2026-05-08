package postgres

import (
	"context"
	sq "github.com/Masterminds/squirrel"
	"github.com/OrKelly/jira-backend/iam/internal/model"
	"github.com/OrKelly/jira-backend/iam/internal/repository/converter"
)

// CreateUser создает пользователя в БД
func (r *repository) CreateUser(ctx context.Context, user *model.User) (*model.User, error) {
	tx, err := r.con.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
			return
		}
	}()
	builderInsert := sq.Insert("users").
		Columns("id", "email", "first_name", "last_name", "patronymic", "password_hash").
		PlaceholderFormat(sq.Dollar).
		Values(user.ID, user.Email, user.FirstName, user.LastName, user.Patronymic, user.PasswordHash)
	query, args, err := builderInsert.ToSql()
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	for _, method := range user.NotificationMethods {
		repoMethod := converter.FromNotificationMethodToRepositoryNotificationMethodModel(method)
		builderNotification := sq.Insert("notification_methods").
			PlaceholderFormat(sq.Dollar).
			Columns("user_uuid", "provider", "source").
			Values(user.ID, repoMethod.Provider, repoMethod.Source)
		query, args, err = builderNotification.ToSql()
		if err != nil {
			return nil, err
		}

		_, err = tx.Exec(ctx, query, args...)
		if err != nil {
			return nil, err
		}
	}
	err = tx.Commit(ctx)
	if err != nil {
		return nil, err
	}
	return user, nil
}
