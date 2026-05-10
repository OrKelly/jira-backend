package model

// ProjectFilters фильтры для проектов
type ProjectFilters struct {
	Page     *int
	PageSize *int
	Archived *bool
	Search   *string
}
