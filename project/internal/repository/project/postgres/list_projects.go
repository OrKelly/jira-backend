package postgres

import (
	"context"
	"database/sql"
	sq "github.com/Masterminds/squirrel"
	"github.com/OrKelly/jira-backend/project/internal/model"
	"github.com/OrKelly/jira-backend/project/internal/repository/converter"
	repoModel "github.com/OrKelly/jira-backend/project/internal/repository/model"
	"github.com/go-faster/errors"
)

func (r *repository) ListProjects(
	ctx context.Context,
	filters *model.ProjectFilters,
) ([]*model.Project, int, error) {
	baseBuilder := sq.Select("*").
		From("projects").
		PlaceholderFormat(sq.Dollar)

	baseBuilder = converter.FromModelFiltersToSqlFilters(baseBuilder, filters)

	countBuilder := sq.Select("COUNT(*)").
		FromSelect(baseBuilder, "filtered_projects").
		PlaceholderFormat(sq.Dollar)

	countQuery, countArgs, err := countBuilder.ToSql()
	if err != nil {
		return nil, 0, err
	}

	var total int
	err = r.con.QueryRow(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return []*model.Project{}, 0, nil
		}
		return nil, 0, err
	}

	if total == 0 {
		return []*model.Project{}, 0, nil
	}

	dataBuilder := sq.Select("id", "name", "description", "tags", "is_archived", "created_at", "updated_at").
		FromSelect(baseBuilder, "filtered_projects").
		PlaceholderFormat(sq.Dollar)

	dataBuilder = converter.FromModelPaginationToSQlPagination(dataBuilder, *filters.Page, *filters.PageSize)

	query, args, err := dataBuilder.ToSql()
	if err != nil {
		return nil, 0, err
	}
	var repoProjects []*repoModel.RepoProject
	rows, err := r.con.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var repoProject repoModel.RepoProject
		err = rows.Scan(
			&repoProject.ID,
			&repoProject.Name,
			&repoProject.Description,
			&repoProject.Tags,
			&repoProject.IsArchived,
			&repoProject.CreatedAt,
			&repoProject.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		repoProjects = append(repoProjects, &repoProject)
	}
	projects := make([]*model.Project, len(repoProjects))
	for i, repoProject := range repoProjects {
		projects[i] = converter.FromRepoProjectToModelProject(*repoProject)
	}
	return projects, total, nil
}
