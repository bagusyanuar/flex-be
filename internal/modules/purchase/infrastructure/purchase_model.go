package infrastructure

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/internal/modules/purchase/domain"
	"github.com/bagusyanuar/flex-be/pkg/money"
)

// PurchaseModel is the GORM persistence model for the purchases table.
type PurchaseModel struct {
	ID                    string         `gorm:"column:id;type:uuid;primaryKey"`
	PurchaseNumber        string         `gorm:"column:purchase_number;type:varchar(60);not null"`
	SupplierID            *string        `gorm:"column:supplier_id;type:uuid"`
	SupplierName          string         `gorm:"column:supplier_name;type:varchar(150);not null"`
	SupplierInvoiceNumber *string        `gorm:"column:supplier_invoice_number;type:varchar(100)"`
	PurchaseDate          time.Time      `gorm:"column:purchase_date;type:date;not null"`
	DueDate               *time.Time     `gorm:"column:due_date;type:date"`
	SubtotalAmount        int64          `gorm:"column:subtotal_amount;not null"`
	DiscountAmount        int64          `gorm:"column:discount_amount;not null"`
	TotalAmount           int64          `gorm:"column:total_amount;not null"`
	PaidAmount            int64          `gorm:"column:paid_amount;not null"`
	RemainingAmount       int64          `gorm:"column:remaining_amount;not null"`
	Currency              string         `gorm:"column:currency;type:varchar(3);not null"`
	Status                string         `gorm:"column:status;type:varchar(20);not null"`
	PaymentStatus         string         `gorm:"column:payment_status;type:varchar(20);not null"`
	Notes                 *string        `gorm:"column:notes;type:text"`
	CreatedBy             string         `gorm:"column:created_by;type:uuid;not null"`
	ConfirmedBy           *string        `gorm:"column:confirmed_by;type:uuid"`
	ConfirmedAt           *time.Time     `gorm:"column:confirmed_at"`
	CancelledBy           *string        `gorm:"column:cancelled_by;type:uuid"`
	CancelledAt           *time.Time     `gorm:"column:cancelled_at"`
	CancellationReason    *string        `gorm:"column:cancellation_reason;type:text"`
	CreatedAt             time.Time      `gorm:"column:created_at;not null"`
	UpdatedAt             time.Time      `gorm:"column:updated_at;not null"`
	DeletedAt             gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName returns the PostgreSQL table name for PurchaseModel.
func (PurchaseModel) TableName() string {
	return "purchases"
}

// ToDomain converts PurchaseModel to a pure domain Purchase entity.
func (m *PurchaseModel) ToDomain() *domain.Purchase {
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}
	return &domain.Purchase{
		ID:                    m.ID,
		PurchaseNumber:        m.PurchaseNumber,
		SupplierID:            m.SupplierID,
		SupplierName:          m.SupplierName,
		SupplierInvoiceNumber: m.SupplierInvoiceNumber,
		PurchaseDate:          m.PurchaseDate,
		DueDate:               m.DueDate,
		SubtotalAmount:        money.MustNew(m.SubtotalAmount, m.Currency),
		DiscountAmount:        money.MustNew(m.DiscountAmount, m.Currency),
		TotalAmount:           money.MustNew(m.TotalAmount, m.Currency),
		PaidAmount:            money.MustNew(m.PaidAmount, m.Currency),
		RemainingAmount:       money.MustNew(m.RemainingAmount, m.Currency),
		Status:                domain.PurchaseStatus(m.Status),
		PaymentStatus:         domain.PaymentStatus(m.PaymentStatus),
		Notes:                 m.Notes,
		CreatedBy:             m.CreatedBy,
		ConfirmedBy:           m.ConfirmedBy,
		ConfirmedAt:           m.ConfirmedAt,
		CancelledBy:           m.CancelledBy,
		CancelledAt:           m.CancelledAt,
		CancellationReason:    m.CancellationReason,
		CreatedAt:             m.CreatedAt,
		UpdatedAt:             m.UpdatedAt,
		DeletedAt:             deletedAt,
	}
}

// FromPurchaseDomain converts a domain Purchase entity to PurchaseModel.
func FromPurchaseDomain(p *domain.Purchase) *PurchaseModel {
	return &PurchaseModel{
		ID:                    p.ID,
		PurchaseNumber:        p.PurchaseNumber,
		SupplierID:            p.SupplierID,
		SupplierName:          p.SupplierName,
		SupplierInvoiceNumber: p.SupplierInvoiceNumber,
		PurchaseDate:          p.PurchaseDate,
		DueDate:               p.DueDate,
		SubtotalAmount:        p.SubtotalAmount.Amount(),
		DiscountAmount:        p.DiscountAmount.Amount(),
		TotalAmount:           p.TotalAmount.Amount(),
		PaidAmount:            p.PaidAmount.Amount(),
		RemainingAmount:       p.RemainingAmount.Amount(),
		Currency:              p.TotalAmount.Currency(),
		Status:                string(p.Status),
		PaymentStatus:         string(p.PaymentStatus),
		Notes:                 p.Notes,
		CreatedBy:             p.CreatedBy,
		ConfirmedBy:           p.ConfirmedBy,
		ConfirmedAt:           p.ConfirmedAt,
		CancelledBy:           p.CancelledBy,
		CancelledAt:           p.CancelledAt,
		CancellationReason:    p.CancellationReason,
		CreatedAt:             p.CreatedAt,
		UpdatedAt:             p.UpdatedAt,
	}
}

