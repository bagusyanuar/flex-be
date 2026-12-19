package domain

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/bagusyanuar/flex-be/pkg/response"
)

// Status represents the operational state of a customer record.
type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
)

// IsValid checks whether the status is a supported enum value.
func (s Status) IsValid() bool {
	return s == StatusActive || s == StatusInactive
}

// Customer represents a minimalist Phase 1 B2B customer entity.
type Customer struct {
	ID        string
	Name      string
	Phone     *string
	Address   *string
	Status    Status
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// NewCustomer creates a new active Customer entity with a generated UUID v4.
func NewCustomer(name string, phone, address *string) *Customer {
	now := time.Now()
	return &Customer{
		ID:        uuid.NewString(),
		Name:      strings.TrimSpace(name),
		Phone:     trimOptional(phone),
		Address:   trimOptional(address),
		Status:    StatusActive,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func trimOptional(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// CustomerLookup represents a minimal active Customer projection for UI comboboxes.
type CustomerLookup struct {
	ID   string
	Name string
}

// CustomerFilter defines filter criteria for listing customers.
type CustomerFilter struct {
	Search string
	Status *Status
}

// CustomerLookupFilter defines filter criteria for customer lookup queries.
type CustomerLookupFilter struct {
	Search string
}

// CustomerUsageChecker checks whether a customer is referenced by sales records.
type CustomerUsageChecker interface {
	IsCustomerInUse(ctx context.Context, customerID string) (bool, error)
}

// CustomerRepository defines persistence operations for the Customer entity.
type CustomerRepository interface {
	GetByID(ctx context.Context, id string) (*Customer, error)
	GetByIDs(ctx context.Context, ids []string) ([]*Customer, error)
	List(ctx context.Context, filter CustomerFilter, params response.PaginationParams) ([]*Customer, int64, error)
	GetLookup(ctx context.Context, filter CustomerLookupFilter, params response.PaginationParams) ([]*CustomerLookup, int64, error)
	Create(ctx context.Context, customer *Customer) error
	Update(ctx context.Context, customer *Customer) error
	Delete(ctx context.Context, id string) error
}
