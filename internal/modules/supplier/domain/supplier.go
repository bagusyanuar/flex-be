package domain

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/bagusyanuar/flex-be/pkg/response"
)

// Status represents the operational state of a supplier record.
type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
)

// IsValid checks whether the status is a supported enum value.
func (s Status) IsValid() bool {
	return s == StatusActive || s == StatusInactive
}

// Supplier represents a minimalist Phase 1 supplier entity.
type Supplier struct {
	ID        string
	Name      string
	Phone     *string
	Address   *string
	Status    Status
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// NewSupplier creates a new active Supplier entity with a generated UUID v4.
func NewSupplier(name string, phone, address *string) *Supplier {
	now := time.Now()
	return &Supplier{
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

// SupplierLookup represents a minimal active Supplier projection for UI comboboxes.
type SupplierLookup struct {
	ID   string
	Name string
}

// SupplierFilter defines filter criteria for listing suppliers.
type SupplierFilter struct {
	Search string
	Status *Status
}

// SupplierLookupFilter defines filter criteria for supplier lookup queries.
type SupplierLookupFilter struct {
	Search string
}

// SupplierUsageChecker checks whether a supplier is referenced by purchase transactions.
type SupplierUsageChecker interface {
	IsSupplierInUse(ctx context.Context, supplierID string) (bool, error)
}

// SupplierRepository defines persistence operations for the Supplier entity.
type SupplierRepository interface {
	GetByID(ctx context.Context, id string) (*Supplier, error)
	GetByIDs(ctx context.Context, ids []string) ([]*Supplier, error)
	List(ctx context.Context, filter SupplierFilter, params response.PaginationParams) ([]*Supplier, int64, error)
	GetLookup(ctx context.Context, filter SupplierLookupFilter, params response.PaginationParams) ([]*SupplierLookup, int64, error)
	Create(ctx context.Context, supplier *Supplier) error
	Update(ctx context.Context, supplier *Supplier) error
	Delete(ctx context.Context, id string) error
}
