package http

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/kirgolovin/fw/database"
)

func GetQueryParamFromQueryString(c *gin.Context) database.QueryParam {
	paramPairs := c.Request.URL.Query()
	var (
		filters []database.Filter
		sorts   []database.Sort
		page    *int
		size    *int
	)

	for k, v := range paramPairs {
		if k == "sort" || k == "page" || k == "size" {
			continue
		}
		if len(v) > 0 {
			filters = append(filters, database.Filter{
				Field:    k,
				Value:    &v[0],
				Operator: "=",
			})
		}
	}

	if querySorts, ok := paramPairs["sort"]; ok {
		for _, value := range querySorts {
			querySortsSlice := strings.Split(value, `,`)
			if len(querySortsSlice) == 2 {
				sorts = append(sorts, database.Sort{
					Field: querySortsSlice[0],
					Order: database.SortOrder(querySortsSlice[1]),
				})
			}
		}
	}

	// Parse page
	if pageQuery, ok := c.GetQuery("page"); ok {
		if pageVal, err := strconv.Atoi(pageQuery); err == nil {
			page = &pageVal
		}
	}

	// Parse size
	if sizeQuery, ok := c.GetQuery("size"); ok {
		if sizeVal, err := strconv.Atoi(sizeQuery); err == nil {
			size = &sizeVal
		}
	}

	return database.QueryParam{
		Filters: filters,
		Sorts:   sorts,
		Page:    page,
		Size:    size,
	}
}

// GetQueryParamFromUrlParams
// Получить параметры запроса из параметров URL /api/v1/author/{authorId}/book/{bookId}
func GetQueryParamFromUrlParams(c *gin.Context) database.QueryParam {
	var (
		filters []database.Filter
	)
	for _, v := range c.Params {
		filters = append(filters, database.Filter{
			Field:    v.Key,
			Value:    &v.Value,
			Operator: "=",
		})
	}

	return database.QueryParam{
		Filters: filters,
		Sorts:   nil,
		Page:    nil,
		Size:    nil,
	}
}
