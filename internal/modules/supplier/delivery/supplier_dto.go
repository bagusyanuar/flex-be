package delivery

import (
	"time"

	"github.com/bagusyanuar/flex-be/internal/modules/supplier/domain"
)

// CreateSupplierRequest defines the payload for creating a supplier.
type CreateSupplierRequest struct {
	Name    string  `json:"name" validate:"required,min=1,max=150"`
	Phone   *string `json:"phone" validate:"omitempty,max=30"`
	Address *string `json:"address" validate:"omitempty,max=1000"`
}

// UpdateSupplierRequest defines the payload for updating a supplier.
type UpdateSupplierRequest struct {
	Name    string  `json:"name" validate:"required,min=1,max=150"`
	Phone   *string `json:"phone" validate:"omitempty,max=30"`
	Address *string `json:"address" validate:"omitempty,max=1000"`
}

// UpdateSupplierStatusRequest defines the payload for toggling supplier status.
type UpdateSupplierStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=ACTIVE INACTIVE"`
}

// SupplierResponse represents the standard supplier API response.
type SupplierResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Phone     *string   `json:"phone,omitempty"`
	Address   *string   `json:"address,omitempty"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SupplierLookupResponse represents a minimal safe supplier projection for UI comboboxes.
type SupplierLookupResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func toSupplierResponse(s *domain.Supplier) SupplierResponse {
	return SupplierResponse{
		ID:        s.ID,
		Name:      s.Name,
		Phone:     s.Phone,
		Address:   s.Address,
		Status:    string(s.Status),
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}

func toSupplierResponses(suppliers []*domain.Supplier) []SupplierResponse {
	res := make([]SupplierResponse, len(suppliers))
	for i, s := range suppliers {
		res[i] = toSupplierResponse(s)
	}
	return res
}

func toSupplierLookupResponses(items []*domain.SupplierLookup) []SupplierLookupResponse {
	res := make([]SupplierLookupResponse, len(items))
	for i, item := range items {
		res[i] = SupplierLookupResponse{
			ID:   item.ID,
			Name: item.Name,
		}
	}
	return res
}
