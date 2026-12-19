package delivery

import (
	"time"

	"github.com/bagusyanuar/flex-be/internal/modules/customer/domain"
)

// CreateCustomerRequest defines the payload for creating a customer.
type CreateCustomerRequest struct {
	Name    string  `json:"name" validate:"required,min=1,max=150"`
	Phone   *string `json:"phone" validate:"omitempty,max=30"`
	Address *string `json:"address" validate:"omitempty,max=1000"`
}

// UpdateCustomerRequest defines the payload for updating a customer.
type UpdateCustomerRequest struct {
	Name    string  `json:"name" validate:"required,min=1,max=150"`
	Phone   *string `json:"phone" validate:"omitempty,max=30"`
	Address *string `json:"address" validate:"omitempty,max=1000"`
}

// UpdateCustomerStatusRequest defines the payload for toggling customer status.
type UpdateCustomerStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=ACTIVE INACTIVE"`
}

// CustomerResponse represents the standard customer API response.
type CustomerResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Phone     *string   `json:"phone,omitempty"`
	Address   *string   `json:"address,omitempty"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CustomerLookupResponse represents a minimal safe customer projection for UI comboboxes.
type CustomerLookupResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func toCustomerResponse(c *domain.Customer) CustomerResponse {
	return CustomerResponse{
		ID:        c.ID,
		Name:      c.Name,
		Phone:     c.Phone,
		Address:   c.Address,
		Status:    string(c.Status),
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

func toCustomerResponses(customers []*domain.Customer) []CustomerResponse {
	res := make([]CustomerResponse, len(customers))
	for i, c := range customers {
		res[i] = toCustomerResponse(c)
	}
	return res
}

func toCustomerLookupResponses(items []*domain.CustomerLookup) []CustomerLookupResponse {
	res := make([]CustomerLookupResponse, len(items))
	for i, item := range items {
		res[i] = CustomerLookupResponse{
			ID:   item.ID,
			Name: item.Name,
		}
	}
	return res
}
