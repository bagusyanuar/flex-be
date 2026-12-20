package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/bagusyanuar/flex-be/pkg/money"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// SalesStatus represents the lifecycle state of a Sale.
type SalesStatus string

const (
	SalesStatusDraft     SalesStatus = "DRAFT"
	SalesStatusConfirmed SalesStatus = "CONFIRMED"
	SalesStatusCancelled SalesStatus = "CANCELLED"
)

// IsValid checks whether the sales status is supported.
func (s SalesStatus) IsValid() bool {
	return s == SalesStatusDraft || s == SalesStatusConfirmed || s == SalesStatusCancelled
}

// PaymentStatus represents the customer receivable settlement state.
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

// PaymentMethod represents how a customer payment was received.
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

// Sale represents a direct sales header.
type Sale struct {
	ID                 string
	SalesNumber        string
	CustomerID         *string
	CustomerName       string
	SalesDate          time.Time
	DueDate            *time.Time
	SubtotalAmount     money.Money
	DiscountAmount     money.Money
	TotalAmount        money.Money
	PaidAmount         money.Money
	RemainingAmount    money.Money
	Status             SalesStatus
	PaymentStatus      PaymentStatus
	Notes              *string
	CreatedBy          string
	ConfirmedBy        *string
	ConfirmedAt        *time.Time
	CancelledBy        *string
	CancelledAt        *time.Time
	CancellationReason *string
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          *time.Time
}

// NewSale creates a new DRAFT Sale entity.
func NewSale(
	number string,
	customerID *string,
	customerName string,
	salesDate time.Time,
	dueDate *time.Time,
	subtotal, discount, total money.Money,
	notes *string,
	createdBy string,
) *Sale {
	now := time.Now()
	return &Sale{
		ID:              uuid.NewString(),
		SalesNumber:     number,
		CustomerID:      customerID,
		CustomerName:    customerName,
		SalesDate:       salesDate,
		DueDate:         dueDate,
		SubtotalAmount:  subtotal,
		DiscountAmount:  discount,
		TotalAmount:     total,
		PaidAmount:      money.Zero(total.Currency()),
		RemainingAmount: total,
		Status:          SalesStatusDraft,
		PaymentStatus:   PaymentStatusUnpaid,
		Notes:           notes,
		CreatedBy:       createdBy,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
}

// RecalculatePaymentStatus updates RemainingAmount and PaymentStatus based on PaidAmount and TotalAmount.
func (s *Sale) RecalculatePaymentStatus() {
	rem := s.TotalAmount.Amount() - s.PaidAmount.Amount()
	if rem < 0 {
		rem = 0
	}
	s.RemainingAmount = money.MustNew(rem, s.TotalAmount.Currency())
	switch {
	case s.PaidAmount.Amount() <= 0:
		s.PaymentStatus = PaymentStatusUnpaid
	case rem == 0:
		s.PaymentStatus = PaymentStatusPaid
	default:
		s.PaymentStatus = PaymentStatusPartial
	}
}

// SalesItem represents a line item inside a Sale.
type SalesItem struct {
	ID             string
	SalesID        string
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

// NewSalesItem creates a new SalesItem entity.
func NewSalesItem(salesID, materialID, uomID string, qty decimal.Decimal, unitPrice, discount, subtotal money.Money, notes *string) *SalesItem {
	now := time.Now()
	return &SalesItem{
		ID:             uuid.NewString(),
		SalesID:        salesID,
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

// SalesPayment represents an append-only customer receivable payment record.
type SalesPayment struct {
	ID              string
	PaymentNumber   string
	SalesID         string
	PaymentDate     time.Time
	Amount          money.Money
	PaymentMethod   PaymentMethod
	ReferenceNumber *string
	Notes           *string
	CreatedBy       string
	CreatedAt       time.Time
}

// NewSalesPayment creates a new SalesPayment entity.
func NewSalesPayment(paymentNumber, salesID string, paymentDate time.Time, amount money.Money, method PaymentMethod, refNumber, notes *string, createdBy string) *SalesPayment {
	return &SalesPayment{
		ID:              uuid.NewString(),
		PaymentNumber:   paymentNumber,
		SalesID:         salesID,
		PaymentDate:     paymentDate,
		Amount:          amount,
		PaymentMethod:   method,
		ReferenceNumber: refNumber,
		Notes:           notes,
		CreatedBy:       createdBy,
		CreatedAt:       time.Now(),
	}
}

// SalesFilter defines filter criteria for listing sales.
type SalesFilter struct {
	Search        string
	CustomerID    *string
	Status        *SalesStatus
	PaymentStatus *PaymentStatus
	DateFrom      *time.Time
	DateTo        *time.Time
}

// SalesRepository defines persistence operations for Sale, SalesItem, and SalesPayment.
type SalesRepository interface {
	GetByID(ctx context.Context, id string) (*Sale, error)
	GetByIDForUpdate(ctx context.Context, id string) (*Sale, error)
	List(ctx context.Context, filter SalesFilter, params response.PaginationParams) ([]*Sale, int64, error)
	Create(ctx context.Context, sale *Sale, items []*SalesItem) error
	UpdateWithItems(ctx context.Context, sale *Sale, items []*SalesItem) error
	UpdateStatus(ctx context.Context, sale *Sale) error
	Delete(ctx context.Context, id string) error
	GetItemsBySalesID(ctx context.Context, salesID string) ([]*SalesItem, error)
	GetPaymentsBySalesID(ctx context.Context, salesID string) ([]*SalesPayment, error)
	CreatePayment(ctx context.Context, payment *SalesPayment) error
	CountSalesByMonth(ctx context.Context, year int, month time.Month) (int64, error)
	CountPaymentsByMonth(ctx context.Context, year int, month time.Month) (int64, error)
}

// Cross-module summary DTOs & ports (Zero GORM/cross-module imports).

// CustomerSummary holds minimal customer metadata needed by sales.
type CustomerSummary struct {
	ID       string
	Name     string
	IsActive bool
}

// MaterialSummary holds minimal material metadata needed by sales.
type MaterialSummary struct {
	ID          string
	SKU         string
	VariantName string
}

// UoMSummary holds minimal UoM metadata needed by sales.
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

// CustomerReader reads minimal customer data from the customer module.
type CustomerReader interface {
	GetCustomerByID(ctx context.Context, id string) (*CustomerSummary, error)
}

// MaterialReader reads minimal material data from the material module.
type MaterialReader interface {
	GetMaterialsByIDs(ctx context.Context, ids []string) ([]*MaterialSummary, error)
}

// UoMReader reads minimal UoM data from the uom module.
type UoMReader interface {
	GetUoMsByIDs(ctx context.Context, ids []string) ([]*UoMSummary, error)
}

// StockMutator posts SALES_OUT and SALES_VOID movements to the inventory module.
type StockMutator interface {
	PostSalesOut(ctx context.Context, items []StockMovementItem) error
	PostSalesVoid(ctx context.Context, items []StockMovementItem) error
}
