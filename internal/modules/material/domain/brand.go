package domain

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/bagusyanuar/flex-be/pkg/response"
)

// Brand represents a material brand/manufacturer entity.
type Brand struct {
	ID          string
	Code        string
	Name        string
	Description *string
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

// NewBrand creates a new active Brand entity with a generated UUID v4 and normalized code.
func NewBrand(code, name string, description *string) *Brand {
	now := time.Now()
	return &Brand{
		ID:          uuid.NewString(),
		Code:        NormalizeCode(code),
		Name:        strings.TrimSpace(name),
		Description: trimOptional(description),
		Status:      StatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// BrandLookup represents a minimal active Brand projection for UI dropdowns.
type BrandLookup struct {
	ID   string
	Code string
	Name string
}

// BrandFilter defines filter criteria for listing brands.
type BrandFilter struct {
	Search string
	Status *Status
}

// BrandLookupFilter defines filter criteria for brand lookup queries.
type BrandLookupFilter struct {
	Search string
}

// BrandUsageChecker checks whether a brand is referenced by active products.
type BrandUsageChecker interface {
	IsBrandInUse(ctx context.Context, brandID string) (bool, error)
}

// BrandRepository defines persistence operations for the Brand entity.
type BrandRepository interface {
	GetByID(ctx context.Context, id string) (*Brand, error)
	GetByIDs(ctx context.Context, ids []string) ([]*Brand, error)
	GetByCode(ctx context.Context, code string) (*Brand, error)
	List(ctx context.Context, filter BrandFilter, params response.PaginationParams) ([]*Brand, int64, error)
	GetLookup(ctx context.Context, filter BrandLookupFilter, params response.PaginationParams) ([]*BrandLookup, int64, error)
	Create(ctx context.Context, brand *Brand) error
	Update(ctx context.Context, brand *Brand) error
	Delete(ctx context.Context, id string) error
}
