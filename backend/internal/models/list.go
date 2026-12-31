package models

import (
	"errors"
	"net/url"
	"strconv"
)

type TaskQuery struct {
	Page     int
	PageSize int
	Sort     string
	Order    string
}

func ParseTaskQuery(values url.Values) (TaskQuery, error) {
	q := TaskQuery{Page: 1, PageSize: 20, Sort: "created_at", Order: "desc"}
	for key, dest := range map[string]*int{"page": &q.Page, "page_size": &q.PageSize} {
		if values.Has(key) {
			n, err := strconv.ParseInt(values.Get(key), 10, 32)
			if err != nil || n < 1 || key == "page_size" && n > 100 {
				return q, errors.New("page must be positive and page_size must be between 1 and 100")
			}
			*dest = int(n)
		}
	}
	if values.Has("sort") {
		q.Sort = values.Get("sort")
	}
	if values.Has("order") {
		q.Order = values.Get("order")
	}
	switch q.Sort {
	case "created_at", "updated_at", "due_date", "title", "priority", "completed":
	default:
		return q, errors.New("invalid sort field")
	}
	if q.Order != "asc" && q.Order != "desc" {
		return q, errors.New("order must be asc or desc")
	}
	return q, nil
}
