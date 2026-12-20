package usecase

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/bagusyanuar/flex-be/internal/modules/sales/domain"
	"github.com/bagusyanuar/flex-be/pkg/money"
)

// SalesItemInput represents a single line item input for creating or updating a sale.
type SalesItemInput struct {
	MaterialID     string
	UoMID          string
	Qty            decimal.Decimal
	UnitPrice      int64
	DiscountAmount int64
	Notes          *string
}

// CreateSalesInput holds input data for creating a direct sale.
type CreateSalesInput struct {
	CustomerID     *string
	CustomerName   *string
	SalesDate      time.Time
	DueDate        *time.Time
	DiscountAmount int64
	Notes          *string
	AutoConfirm    bool
	Items          []SalesItemInput
}

// UpdateSalesInput holds input data for updating a DRAFT sale.
type UpdateSalesInput struct {
	CustomerID     *string
	CustomerName   *string
	SalesDate      time.Time
	DueDate        *time.Time
	DiscountAmount int64
	Notes          *string
	Items          []SalesItemInput
}

// RecordSalesPaymentInput holds input data for recording a customer receivable payment.
type RecordSalesPaymentInput struct {
	PaymentDate     time.Time
	Amount          int64
	PaymentMethod   domain.PaymentMethod
	ReferenceNumber *string
	Notes           *string
}

// SalesSummaryView is the enriched sale summary DTO.
type SalesSummaryView struct {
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
	Status             domain.SalesStatus
	PaymentStatus      domain.PaymentStatus
	Notes              *string
	CreatedBy          string
	ConfirmedBy        *string
	ConfirmedAt        *time.Time
	CancelledBy        *string
	CancelledAt        *time.Time
	CancellationReason *string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// SalesItemView is the enriched sale line item DTO.
type SalesItemView struct {
	ID             string
	MaterialID     string
	SKU            string
	VariantName    string
	UoMID          string
	UoMCode        string
	Qty            decimal.Decimal
	UnitPrice      money.Money
	DiscountAmount money.Money
	Subtotal       money.Money
	Notes          *string
}

// SalesPaymentView is the sale payment DTO.
type SalesPaymentView struct {
	ID              string
	PaymentNumber   string
	PaymentDate     time.Time
	Amount          money.Money
	PaymentMethod   domain.PaymentMethod
	ReferenceNumber *string
	Notes           *string
	CreatedBy       string
	CreatedAt       time.Time
}

// SalesDetailView extends SalesSummaryView with items and payment history.
type SalesDetailView struct {
	SalesSummaryView
	Items    []SalesItemView
	Payments []SalesPaymentView
}
