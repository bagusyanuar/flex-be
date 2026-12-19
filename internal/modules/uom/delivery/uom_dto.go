package delivery

import (
	"time"

	"github.com/bagusyanuar/flex-be/internal/modules/uom/domain"
)

// CreateUoMRequest defines the payload for creating a UoM.
type CreateUoMRequest struct {
	Code         string  `json:"code" validate:"required,min=1,max=30"`
	Name         string  `json:"name" validate:"required,min=1,max=100"`
	Description  *string `json:"description" validate:"omitempty,max=500"`
	AllowDecimal bool    `json:"allow_decimal"`
}

// UpdateUoMRequest defines the payload for updating a UoM.
type UpdateUoMRequest struct {
	Code         string  `json:"code" validate:"required,min=1,max=30"`
	Name         string  `json:"name" validate:"required,min=1,max=100"`
	Description  *string `json:"description" validate:"omitempty,max=500"`
	AllowDecimal bool    `json:"allow_decimal"`
}

// UpdateUoMStatusRequest defines the payload for toggling UoM status.
type UpdateUoMStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=ACTIVE INACTIVE"`
}

// UoMResponse represents the standard UoM API response.
type UoMResponse struct {
	ID           string    `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	Description  *string   `json:"description,omitempty"`
	AllowDecimal bool      `json:"allow_decimal"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// UoMLookupResponse represents a minimal safe UoM projection for UI dropdowns.
type UoMLookupResponse struct {
	ID           string `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	AllowDecimal bool   `json:"allow_decimal"`
}

func toUoMResponse(u *domain.UoM) UoMResponse {
	return UoMResponse{
		ID:           u.ID,
		Code:         u.Code,
		Name:         u.Name,
		Description:  u.Description,
		AllowDecimal: u.AllowDecimal,
		Status:       string(u.Status),
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
}

func toUoMResponses(uoms []*domain.UoM) []UoMResponse {
	res := make([]UoMResponse, len(uoms))
	for i, u := range uoms {
		res[i] = toUoMResponse(u)
	}
	return res
}

func toUoMLookupResponses(items []*domain.UoMLookup) []UoMLookupResponse {
	res := make([]UoMLookupResponse, len(items))
	for i, item := range items {
		res[i] = UoMLookupResponse{
			ID:           item.ID,
			Code:         item.Code,
			Name:         item.Name,
			AllowDecimal: item.AllowDecimal,
		}
	}
	return res
}
