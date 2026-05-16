package postgres

import (
	"context"
	sq "github.com/Masterminds/squirrel"
	"github.com/OrKelly/jira-backend/project/internal/model"
	"github.com/OrKelly/jira-backend/project/internal/repository/converter"
	repoModel "github.com/OrKelly/jira-backend/project/internal/repository/model"
	"github.com/google/uuid"
	"time"
)

// UpdateProject обновляет информаци о проекте
func (r *repository) UpdateProject(ctx context.Context, projectID uuid.UUID, req *model.UpdateProjectRequest) (*model.Project, error) {
	builder := sq.Update("projects").
		PlaceholderFormat(sq.Dollar).
		Where(sq.Eq{"id": projectID}).
		Set("updated_at", time.Now())

	if req.Name != nil {
		builder = builder.Set("name", *req.Name)
	}
	if req.Description != nil {
		builder = builder.Set("description", *req.Description)
	}
	if req.Tags != nil {
		builder = builder.Set("tags", *req.Tags)
	}
	if req.IsArchived != nil {
		builder = builder.Set("is_archived", *req.IsArchived)
	}

	builder = builder.Suffix("RETURNING id, name, description, tags, is_archived, created_at, updated_at")

	query, args, err := builder.ToSql()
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
		return nil, err
	}
	return converter.FromRepoProjectToModelProject(repoProject), nil
}
