package domain

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/bagusyanuar/flex-be/pkg/response"
)

// MaterialType classifies the physical nature of a product's variants.
type MaterialType string

const (
	MaterialTypeRoll       MaterialType = "ROLL"
	MaterialTypeSheet      MaterialType = "SHEET"
	MaterialTypeInk        MaterialType = "INK"
	MaterialTypeConsumable MaterialType = "CONSUMABLE"
)

// IsValid checks whether the material type is a supported enum value.
func (t MaterialType) IsValid() bool {
	switch t {
	case MaterialTypeRoll, MaterialTypeSheet, MaterialTypeInk, MaterialTypeConsumable:
		return true
	default:
		return false
	}
}

// Product represents Layer 1 of the 2-layer material catalog (parent grouping).
type Product struct {
	ID           string
	Code         *string
	Name         string
	CategoryID   string
	BrandID      *string
	MaterialType MaterialType
	Description  *string
	Status       Status
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time
}

// NewProduct creates a new active Product entity with a generated UUID v4.
func NewProduct(code *string, name, categoryID string, brandID *string, materialType MaterialType, description *string) *Product {
	now := time.Now()
	var normCode *string
	if trimmed := trimOptional(code); trimmed != nil {
		c := NormalizeCode(*trimmed)
		normCode = &c
	}

	return &Product{
		ID:           uuid.NewString(),
		Code:         normCode,
		Name:         strings.TrimSpace(name),
		CategoryID:   strings.TrimSpace(categoryID),
		BrandID:      trimOptional(brandID),
		MaterialType: materialType,
		Description:  trimOptional(description),
		Status:       StatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// ProductLookup represents a minimal active Product projection for UI dropdowns.
type ProductLookup struct {
	ID           string
	Name         string
	MaterialType MaterialType
}

// ProductFilter defines filter criteria for listing products.
type ProductFilter struct {
	Search       string
	CategoryID   *string
	BrandID      *string
	MaterialType *MaterialType
	Status       *Status
}

// ProductLookupFilter defines filter criteria for product lookup queries.
type ProductLookupFilter struct {
	Search       string
	MaterialType *MaterialType
}

// ProductRepository defines persistence operations for the Product entity.
type ProductRepository interface {
	GetByID(ctx context.Context, id string) (*Product, error)
	GetByIDs(ctx context.Context, ids []string) ([]*Product, error)
	GetByCode(ctx context.Context, code string) (*Product, error)
	List(ctx context.Context, filter ProductFilter, params response.PaginationParams) ([]*Product, int64, error)
	GetLookup(ctx context.Context, filter ProductLookupFilter, params response.PaginationParams) ([]*ProductLookup, int64, error)
	Create(ctx context.Context, product *Product) error
	Update(ctx context.Context, product *Product) error
	Delete(ctx context.Context, id string) error
}
