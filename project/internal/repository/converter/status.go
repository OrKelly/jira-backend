package converter

import (
	"github.com/OrKelly/jira-backend/project/internal/model"
	repoModel "github.com/OrKelly/jira-backend/project/internal/repository/model"
)

func FromRepoStatusToModelStatus(repoStatus *repoModel.RepoStatus) *model.Status {
	return &model.Status{
		ID:         repoStatus.ID,
		ProjectID:  repoStatus.ProjectID,
		Name:       repoStatus.Name,
		Category:   repoStatus.Category,
		Color:      repoStatus.Color,
		Position:   repoStatus.Position,
		IsDefault:  repoStatus.IsDefault,
		IsResolved: repoStatus.IsResolved,
	}
}
