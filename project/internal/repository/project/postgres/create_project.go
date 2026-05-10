package postgres

import (
	"context"
	sq "github.com/Masterminds/squirrel"
	"github.com/OrKelly/jira-backend/project/internal/model"
)

// CreateProject создает новый проект в БД
func (r *repository) CreateProject(ctx context.Context, project *model.Project) (*model.Project, error) {
	builderInsert := sq.Insert("projects").
		PlaceholderFormat(sq.Dollar).
		Columns("id", "name", "description", "tags").
		Values(project.ID, project.Name, project.Description, project.Tags)
	query, args, err := builderInsert.ToSql()
	if err != nil {
		return nil, err
	}
	_, err = r.con.Exec(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return project, nil
}
