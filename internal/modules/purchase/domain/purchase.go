package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/bagusyanuar/flex-be/pkg/money"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// PurchaseStatus represents the lifecycle state of a Purchase.
type PurchaseStatus string

const (
	PurchaseStatusDraft     PurchaseStatus = "DRAFT"
	PurchaseStatusConfirmed PurchaseStatus = "CONFIRMED"
	PurchaseStatusCancelled PurchaseStatus = "CANCELLED"
)

// IsValid checks whether the purchase status is supported.
func (s PurchaseStatus) IsValid() bool {
	return s == PurchaseStatusDraft || s == PurchaseStatusConfirmed || s == PurchaseStatusCancelled
}

// PaymentStatus represents the supplier debt settlement state.
type PaymentStatus string

const (
	PaymentStatusUnpaid  PaymentStatus = "UNPAID"
	PaymentStatusPartial PaymentStatus = "PARTIAL"
	PaymentStatusPaid    PaymentStatus = "PAID"
)

// IsValid checks whether the payment status is supported.
func (s PaymentStatus) IsValid() bool {
	return s == PaymentStatusUnpaid || s == PaymentStatusPartial || s == PaymentStatusPaid
}

// PaymentMethod represents how a supplier payment was made.
type PaymentMethod string

const (
	PaymentMethodCash     PaymentMethod = "CASH"
	PaymentMethodTransfer PaymentMethod = "TRANSFER"
	PaymentMethodGiro     PaymentMethod = "GIRO"
	PaymentMethodOther    PaymentMethod = "OTHER"
)

// IsValid checks whether the payment method is supported.
func (m PaymentMethod) IsValid() bool {
	switch m {
	case PaymentMethodCash, PaymentMethodTransfer, PaymentMethodGiro, PaymentMethodOther:
		return true
	default:
		return false
	}
}

// Purchase represents a direct purchase header.
type Purchase struct {
	ID                    string
	PurchaseNumber        string
	SupplierID            *string
	SupplierName          string
	SupplierInvoiceNumber *string
	PurchaseDate          time.Time
	DueDate               *time.Time
	SubtotalAmount        money.Money
	DiscountAmount        money.Money
	TotalAmount           money.Money
	PaidAmount            money.Money
	RemainingAmount       money.Money
	Status                PurchaseStatus
	PaymentStatus         PaymentStatus
	Notes                 *string
	CreatedBy             string
	ConfirmedBy           *string
	ConfirmedAt           *time.Time
	CancelledBy           *string
	CancelledAt           *time.Time
	CancellationReason    *string
	CreatedAt             time.Time
	UpdatedAt             time.Time
	DeletedAt             *time.Time
}

// NewPurchase creates a new DRAFT Purchase entity.
func NewPurchase(
	number string,
	supplierID *string,
	supplierName string,
	supplierInvoiceNumber *string,
	purchaseDate time.Time,
	dueDate *time.Time,
	subtotal, discount, total money.Money,
	notes *string,
	createdBy string,
) *Purchase {
	now := time.Now()
	return &Purchase{
		ID:                    uuid.NewString(),
		PurchaseNumber:        number,
		SupplierID:            supplierID,
		SupplierName:          supplierName,
		SupplierInvoiceNumber: supplierInvoiceNumber,
		PurchaseDate:          purchaseDate,
		DueDate:               dueDate,
		SubtotalAmount:        subtotal,
		DiscountAmount:        discount,
		TotalAmount:           total,
		PaidAmount:            money.Zero(total.Currency()),
		RemainingAmount:       total,
		Status:                PurchaseStatusDraft,
		PaymentStatus:         PaymentStatusUnpaid,
		Notes:                 notes,
		CreatedBy:             createdBy,
		CreatedAt:             now,
		UpdatedAt:             now,
	}
}

// RecalculatePaymentStatus updates RemainingAmount and PaymentStatus based on PaidAmount and TotalAmount.
func (p *Purchase) RecalculatePaymentStatus() {
	rem := p.TotalAmount.Amount() - p.PaidAmount.Amount()
	if rem < 0 {
		rem = 0
	}
	p.RemainingAmount = money.MustNew(rem, p.TotalAmount.Currency())
	switch {
	case p.PaidAmount.Amount() <= 0:
		p.PaymentStatus = PaymentStatusUnpaid
	case rem == 0:
		p.PaymentStatus = PaymentStatusPaid
	default:
		p.PaymentStatus = PaymentStatusPartial
	}
}

