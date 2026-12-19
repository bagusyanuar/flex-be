package delivery

import (
	"time"

	"github.com/bagusyanuar/flex-be/internal/modules/material/domain"
)

// CreateCategoryRequest defines the payload for creating a category.
type CreateCategoryRequest struct {
	ParentID    *string `json:"parent_id" validate:"omitempty,uuid4"`
	Code        string  `json:"code" validate:"required,min=1,max=50"`
	Name        string  `json:"name" validate:"required,min=1,max=150"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdateCategoryRequest defines the payload for updating a category.
type UpdateCategoryRequest struct {
	ParentID    *string `json:"parent_id" validate:"omitempty,uuid4"`
	Code        string  `json:"code" validate:"required,min=1,max=50"`
	Name        string  `json:"name" validate:"required,min=1,max=150"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdateCategoryStatusRequest defines the payload for toggling category status.
type UpdateCategoryStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=ACTIVE INACTIVE"`
}

// CategoryResponse represents the standard category API response.
type CategoryResponse struct {
	ID          string    `json:"id"`
	ParentID    *string   `json:"parent_id,omitempty"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CategoryLookupResponse represents a minimal safe category projection for UI dropdowns.
type CategoryLookupResponse struct {
	ID       string  `json:"id"`
	ParentID *string `json:"parent_id,omitempty"`
	Code     string  `json:"code"`
	Name     string  `json:"name"`
}

func toCategoryResponse(c *domain.Category) CategoryResponse {
	return CategoryResponse{
		ID:          c.ID,
		ParentID:    c.ParentID,
		Code:        c.Code,
		Name:        c.Name,
		Description: c.Description,
		Status:      string(c.Status),
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}

func toCategoryResponses(categories []*domain.Category) []CategoryResponse {
	res := make([]CategoryResponse, len(categories))
	for i, c := range categories {
		res[i] = toCategoryResponse(c)
	}
	return res
}

func toCategoryLookupResponses(items []*domain.CategoryLookup) []CategoryLookupResponse {
	res := make([]CategoryLookupResponse, len(items))
	for i, item := range items {
		res[i] = CategoryLookupResponse{
			ID:       item.ID,
			ParentID: item.ParentID,
			Code:     item.Code,
			Name:     item.Name,
		}
	}
	return res
}
