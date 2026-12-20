package usecase

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/bagusyanuar/flex-be/internal/modules/inventory/domain"
)

// StockBalanceView is the enriched stock balance DTO returned by StockUsecase.
type StockBalanceView struct {
	MaterialID  string
	SKU         string
	ProductName string
	VariantName string
	BaseUoMID   string
	BaseUoMCode string
	QtyOnHand   decimal.Decimal
	MinStock    decimal.Decimal
	IsLowStock  bool
	UpdatedAt   time.Time
}

// UoMConversionView represents an alternative UoM conversion for a material.
type UoMConversionView struct {
	UoMID            string
	UoMCode          string
	ConversionFactor decimal.Decimal
}

// StockBalanceDetailView extends StockBalanceView with available UoM conversions.
type StockBalanceDetailView struct {
	StockBalanceView
	UoMConversions []UoMConversionView
}

// StockLedgerView is the enriched immutable ledger DTO.
type StockLedgerView struct {
	ID               string
	MaterialID       string
	SKU              string
	VariantName      string
	MovementType     domain.MovementType
	ReferenceType    domain.ReferenceType
	ReferenceID      string
	ReferenceNumber  string
	UoMID            string
	UoMCode          string
	QtyInput         decimal.Decimal
	ConversionFactor decimal.Decimal
	BaseUoMID        string
	BaseUoMCode      string
	QtyChange        decimal.Decimal
	BalanceBefore    decimal.Decimal
	BalanceAfter     decimal.Decimal
	Notes            *string
	CreatedBy        string
	CreatedAt        time.Time
}

// RecordStockMovementInput is the cross-module contract for mutating stock atomically.
// Used by purchase, sales, adjustment, and opname workflows.
type RecordStockMovementInput struct {
	MaterialID      string
	MovementType    domain.MovementType
	ReferenceType   domain.ReferenceType
	ReferenceID     string
	ReferenceNumber string
	UoMID           string
	QtyInput        decimal.Decimal
	Notes           *string
	CreatedBy       string
}

// CreateStockAdjustmentInput holds input data for creating a draft stock adjustment.
type CreateStockAdjustmentInput struct {
	MaterialID string
	Direction  domain.AdjustmentDirection
	UoMID      string
	QtyInput   decimal.Decimal
	Reason     domain.AdjustmentReason
	Notes      *string
}

// StockAdjustmentView is the enriched stock adjustment DTO.
type StockAdjustmentView struct {
	ID               string
	AdjustmentNumber string
	MaterialID       string
	SKU              string
	VariantName      string
	Direction        domain.AdjustmentDirection
	UoMID            string
	UoMCode          string
	QtyInput         decimal.Decimal
	Reason           domain.AdjustmentReason
	Notes            *string
	Status           domain.AdjustmentStatus
	CreatedBy        string
	ApprovedBy       *string
	ApprovedAt       *time.Time
	RejectionReason  *string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// CreateStockOpnameInput holds input data for creating a draft stock opname session.
type CreateStockOpnameInput struct {
	OpnameDate  time.Time
	Notes       *string
	MaterialIDs []string
}

// UpdateStockOpnameItemInput holds physical count input for a single opname item.
type UpdateStockOpnameItemInput struct {
	MaterialID  string
	PhysicalQty decimal.Decimal
	Notes       *string
}

// UpdateStockOpnameInput holds input data for updating a draft stock opname.
type UpdateStockOpnameInput struct {
	Notes *string
	Items []UpdateStockOpnameItemInput
}

// StockOpnameSummaryView is the list DTO for stock opname sessions.
type StockOpnameSummaryView struct {
	ID              string
	OpnameNumber    string
	OpnameDate      time.Time
	Notes           *string
	Status          domain.OpnameStatus
	ItemCount       int64
	CreatedBy       string
	SubmittedBy     *string
	SubmittedAt     *time.Time
	ApprovedBy      *string
	ApprovedAt      *time.Time
	RejectionReason *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// StockOpnameItemView is the enriched opname line item DTO.
type StockOpnameItemView struct {
	ID          string
	MaterialID  string
	SKU         string
	VariantName string
	BaseUoMCode string
	SystemQty   decimal.Decimal
	PhysicalQty decimal.Decimal
	DiffQty     decimal.Decimal
	Notes       *string
}

// StockOpnameDetailView extends StockOpnameSummaryView with line items.
type StockOpnameDetailView struct {
	StockOpnameSummaryView
	Items []StockOpnameItemView
}