// PurchaseItem represents a line item inside a Purchase.
type PurchaseItem struct {
	ID             string
	PurchaseID     string
	MaterialID     string
	UoMID          string
	Qty            decimal.Decimal
	UnitPrice      money.Money
	DiscountAmount money.Money
	Subtotal       money.Money
	Notes          *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// NewPurchaseItem creates a new PurchaseItem entity.
func NewPurchaseItem(purchaseID, materialID, uomID string, qty decimal.Decimal, unitPrice, discount, subtotal money.Money, notes *string) *PurchaseItem {
	now := time.Now()
	return &PurchaseItem{
		ID:             uuid.NewString(),
		PurchaseID:     purchaseID,
		MaterialID:     materialID,
		UoMID:          uomID,
		Qty:            qty,
		UnitPrice:      unitPrice,
		DiscountAmount: discount,
		Subtotal:       subtotal,
		Notes:          notes,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

// PurchasePayment represents an append-only supplier debt payment record.
type PurchasePayment struct {
	ID              string
	PaymentNumber   string
	PurchaseID      string
	PaymentDate     time.Time
	Amount          money.Money
	PaymentMethod   PaymentMethod
	ReferenceNumber *string
	Notes           *string
	CreatedBy       string
	CreatedAt       time.Time
}

// NewPurchasePayment creates a new PurchasePayment entity.
func NewPurchasePayment(paymentNumber, purchaseID string, paymentDate time.Time, amount money.Money, method PaymentMethod, refNumber, notes *string, createdBy string) *PurchasePayment {
	return &PurchasePayment{
		ID:              uuid.NewString(),
		PaymentNumber:   paymentNumber,
		PurchaseID:      purchaseID,
		PaymentDate:     paymentDate,
		Amount:          amount,
		PaymentMethod:   method,
		ReferenceNumber: refNumber,
		Notes:           notes,
		CreatedBy:       createdBy,
		CreatedAt:       time.Now(),
	}
}

// PurchaseFilter defines filter criteria for listing purchases.
type PurchaseFilter struct {
	Search        string
	SupplierID    *string
	Status        *PurchaseStatus
	PaymentStatus *PaymentStatus
	DateFrom      *time.Time
	DateTo        *time.Time
}

// PurchaseRepository defines persistence operations for Purchase, PurchaseItem, and PurchasePayment.
type PurchaseRepository interface {
	GetByID(ctx context.Context, id string) (*Purchase, error)
	GetByIDForUpdate(ctx context.Context, id string) (*Purchase, error)
	List(ctx context.Context, filter PurchaseFilter, params response.PaginationParams) ([]*Purchase, int64, error)
	Create(ctx context.Context, purchase *Purchase, items []*PurchaseItem) error
	UpdateWithItems(ctx context.Context, purchase *Purchase, items []*PurchaseItem) error
	UpdateStatus(ctx context.Context, purchase *Purchase) error
	Delete(ctx context.Context, id string) error
	GetItemsByPurchaseID(ctx context.Context, purchaseID string) ([]*PurchaseItem, error)
	GetPaymentsByPurchaseID(ctx context.Context, purchaseID string) ([]*PurchasePayment, error)
	CreatePayment(ctx context.Context, payment *PurchasePayment) error
	CountPurchasesByMonth(ctx context.Context, year int, month time.Month) (int64, error)
	CountPaymentsByMonth(ctx context.Context, year int, month time.Month) (int64, error)
}

// Cross-module summary DTOs & ports (Zero GORM/cross-module imports).

// SupplierSummary holds minimal supplier metadata needed by purchase.
type SupplierSummary struct {
	ID       string
	Name     string
	IsActive bool
}

// MaterialSummary holds minimal material metadata needed by purchase.
type MaterialSummary struct {
	ID          string
	SKU         string
	VariantName string
}

// UoMSummary holds minimal UoM metadata needed by purchase.
type UoMSummary struct {
	ID   string
	Code string
}

// StockMovementItem represents a single stock mutation request sent to inventory.
type StockMovementItem struct {
	MaterialID      string
	UoMID           string
	Qty             decimal.Decimal
	ReferenceID     string
	ReferenceNumber string
	Notes           *string
	CreatedBy       string
}

// SupplierReader reads minimal supplier data from the supplier module.
type SupplierReader interface {
	GetSupplierByID(ctx context.Context, id string) (*SupplierSummary, error)
	GetSuppliersByIDs(ctx context.Context, ids []string) ([]*SupplierSummary, error)
}

// MaterialReader reads minimal material data from the material module.
type MaterialReader interface {
	GetMaterialsByIDs(ctx context.Context, ids []string) ([]*MaterialSummary, error)
}

// UoMReader reads minimal UoM data from the uom module.
type UoMReader interface {
	GetUoMsByIDs(ctx context.Context, ids []string) ([]*UoMSummary, error)
}

// StockMutator posts PURCHASE_IN and PURCHASE_VOID movements to the inventory module.
type StockMutator interface {
	PostPurchaseIn(ctx context.Context, items []StockMovementItem) error
	PostPurchaseVoid(ctx context.Context, items []StockMovementItem) error
}
