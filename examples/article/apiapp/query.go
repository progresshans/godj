package apiapp

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/progresshans/godj/api/parameters"
	"github.com/progresshans/godj/examples/article/articleapp"
	"github.com/progresshans/godj/validation"
)

const codeInvalid validation.Code = "invalid"

type listQuery struct {
	search, published, ordering *string
	page                        int
}

func prepareListFilters() (parameters.Query[listQuery], error) {
	search := parameters.Field("search", parameters.Optional(parameters.String(maximumSearchBytes, true)),
		func(q *listQuery, text *string) { q.search = text },
		"Title substring, at most 64 UTF-8 bytes. An empty value is accepted. Duplicate values are rejected.",
	).WithInvalidCode("max_length", validation.NewParam("max_length", strconv.Itoa(maximumSearchBytes)))
	published := parameters.Field("published", parameters.Optional(parameters.StringChoices("true", "false")),
		func(q *listQuery, text *string) { q.published = text },
		"Exact lowercase true or false. Omission includes both values; empty or duplicate values are rejected.")
	ordering := parameters.Field("ordering", parameters.Optional(parameters.StringChoices("id", "-id")),
		func(q *listQuery, text *string) { q.ordering = text },
		"Order by id ascending or descending. Omission orders by id ascending; duplicate values are rejected.",
	).WithInvalidCode("invalid_choice")
	page := parameters.Field("page", parameters.Optional(parameters.String(maximumQueryBytes, true)),
		func(q *listQuery, text *string) { q.page = pageNumber(text) },
		"Positive decimal page number. Omission or an empty value selects page 1. Two results per page. Invalid, overflowing, or out-of-range pages return 404; duplicate values return 400.")
	return parameters.NewFilterQuery(maximumQueryBytes, search, published, ordering, page)
}

// Zero denotes an invalid page. Omission and an explicitly empty value select page one.
func pageNumber(value *string) int {
	if value == nil || *value == "" {
		return 1
	}
	for _, digit := range *value {
		if digit < '0' || digit > '9' {
			return 0
		}
	}
	page, err := strconv.ParseUint(*value, 10, 64)
	maximumPage := uint64(int(^uint(0)>>1)/pageSize + 1)
	if err != nil || page == 0 || page > maximumPage {
		return 0
	}
	return int(page)
}

func (q listQuery) options() articleapp.ListOptions {
	options := articleapp.ListOptions{SearchScope: articleapp.SearchTitleOnly, Offset: (q.page - 1) * pageSize, Limit: pageSize}
	if q.search != nil {
		options.Search = *q.search
	}
	if q.published != nil {
		if *q.published == "true" {
			options.Published = articleapp.PublishedOnly
		} else {
			options.Published = articleapp.UnpublishedOnly
		}
	}
	if q.ordering != nil && *q.ordering == "-id" {
		options.Ordering = articleapp.IDDescending
	}
	return options
}

func (q listQuery) relativeURI(path string, page int) string {
	parts := make([]string, 0, 4)
	if q.search != nil {
		parts = append(parts, "search="+url.QueryEscape(*q.search))
	}
	if q.published != nil {
		parts = append(parts, "published="+*q.published)
	}
	if q.ordering != nil {
		parts = append(parts, "ordering="+url.QueryEscape(*q.ordering))
	}
	if page > 1 {
		parts = append(parts, "page="+strconv.Itoa(page))
	}
	if len(parts) == 0 {
		return path
	}
	return path + "?" + strings.Join(parts, "&")
}
