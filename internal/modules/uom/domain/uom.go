package domain

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/bagusyanuar/flex-be/pkg/response"
)

// Status represents the operational state of a UoM record.
type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
)

// IsValid checks whether the status is a supported enum value.
func (s Status) IsValid() bool {
	return s == StatusActive || s == StatusInactive
}

// UoM represents a global Unit of Measurement entity.
type UoM struct {
	ID           string
	Code         string
	Name         string
	Description  *string
	AllowDecimal bool
	Status       Status
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time
}

// NewUoM creates a new active UoM entity with a generated UUID v4 and normalized code.
func NewUoM(code, name string, description *string, allowDecimal bool) *UoM {
	now := time.Now()
	return &UoM{
		ID:           uuid.NewString(),
		Code:         NormalizeCode(code),
		Name:         strings.TrimSpace(name),
		Description:  description,
		AllowDecimal: allowDecimal,
		Status:       StatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// NormalizeCode trims whitespace and uppercases a UoM code.
func NormalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

// UoMLookup represents a minimal active UoM projection for UI dropdowns/comboboxes.
type UoMLookup struct {
	ID           string
	Code         string
	Name         string
	AllowDecimal bool
}

// UoMFilter defines filter criteria for listing UoMs.
type UoMFilter struct {
	Search string
	Status *Status
}

// UoMLookupFilter defines filter criteria for UoM lookup queries.
type UoMLookupFilter struct {
	Search string
}

// UoMUsageChecker checks whether a UoM is referenced by active materials or conversions.
type UoMUsageChecker interface {
	IsUoMInUse(ctx context.Context, uomID string) (bool, error)
}

// UoMRepository defines persistence operations for the UoM entity.
type UoMRepository interface {
	GetByID(ctx context.Context, id string) (*UoM, error)
	GetByIDs(ctx context.Context, ids []string) ([]*UoM, error)
	GetByCode(ctx context.Context, code string) (*UoM, error)
	List(ctx context.Context, filter UoMFilter, params response.PaginationParams) ([]*UoM, int64, error)
	GetLookup(ctx context.Context, filter UoMLookupFilter, params response.PaginationParams) ([]*UoMLookup, int64, error)
	Create(ctx context.Context, uom *UoM) error
	Update(ctx context.Context, uom *UoM) error
	Delete(ctx context.Context, id string) error
}
