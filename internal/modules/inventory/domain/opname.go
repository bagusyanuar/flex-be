package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/bagusyanuar/flex-be/pkg/response"
)

// OpnameStatus represents the approval workflow state of a StockOpname session.
type OpnameStatus string

const (
	OpnameStatusDraft     OpnameStatus = "DRAFT"
	OpnameStatusSubmitted OpnameStatus = "SUBMITTED"
	OpnameStatusApproved  OpnameStatus = "APPROVED"
	OpnameStatusRejected  OpnameStatus = "REJECTED"
)

// IsValid checks whether the opname status is supported.
func (s OpnameStatus) IsValid() bool {
	switch s {
	case OpnameStatusDraft, OpnameStatusSubmitted, OpnameStatusApproved, OpnameStatusRejected:
		return true
	default:
		return false
	}
}

// StockOpname represents a periodic physical stock count session.
type StockOpname struct {
	ID              string
	OpnameNumber    string
	OpnameDate      time.Time
	Notes           *string
	Status          OpnameStatus
	CreatedBy       string
	SubmittedBy     *string
	SubmittedAt     *time.Time
	ApprovedBy      *string
	ApprovedAt      *time.Time
	RejectionReason *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// NewStockOpname creates a new DRAFT StockOpname session.
func NewStockOpname(number string, opnameDate time.Time, notes *string, createdBy string) *StockOpname {
	now := time.Now()
	return &StockOpname{
		ID:           uuid.NewString(),
		OpnameNumber: number,
		OpnameDate:   opnameDate,
		Notes:        notes,
		Status:       OpnameStatusDraft,
		CreatedBy:    createdBy,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// StockOpnameItem represents a single material line item inside a StockOpname session.
type StockOpnameItem struct {
	ID          string
	OpnameID    string
	MaterialID  string
	SystemQty   decimal.Decimal
	PhysicalQty decimal.Decimal
	DiffQty     decimal.Decimal
	Notes       *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewStockOpnameItem creates a new StockOpnameItem with system_qty snapshot and initial physical_qty = system_qty.
func NewStockOpnameItem(opnameID, materialID string, systemQty decimal.Decimal) *StockOpnameItem {
	now := time.Now()
	return &StockOpnameItem{
		ID:          uuid.NewString(),
		OpnameID:    opnameID,
		MaterialID:  materialID,
		SystemQty:   systemQty,
		PhysicalQty: systemQty,
		DiffQty:     decimal.Zero,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// StockOpnameFilter defines filter criteria for listing stock opnames.
type StockOpnameFilter struct {
	Search   string
	Status   *OpnameStatus
	DateFrom *time.Time
	DateTo   *time.Time
}

// StockOpnameRepository defines persistence operations for StockOpname and its items.
type StockOpnameRepository interface {
	GetByID(ctx context.Context, id string) (*StockOpname, error)
	GetByIDForUpdate(ctx context.Context, id string) (*StockOpname, error)
	List(ctx context.Context, filter StockOpnameFilter, params response.PaginationParams) ([]*StockOpname, int64, error)
	Create(ctx context.Context, opname *StockOpname, items []*StockOpnameItem) error
	Update(ctx context.Context, opname *StockOpname) error
	GetItemsByOpnameID(ctx context.Context, opnameID string) ([]*StockOpnameItem, error)
	CountItemsByOpnameIDs(ctx context.Context, opnameIDs []string) (map[string]int64, error)
	UpdateItems(ctx context.Context, items []*StockOpnameItem) error
	CountByMonth(ctx context.Context, year int, month time.Month) (int64, error)
}
