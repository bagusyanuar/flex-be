package response_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/flex-be/pkg/response"
)

func TestNewMeta(t *testing.T) {
	meta := response.NewMeta(1, 20, 95)
	assert.NotNil(t, meta.Pagination)
	assert.Equal(t, 1, meta.Pagination.Page)
	assert.Equal(t, 20, meta.Pagination.PerPage)
	assert.Equal(t, int64(95), meta.Pagination.TotalData)
	assert.Equal(t, 5, meta.Pagination.TotalPages)

	metaZero := response.NewMeta(1, 0, 0)
	assert.Equal(t, 0, metaZero.Pagination.TotalPages)

	meta.WithSummary(map[string]any{"total_revenue": 100000})
	assert.NotNil(t, meta.Summary)
}

func TestPaginationParams_OffsetAndScopes(t *testing.T) {
	p := response.PaginationParams{Page: 3, PerPage: 15}
	assert.Equal(t, 30, p.Offset())
	assert.NotNil(t, p.Paginate())
	assert.NotNil(t, p.Scope())
	assert.NotNil(t, response.Paginate(p))
	assert.NotNil(t, response.PaginateScope(2, 10))
	assert.NotNil(t, p.Sort("created_at DESC"))
}

func TestParsePagination(t *testing.T) {
	app := fiber.New()

	app.Get("/test", func(c fiber.Ctx) error {
		p := response.ParsePagination(c)
		return c.JSON(p)
	})

	resp, err := app.Test(httptest.NewRequest("GET", "/test", nil))
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	resp, err = app.Test(httptest.NewRequest("GET", "/test?page=3&limit=50&sort_by=email&sort_order=asc", nil))
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}
