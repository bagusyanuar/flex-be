package usecase

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/bagusyanuar/flex-be/internal/modules/purchase/domain"
	"github.com/bagusyanuar/flex-be/pkg/money"
)

// PurchaseItemInput represents a single line item input for creating or updating a purchase.
type PurchaseItemInput struct {
	MaterialID     string
	UoMID          string
	Qty            decimal.Decimal
	UnitPrice      int64
	DiscountAmount int64
	Notes          *string
}

// CreatePurchaseInput holds input data for creating a direct purchase.
type CreatePurchaseInput struct {
	SupplierID            *string
	SupplierName          *string
	SupplierInvoiceNumber *string
	PurchaseDate          time.Time
	DueDate               *time.Time
	DiscountAmount        int64
	Notes                 *string
	AutoConfirm           bool
	Items                 []PurchaseItemInput
}

// UpdatePurchaseInput holds input data for updating a DRAFT purchase.
type UpdatePurchaseInput struct {
	SupplierID            *string
	SupplierName          *string
	SupplierInvoiceNumber *string
	PurchaseDate          time.Time
	DueDate               *time.Time
	DiscountAmount        int64
	Notes                 *string
	Items                 []PurchaseItemInput
}

// RecordPurchasePaymentInput holds input data for recording a supplier debt payment.
type RecordPurchasePaymentInput struct {
	PaymentDate     time.Time
	Amount          int64
	PaymentMethod   domain.PaymentMethod
	ReferenceNumber *string
	Notes           *string
}

// PurchaseSummaryView is the enriched purchase summary DTO.
type PurchaseSummaryView struct {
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
	Status                domain.PurchaseStatus
	PaymentStatus         domain.PaymentStatus
	Notes                 *string
	CreatedBy             string
	ConfirmedBy           *string
	ConfirmedAt           *time.Time
	CancelledBy           *string
	CancelledAt           *time.Time
	CancellationReason    *string
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

// PurchaseItemView is the enriched purchase line item DTO.
type PurchaseItemView struct {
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

// PurchasePaymentView is the purchase payment DTO.
type PurchasePaymentView struct {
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

// PurchaseDetailView extends PurchaseSummaryView with items and payment history.
type PurchaseDetailView struct {
	PurchaseSummaryView
	Items    []PurchaseItemView
	Payments []PurchasePaymentView
}
