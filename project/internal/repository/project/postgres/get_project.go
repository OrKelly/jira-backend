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

// GetProject получает проект из БД по ID
func (r *repository) GetProject(ctx context.Context, projectID uuid.UUID) (*model.Project, error) {
	builderSelect := sq.Select("id", "name", "description", "tags", "is_archived", "created_at", "updated_at").
		From("projects").
		PlaceholderFormat(sq.Dollar).
		Where(sq.Eq{"id": projectID})
	query, args, err := builderSelect.ToSql()
	if err != nil {
		return nil, err
	}
	var repoProject repoModel.RepoProject
	err = r.con.QueryRow(ctx, query, args...).Scan(
		&repoProject.ID,
		&repoProject.Name,
		&repoProject.Description,
		&repoProject.Tags,
		&repoProject.IsArchived,
		&repoProject.CreatedAt,
		&repoProject.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrProjectNotFound
		}
		return nil, err
	}
	return converter.FromRepoProjectToModelProject(repoProject), nil
}
