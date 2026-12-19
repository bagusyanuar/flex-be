package delivery

import (
	"time"

	"github.com/bagusyanuar/flex-be/internal/modules/material/domain"
)

// CreateBrandRequest defines the payload for creating a brand.
type CreateBrandRequest struct {
	Code        string  `json:"code" validate:"required,min=1,max=50"`
	Name        string  `json:"name" validate:"required,min=1,max=150"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdateBrandRequest defines the payload for updating a brand.
type UpdateBrandRequest struct {
	Code        string  `json:"code" validate:"required,min=1,max=50"`
	Name        string  `json:"name" validate:"required,min=1,max=150"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdateBrandStatusRequest defines the payload for toggling brand status.
type UpdateBrandStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=ACTIVE INACTIVE"`
}

// BrandResponse represents the standard brand API response.
type BrandResponse struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// BrandLookupResponse represents a minimal safe brand projection for UI dropdowns.
type BrandLookupResponse struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

func toBrandResponse(b *domain.Brand) BrandResponse {
	return BrandResponse{
		ID:          b.ID,
		Code:        b.Code,
		Name:        b.Name,
		Description: b.Description,
		Status:      string(b.Status),
		CreatedAt:   b.CreatedAt,
		UpdatedAt:   b.UpdatedAt,
	}
}

func toBrandResponses(brands []*domain.Brand) []BrandResponse {
	res := make([]BrandResponse, len(brands))
	for i, b := range brands {
		res[i] = toBrandResponse(b)
	}
	return res
}

func toBrandLookupResponses(items []*domain.BrandLookup) []BrandLookupResponse {
	res := make([]BrandLookupResponse, len(items))
	for i, item := range items {
		res[i] = BrandLookupResponse{
			ID:   item.ID,
			Code: item.Code,
			Name: item.Name,
		}
	}
	return res
}
