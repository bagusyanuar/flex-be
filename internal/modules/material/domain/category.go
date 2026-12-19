package domain

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/bagusyanuar/flex-be/pkg/response"
)

// Category represents a hierarchical material category entity.
type Category struct {
	ID          string
	ParentID    *string
	Code        string
	Name        string
	Description *string
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

// NewCategory creates a new active Category entity with a generated UUID v4 and normalized code.
func NewCategory(parentID *string, code, name string, description *string) *Category {
	now := time.Now()
	return &Category{
		ID:          uuid.NewString(),
		ParentID:    trimOptional(parentID),
		Code:        NormalizeCode(code),
		Name:        strings.TrimSpace(name),
		Description: trimOptional(description),
		Status:      StatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// CategoryLookup represents a minimal active Category projection for UI dropdowns.
type CategoryLookup struct {
	ID       string
	ParentID *string
	Code     string
	Name     string
}

// CategoryFilter defines filter criteria for listing categories.
type CategoryFilter struct {
	Search   string
	ParentID *string
	Status   *Status
}

// CategoryLookupFilter defines filter criteria for category lookup queries.
type CategoryLookupFilter struct {
	Search   string
	ParentID *string
}

// CategoryUsageChecker checks whether a category is referenced by active products.
type CategoryUsageChecker interface {
	IsCategoryInUse(ctx context.Context, categoryID string) (bool, error)
}

// CategoryRepository defines persistence operations for the Category entity.
type CategoryRepository interface {
	GetByID(ctx context.Context, id string) (*Category, error)
	GetByIDs(ctx context.Context, ids []string) ([]*Category, error)
	GetByCode(ctx context.Context, code string) (*Category, error)
	HasChildren(ctx context.Context, id string) (bool, error)
	List(ctx context.Context, filter CategoryFilter, params response.PaginationParams) ([]*Category, int64, error)
	GetLookup(ctx context.Context, filter CategoryLookupFilter, params response.PaginationParams) ([]*CategoryLookup, int64, error)
	Create(ctx context.Context, category *Category) error
	Update(ctx context.Context, category *Category) error
	Delete(ctx context.Context, id string) error
}
