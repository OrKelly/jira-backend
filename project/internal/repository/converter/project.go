package converter

import (
	"github.com/OrKelly/jira-backend/project/internal/model"
	repoModel "github.com/OrKelly/jira-backend/project/internal/repository/model"
)

func FromRepoProjectToModelProject(repoProject repoModel.RepoProject) *model.Project {
	return &model.Project{
		ID:          repoProject.ID,
		Name:        repoProject.Name,
		Description: repoProject.Description,
		Tags:        repoProject.Tags,
		IsArchived:  repoProject.IsArchived,
		CreatedAt:   repoProject.CreatedAt,
		UpdatedAt:   repoProject.UpdatedAt,
	}
}
