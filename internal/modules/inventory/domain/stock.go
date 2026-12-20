package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/bagusyanuar/flex-be/pkg/response"
)

// MovementType enumerates all allowed stock ledger movement types.
type MovementType string

const (
	MovementPurchaseIn    MovementType = "PURCHASE_IN"
	MovementPurchaseVoid  MovementType = "PURCHASE_VOID"
	MovementSalesOut      MovementType = "SALES_OUT"
	MovementSalesVoid     MovementType = "SALES_VOID"
	MovementAdjustmentIn  MovementType = "ADJUSTMENT_IN"
	MovementAdjustmentOut MovementType = "ADJUSTMENT_OUT"
	MovementOpname        MovementType = "OPNAME"
)

// IsValid checks whether the movement type is supported.
func (m MovementType) IsValid() bool {
	switch m {
	case MovementPurchaseIn, MovementPurchaseVoid, MovementSalesOut, MovementSalesVoid,
		MovementAdjustmentIn, MovementAdjustmentOut, MovementOpname:
		return true
	default:
		return false
	}
}

// ReferenceType enumerates the source document module for a ledger entry.
type ReferenceType string

const (
	ReferencePurchase   ReferenceType = "PURCHASE"
	ReferenceSales      ReferenceType = "SALES"
	ReferenceAdjustment ReferenceType = "ADJUSTMENT"
	ReferenceOpname     ReferenceType = "OPNAME"
)

// Stock represents the current physical stock balance (on-hand) for a material SKU in base UoM.
type Stock struct {
	ID         string
	MaterialID string
	QtyOnHand  decimal.Decimal
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// NewStock creates a new zero-balance Stock entity for a material.
func NewStock(materialID string) *Stock {
	now := time.Now()
	return &Stock{
		ID:         uuid.NewString(),
		MaterialID: materialID,
		QtyOnHand:  decimal.Zero,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}

// StockLedger represents an immutable append-only stock movement record (kartu stok).
type StockLedger struct {
	ID               string
	MaterialID       string
	MovementType     MovementType
	ReferenceType    ReferenceType
	ReferenceID      string
	ReferenceNumber  string
	UoMID            string
	QtyInput         decimal.Decimal
	ConversionFactor decimal.Decimal
	BaseUoMID        string
	QtyChange        decimal.Decimal
	BalanceBefore    decimal.Decimal
	BalanceAfter     decimal.Decimal
	Notes            *string
	CreatedBy        string
	CreatedAt        time.Time
}

// NewStockLedger constructs a new immutable StockLedger entry.
func NewStockLedger(
	materialID string,
	movementType MovementType,
	refType ReferenceType,
	refID, refNumber string,
	uomID string,
	qtyInput, conversionFactor decimal.Decimal,
	baseUoMID string,
	qtyChange, balanceBefore, balanceAfter decimal.Decimal,
	notes *string,
	createdBy string,
) *StockLedger {
	return &StockLedger{
		ID:               uuid.NewString(),
		MaterialID:       materialID,
		MovementType:     movementType,
		ReferenceType:    refType,
		ReferenceID:      refID,
		ReferenceNumber:  refNumber,
		UoMID:            uomID,
		QtyInput:         qtyInput,
		ConversionFactor: conversionFactor,
		BaseUoMID:        baseUoMID,
		QtyChange:        qtyChange,
		BalanceBefore:    balanceBefore,
		BalanceAfter:     balanceAfter,
		Notes:            notes,
		CreatedBy:        createdBy,
		CreatedAt:        time.Now(),
	}
}

// StockFilter defines filter criteria for listing stock balances.
type StockFilter struct {
	Search       string
	LowStockOnly bool
	CategoryID   *string
	BrandID      *string
}

// StockLedgerFilter defines filter criteria for listing immutable stock ledger entries.
type StockLedgerFilter struct {
	MaterialID    *string
	MovementType  *MovementType
	ReferenceType *ReferenceType
	DateFrom      *time.Time
	DateTo        *time.Time
}

// StockRepository defines persistence operations for Stock balances.
type StockRepository interface {
	GetByMaterialID(ctx context.Context, materialID string) (*Stock, error)
	GetByMaterialIDs(ctx context.Context, materialIDs []string) ([]*Stock, error)
	// GetOrCreateForUpdate locks the stock row with SELECT ... FOR UPDATE inside an active transaction.
	GetOrCreateForUpdate(ctx context.Context, materialID string) (*Stock, error)
	UpdateQty(ctx context.Context, stock *Stock) error
	List(ctx context.Context, materialIDs []string, lowStockOnly bool, params response.PaginationParams) ([]*Stock, int64, error)
	ListBalances(ctx context.Context, materialIDs []string) ([]*Stock, error)
}

// StockLedgerRepository defines persistence operations for immutable StockLedger entries.
type StockLedgerRepository interface {
	Create(ctx context.Context, entry *StockLedger) error
	List(ctx context.Context, filter StockLedgerFilter, params response.PaginationParams) ([]*StockLedger, int64, error)
	HasMaterialLedgers(ctx context.Context, materialID string) (bool, error)
}

// Minimal cross-module summary DTOs & reader ports (Zero GORM/cross-module imports).

// MaterialSummary holds minimal material metadata needed by inventory.
type MaterialSummary struct {
	ID          string
	ProductID   string
	SKU         string
	VariantName string
	BaseUoMID   string
	MinStock    decimal.Decimal
}

// ProductSummary holds minimal product metadata needed by inventory.
type ProductSummary struct {
	ID         string
	Name       string
	CategoryID string
	BrandID    *string
}

// UoMSummary holds minimal UoM metadata needed by inventory.
type UoMSummary struct {
	ID           string
	Code         string
	Name         string
	AllowDecimal bool
}

// ConversionSummary holds minimal UoM conversion metadata needed by inventory.
type ConversionSummary struct {
	MaterialID       string
	UoMID            string
	ConversionFactor decimal.Decimal
}

// MaterialReader reads minimal material and product data from the material module.
type MaterialReader interface {
	GetMaterialByID(ctx context.Context, id string) (*MaterialSummary, error)
	GetMaterialsByIDs(ctx context.Context, ids []string) ([]*MaterialSummary, error)
	SearchMaterialIDs(ctx context.Context, search string, categoryID, brandID *string) ([]string, error)
	GetProductsByIDs(ctx context.Context, ids []string) ([]*ProductSummary, error)
	GetConversionsByMaterialID(ctx context.Context, materialID string) ([]*ConversionSummary, error)
	GetConversionsByMaterialIDs(ctx context.Context, materialIDs []string) ([]*ConversionSummary, error)
}

// UoMReader reads minimal UoM metadata from the uom module.
type UoMReader interface {
	GetUoMByID(ctx context.Context, id string) (*UoMSummary, error)
	GetUoMsByIDs(ctx context.Context, ids []string) ([]*UoMSummary, error)
}
