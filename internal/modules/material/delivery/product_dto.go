package delivery

import (
	"time"

	"github.com/bagusyanuar/flex-be/internal/modules/material/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/material/usecase"
)

// CreateProductRequest defines the payload for creating a parent product with optional initial variants.
type CreateProductRequest struct {
	Code         *string                      `json:"code" validate:"omitempty,max=50"`
	Name         string                       `json:"name" validate:"required,min=1,max=200"`
	CategoryID   string                       `json:"category_id" validate:"required,uuid4"`
	BrandID      *string                      `json:"brand_id" validate:"omitempty,uuid4"`
	MaterialType string                       `json:"material_type" validate:"required,oneof=ROLL SHEET INK CONSUMABLE"`
	Description  *string                      `json:"description" validate:"omitempty,max=1000"`
	Variants     []CreateProductVariantInline `json:"variants" validate:"omitempty,dive"`
}

// CreateProductVariantInline defines an inline variant payload when creating a product.
type CreateProductVariantInline struct {
	SKU           string              `json:"sku" validate:"required,min=1,max=80"`
	VariantName   string              `json:"variant_name" validate:"required,min=1,max=200"`
	BaseUoMID     string              `json:"base_uom_id" validate:"required,uuid4"`
	BaseSellPrice int64               `json:"base_sell_price" validate:"gte=0"`
	MinStock      string              `json:"min_stock" validate:"omitempty"`
	Specs         MaterialSpecsDTO    `json:"specs"`
	Conversions   []ConversionItemDTO `json:"conversions" validate:"omitempty,dive"`
}

// UpdateProductRequest defines the payload for updating a parent product.
type UpdateProductRequest struct {
	Code         *string `json:"code" validate:"omitempty,max=50"`
	Name         string  `json:"name" validate:"required,min=1,max=200"`
	CategoryID   string  `json:"category_id" validate:"required,uuid4"`
	BrandID      *string `json:"brand_id" validate:"omitempty,uuid4"`
	MaterialType string  `json:"material_type" validate:"required,oneof=ROLL SHEET INK CONSUMABLE"`
	Description  *string `json:"description" validate:"omitempty,max=1000"`
}

// UpdateProductStatusRequest defines the payload for toggling product status.
type UpdateProductStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=ACTIVE INACTIVE"`
}

// ProductRefSummary represents a minimal category/brand summary inside ProductResponse.
type ProductRefSummary struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// ProductResponse represents the standard parent product API response.
type ProductResponse struct {
	ID           string             `json:"id"`
	Code         *string            `json:"code,omitempty"`
	Name         string             `json:"name"`
	CategoryID   string             `json:"category_id"`
	Category     *ProductRefSummary `json:"category,omitempty"`
	BrandID      *string            `json:"brand_id,omitempty"`
	Brand        *ProductRefSummary `json:"brand,omitempty"`
	MaterialType string             `json:"material_type"`
	Description  *string            `json:"description,omitempty"`
	Status       string             `json:"status"`
	Variants     []MaterialResponse `json:"variants,omitempty"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
}

// ProductLookupResponse represents a minimal safe product projection for UI dropdowns.
type ProductLookupResponse struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	MaterialType string `json:"material_type"`
}

func toProductResponse(d *usecase.ProductDetail) ProductResponse {
	res := ProductResponse{
		ID:           d.Product.ID,
		Code:         d.Product.Code,
		Name:         d.Product.Name,
		CategoryID:   d.Product.CategoryID,
		BrandID:      d.Product.BrandID,
		MaterialType: string(d.Product.MaterialType),
		Description:  d.Product.Description,
		Status:       string(d.Product.Status),
		CreatedAt:    d.Product.CreatedAt,
		UpdatedAt:    d.Product.UpdatedAt,
	}

	if d.Category != nil {
		res.Category = &ProductRefSummary{
			ID:   d.Category.ID,
			Code: d.Category.Code,
			Name: d.Category.Name,
		}
	}
	if d.Brand != nil {
		res.Brand = &ProductRefSummary{
			ID:   d.Brand.ID,
			Code: d.Brand.Code,
			Name: d.Brand.Name,
		}
	}
	if d.Variants != nil {
		res.Variants = toMaterialResponses(d.Variants)
	}
	return res
}

func toProductResponses(items []*usecase.ProductDetail) []ProductResponse {
	res := make([]ProductResponse, len(items))
	for i, d := range items {
		res[i] = toProductResponse(d)
	}
	return res
}

func toProductLookupResponses(items []*domain.ProductLookup) []ProductLookupResponse {
	res := make([]ProductLookupResponse, len(items))
	for i, item := range items {
		res[i] = ProductLookupResponse{
			ID:           item.ID,
			Name:         item.Name,
			MaterialType: string(item.MaterialType),
		}
	}
	return res
}
