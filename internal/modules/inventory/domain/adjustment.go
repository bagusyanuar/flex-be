package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/bagusyanuar/flex-be/pkg/response"
)

// AdjustmentDirection defines whether an adjustment adds or removes stock.
type AdjustmentDirection string

const (
	AdjustmentIn  AdjustmentDirection = "IN"
	AdjustmentOut AdjustmentDirection = "OUT"
)

// IsValid checks whether the adjustment direction is supported.
func (d AdjustmentDirection) IsValid() bool {
	return d == AdjustmentIn || d == AdjustmentOut
}

// AdjustmentReason categorizes why a manual stock adjustment occurred.
type AdjustmentReason string

const (
	ReasonDamaged AdjustmentReason = "DAMAGED"
	ReasonExpired AdjustmentReason = "EXPIRED"
	ReasonLost    AdjustmentReason = "LOST"
	ReasonFound   AdjustmentReason = "FOUND"
	ReasonOther   AdjustmentReason = "OTHER"
)

// IsValid checks whether the adjustment reason is supported.
func (r AdjustmentReason) IsValid() bool {
	switch r {
	case ReasonDamaged, ReasonExpired, ReasonLost, ReasonFound, ReasonOther:
		return true
	default:
		return false
	}
}

// AdjustmentStatus represents the approval workflow state of a StockAdjustment.
type AdjustmentStatus string

const (
	AdjustmentStatusDraft    AdjustmentStatus = "DRAFT"
	AdjustmentStatusApproved AdjustmentStatus = "APPROVED"
	AdjustmentStatusRejected AdjustmentStatus = "REJECTED"
)

// IsValid checks whether the adjustment status is supported.
func (s AdjustmentStatus) IsValid() bool {
	return s == AdjustmentStatusDraft || s == AdjustmentStatusApproved || s == AdjustmentStatusRejected
}

// StockAdjustment represents a manual stock correction request.
type StockAdjustment struct {
	ID               string
	AdjustmentNumber string
	MaterialID       string
	Direction        AdjustmentDirection
	UoMID            string
	QtyInput         decimal.Decimal
	Reason           AdjustmentReason
	Notes            *string
	Status           AdjustmentStatus
	CreatedBy        string
	ApprovedBy       *string
	ApprovedAt       *time.Time
	RejectionReason  *string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// NewStockAdjustment creates a new DRAFT StockAdjustment entity.
func NewStockAdjustment(
	number, materialID string,
	direction AdjustmentDirection,
	uomID string,
	qtyInput decimal.Decimal,
	reason AdjustmentReason,
	notes *string,
	createdBy string,
) *StockAdjustment {
	now := time.Now()
	return &StockAdjustment{
		ID:               uuid.NewString(),
		AdjustmentNumber: number,
		MaterialID:       materialID,
		Direction:        direction,
		UoMID:            uomID,
		QtyInput:         qtyInput,
		Reason:           reason,
		Notes:            notes,
		Status:           AdjustmentStatusDraft,
		CreatedBy:        createdBy,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
}

// StockAdjustmentFilter defines filter criteria for listing stock adjustments.
type StockAdjustmentFilter struct {
	Search     string
	MaterialID *string
	Status     *AdjustmentStatus
	Direction  *AdjustmentDirection
}

// StockAdjustmentRepository defines persistence operations for StockAdjustment.
type StockAdjustmentRepository interface {
	GetByID(ctx context.Context, id string) (*StockAdjustment, error)
	GetByIDForUpdate(ctx context.Context, id string) (*StockAdjustment, error)
	List(ctx context.Context, filter StockAdjustmentFilter, params response.PaginationParams) ([]*StockAdjustment, int64, error)
	Create(ctx context.Context, adj *StockAdjustment) error
	Update(ctx context.Context, adj *StockAdjustment) error
	CountByMonth(ctx context.Context, year int, month time.Month) (int64, error)
}
