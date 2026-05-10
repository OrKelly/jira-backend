package converter

import (
	"github.com/OrKelly/jira-backend/project/internal/model"
	projectV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/project/v1"
)

func FromRequestCreateToModelProject(req *projectV1.CreateProjectRequest) *model.Project {
	return &model.Project{
		Name:        req.Name,
		Description: req.Description,
		Tags:        req.Tags,
	}
}

func FromModelProjectToGetResponse(project *model.Project) *projectV1.GetProjectResponse {
	return &projectV1.GetProjectResponse{
		ID:          project.ID,
		Name:        project.Name,
		Description: project.Description,
		Tags:        project.Tags,
	}
}

func FromUpdateRequestToModelUpdateRequest(req *projectV1.UpdateProjectRequest) *model.UpdateProjectRequest {
	updateRequest := &model.UpdateProjectRequest{}
	if req.Name.Set {
		updateRequest.Name = &req.Name.Value
	}
	if req.Description.Set {
		updateRequest.Description = &req.Description.Value
	}
	if req.Tags.Set {
		updateRequest.Tags = &req.Tags.Value
	}
	return updateRequest
}

func FromModelProjectToUpdateResponse(project *model.Project) *projectV1.UpdateProjectResponse {
	return &projectV1.UpdateProjectResponse{
		ID:          project.ID,
		Name:        project.Name,
		Description: project.Description,
		Tags:        project.Tags,
	}
}

func FromListParamsToModelFilters(params projectV1.ListProjectsParams) *model.ProjectFilters {
	filters := &model.ProjectFilters{}
	if params.PageSize.Set {
		filters.PageSize = &params.PageSize.Value
	}
	if params.Page.Set {
		filters.Page = &params.Page.Value
	}
	if params.Archived.Set {
		filters.Archived = &params.Archived.Value
	}
	if params.Search.Set {
		filters.Search = &params.Search.Value
	}
	return filters
}

func FromModelProjectToListProject(project *model.Project) projectV1.Project {
	return projectV1.Project{
		ID:         project.ID,
		Name:       project.Name,
		Tags:       project.Tags,
		IsArchived: project.IsArchived,
		CreatedAt:  project.CreatedAt,
	}
}
