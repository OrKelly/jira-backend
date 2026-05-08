package postgres

import (
	"context"
	"database/sql"
	"errors"
	sq "github.com/Masterminds/squirrel"
	"github.com/OrKelly/jira-backend/iam/internal/model"
	"github.com/OrKelly/jira-backend/iam/internal/repository/converter"
	repoModel "github.com/OrKelly/jira-backend/iam/internal/repository/model"
)

// GetUserByEmail метод для получения пользователя по его email
func (r *repository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	builderSelect := sq.Select("id", "email", "first_name", "last_name", "patronymic", "password_hash", "created_at", "updated_at").
		From("users").
		PlaceholderFormat(sq.Dollar).
		Where(sq.Eq{"email": email}).
		Limit(1)
	query, args, err := builderSelect.ToSql()
	if err != nil {
		return nil, err
	}
	var repoUser repoModel.RepositoryUser
	err = r.con.QueryRow(ctx, query, args...).Scan(
		&repoUser.ID,
		&repoUser.Email,
		&repoUser.FirstName,
		&repoUser.LastName,
		&repoUser.Patronymic,
		&repoUser.PasswordHash,
		&repoUser.CreatedAt,
		&repoUser.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrUserNotFound
		}
		return nil, err
	}
	notificationMethods, err := r.getNotificationMethods(ctx, repoUser.ID)
	if err != nil {
		return nil, err
	}
	convertedUser, err := converter.ToModelUserFromRepositoryUserModel(&repoUser, notificationMethods)
	if err != nil {
		return nil, err
	}
	return convertedUser, nil
}