// PurchaseItemModel is the GORM persistence model for the purchase_items table.
type PurchaseItemModel struct {
	ID             string          `gorm:"column:id;type:uuid;primaryKey"`
	PurchaseID     string          `gorm:"column:purchase_id;type:uuid;not null"`
	MaterialID     string          `gorm:"column:material_id;type:uuid;not null"`
	UoMID          string          `gorm:"column:uom_id;type:uuid;not null"`
	Qty            decimal.Decimal `gorm:"column:qty;type:numeric(14,4);not null"`
	UnitPrice      int64           `gorm:"column:unit_price;not null"`
	DiscountAmount int64           `gorm:"column:discount_amount;not null"`
	Subtotal       int64           `gorm:"column:subtotal;not null"`
	Currency       string          `gorm:"column:currency;type:varchar(3);not null"`
	Notes          *string         `gorm:"column:notes;type:text"`
	CreatedAt      time.Time       `gorm:"column:created_at;not null"`
	UpdatedAt      time.Time       `gorm:"column:updated_at;not null"`
}

// TableName returns the PostgreSQL table name for PurchaseItemModel.
func (PurchaseItemModel) TableName() string {
	return "purchase_items"
}

// ToDomain converts PurchaseItemModel to a pure domain PurchaseItem entity.
func (m *PurchaseItemModel) ToDomain() *domain.PurchaseItem {
	return &domain.PurchaseItem{
		ID:             m.ID,
		PurchaseID:     m.PurchaseID,
		MaterialID:     m.MaterialID,
		UoMID:          m.UoMID,
		Qty:            m.Qty,
		UnitPrice:      money.MustNew(m.UnitPrice, m.Currency),
		DiscountAmount: money.MustNew(m.DiscountAmount, m.Currency),
		Subtotal:       money.MustNew(m.Subtotal, m.Currency),
		Notes:          m.Notes,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}

// FromPurchaseItemDomain converts a domain PurchaseItem entity to PurchaseItemModel.
func FromPurchaseItemDomain(item *domain.PurchaseItem) *PurchaseItemModel {
	return &PurchaseItemModel{
		ID:             item.ID,
		PurchaseID:     item.PurchaseID,
		MaterialID:     item.MaterialID,
		UoMID:          item.UoMID,
		Qty:            item.Qty,
		UnitPrice:      item.UnitPrice.Amount(),
		DiscountAmount: item.DiscountAmount.Amount(),
		Subtotal:       item.Subtotal.Amount(),
		Currency:       item.Subtotal.Currency(),
		Notes:          item.Notes,
		CreatedAt:      item.CreatedAt,
		UpdatedAt:      item.UpdatedAt,
	}
}

// PurchasePaymentModel is the GORM persistence model for the purchase_payments table.
type PurchasePaymentModel struct {
	ID              string    `gorm:"column:id;type:uuid;primaryKey"`
	PaymentNumber   string    `gorm:"column:payment_number;type:varchar(60);not null"`
	PurchaseID      string    `gorm:"column:purchase_id;type:uuid;not null"`
	PaymentDate     time.Time `gorm:"column:payment_date;type:date;not null"`
	Amount          int64     `gorm:"column:amount;not null"`
	Currency        string    `gorm:"column:currency;type:varchar(3);not null"`
	PaymentMethod   string    `gorm:"column:payment_method;type:varchar(20);not null"`
	ReferenceNumber *string   `gorm:"column:reference_number;type:varchar(100)"`
	Notes           *string   `gorm:"column:notes;type:text"`
	CreatedBy       string    `gorm:"column:created_by;type:uuid;not null"`
	CreatedAt       time.Time `gorm:"column:created_at;not null"`
}

// TableName returns the PostgreSQL table name for PurchasePaymentModel.
func (PurchasePaymentModel) TableName() string {
	return "purchase_payments"
}

// ToDomain converts PurchasePaymentModel to a pure domain PurchasePayment entity.
func (m *PurchasePaymentModel) ToDomain() *domain.PurchasePayment {
	return &domain.PurchasePayment{
		ID:              m.ID,
		PaymentNumber:   m.PaymentNumber,
		PurchaseID:      m.PurchaseID,
		PaymentDate:     m.PaymentDate,
		Amount:          money.MustNew(m.Amount, m.Currency),
		PaymentMethod:   domain.PaymentMethod(m.PaymentMethod),
		ReferenceNumber: m.ReferenceNumber,
		Notes:           m.Notes,
		CreatedBy:       m.CreatedBy,
		CreatedAt:       m.CreatedAt,
	}
}

// FromPurchasePaymentDomain converts a domain PurchasePayment entity to PurchasePaymentModel.
func FromPurchasePaymentDomain(p *domain.PurchasePayment) *PurchasePaymentModel {
	return &PurchasePaymentModel{
		ID:              p.ID,
		PaymentNumber:   p.PaymentNumber,
		PurchaseID:      p.PurchaseID,
		PaymentDate:     p.PaymentDate,
		Amount:          p.Amount.Amount(),
		Currency:        p.Amount.Currency(),
		PaymentMethod:   string(p.PaymentMethod),
		ReferenceNumber: p.ReferenceNumber,
		Notes:           p.Notes,
		CreatedBy:       p.CreatedBy,
		CreatedAt:       p.CreatedAt,
	}
}
