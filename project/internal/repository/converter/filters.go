package converter

import (
	sq "github.com/Masterminds/squirrel"
	"github.com/OrKelly/jira-backend/project/internal/model"
	"github.com/samber/lo"
)

func FromModelFiltersToSqlFilters(builder sq.SelectBuilder, filters *model.ProjectFilters) sq.SelectBuilder {
	if filters == nil {
		return builder
	}

	if !lo.FromPtr(filters.Archived) {
		builder = builder.Where(sq.Eq{"is_archived": false})
	}

	if lo.FromPtr(filters.Search) != "" {
		searchPattern := "%" + lo.FromPtr(filters.Search) + "%"
		builder = builder.Where(sq.Or{
			sq.ILike{"name": searchPattern},
			sq.ILike{"description": searchPattern},
		})
	}

	return builder
}

func FromModelPaginationToSQlPagination(builder sq.SelectBuilder, page, pageSize int) sq.SelectBuilder {
	limit := pageSize
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}

	return builder.
		OrderBy("created_at DESC").
		Limit(uint64(limit)).
		Offset(uint64(offset))
}
