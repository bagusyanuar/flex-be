package infrastructure

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/internal/modules/sales/domain"
	"github.com/bagusyanuar/flex-be/pkg/money"
)

// SalesModel is the GORM persistence model for the sales table.
type SalesModel struct {
	ID                 string         `gorm:"column:id;type:uuid;primaryKey"`
	SalesNumber        string         `gorm:"column:sales_number;type:varchar(60);not null"`
	CustomerID         *string        `gorm:"column:customer_id;type:uuid"`
	CustomerName       string         `gorm:"column:customer_name;type:varchar(150);not null"`
	SalesDate          time.Time      `gorm:"column:sales_date;type:date;not null"`
	DueDate            *time.Time     `gorm:"column:due_date;type:date"`
	SubtotalAmount     int64          `gorm:"column:subtotal_amount;not null"`
	DiscountAmount     int64          `gorm:"column:discount_amount;not null"`
	TotalAmount        int64          `gorm:"column:total_amount;not null"`
	PaidAmount         int64          `gorm:"column:paid_amount;not null"`
	RemainingAmount    int64          `gorm:"column:remaining_amount;not null"`
	Currency           string         `gorm:"column:currency;type:varchar(3);not null"`
	Status             string         `gorm:"column:status;type:varchar(20);not null"`
	PaymentStatus      string         `gorm:"column:payment_status;type:varchar(20);not null"`
	Notes              *string        `gorm:"column:notes;type:text"`
	CreatedBy          string         `gorm:"column:created_by;type:uuid;not null"`
	ConfirmedBy        *string        `gorm:"column:confirmed_by;type:uuid"`
	ConfirmedAt        *time.Time     `gorm:"column:confirmed_at"`
	CancelledBy        *string        `gorm:"column:cancelled_by;type:uuid"`
	CancelledAt        *time.Time     `gorm:"column:cancelled_at"`
	CancellationReason *string        `gorm:"column:cancellation_reason;type:text"`
	CreatedAt          time.Time      `gorm:"column:created_at;not null"`
	UpdatedAt          time.Time      `gorm:"column:updated_at;not null"`
	DeletedAt          gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName returns the PostgreSQL table name for SalesModel.
func (SalesModel) TableName() string {
	return "sales"
}

// ToDomain converts SalesModel to a pure domain Sale entity.
func (m *SalesModel) ToDomain() *domain.Sale {
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}
	return &domain.Sale{
		ID:                 m.ID,
		SalesNumber:        m.SalesNumber,
		CustomerID:         m.CustomerID,
		CustomerName:       m.CustomerName,
		SalesDate:          m.SalesDate,
		DueDate:            m.DueDate,
		SubtotalAmount:     money.MustNew(m.SubtotalAmount, m.Currency),
		DiscountAmount:     money.MustNew(m.DiscountAmount, m.Currency),
		TotalAmount:        money.MustNew(m.TotalAmount, m.Currency),
		PaidAmount:         money.MustNew(m.PaidAmount, m.Currency),
		RemainingAmount:    money.MustNew(m.RemainingAmount, m.Currency),
		Status:             domain.SalesStatus(m.Status),
		PaymentStatus:      domain.PaymentStatus(m.PaymentStatus),
		Notes:              m.Notes,
		CreatedBy:          m.CreatedBy,
		ConfirmedBy:        m.ConfirmedBy,
		ConfirmedAt:        m.ConfirmedAt,
		CancelledBy:        m.CancelledBy,
		CancelledAt:        m.CancelledAt,
		CancellationReason: m.CancellationReason,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt,
		DeletedAt:          deletedAt,
	}
}

// FromSalesDomain converts a domain Sale entity to SalesModel.
func FromSalesDomain(s *domain.Sale) *SalesModel {
	return &SalesModel{
		ID:                 s.ID,
		SalesNumber:        s.SalesNumber,
		CustomerID:         s.CustomerID,
		CustomerName:       s.CustomerName,
		SalesDate:          s.SalesDate,
		DueDate:            s.DueDate,
		SubtotalAmount:     s.SubtotalAmount.Amount(),
		DiscountAmount:     s.DiscountAmount.Amount(),
		TotalAmount:        s.TotalAmount.Amount(),
		PaidAmount:         s.PaidAmount.Amount(),
		RemainingAmount:    s.RemainingAmount.Amount(),
		Currency:           s.TotalAmount.Currency(),
		Status:             string(s.Status),
		PaymentStatus:      string(s.PaymentStatus),
		Notes:              s.Notes,
		CreatedBy:          s.CreatedBy,
		ConfirmedBy:        s.ConfirmedBy,
		ConfirmedAt:        s.ConfirmedAt,
		CancelledBy:        s.CancelledBy,
		CancelledAt:        s.CancelledAt,
		CancellationReason: s.CancellationReason,
		CreatedAt:          s.CreatedAt,
		UpdatedAt:          s.UpdatedAt,
	}
}

// SalesItemModel is the GORM persistence model for the sales_items table.
type SalesItemModel struct {
	ID             string          `gorm:"column:id;type:uuid;primaryKey"`
	SalesID        string          `gorm:"column:sales_id;type:uuid;not null"`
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

// TableName returns the PostgreSQL table name for SalesItemModel.
func (SalesItemModel) TableName() string {
	return "sales_items"
}

// ToDomain converts SalesItemModel to a pure domain SalesItem entity.
func (m *SalesItemModel) ToDomain() *domain.SalesItem {
	return &domain.SalesItem{
		ID:             m.ID,
		SalesID:        m.SalesID,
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

// FromSalesItemDomain converts a domain SalesItem entity to SalesItemModel.
func FromSalesItemDomain(item *domain.SalesItem) *SalesItemModel {
	return &SalesItemModel{
		ID:             item.ID,
		SalesID:        item.SalesID,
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

// SalesPaymentModel is the GORM persistence model for the sales_payments table.
type SalesPaymentModel struct {
	ID              string    `gorm:"column:id;type:uuid;primaryKey"`
	PaymentNumber   string    `gorm:"column:payment_number;type:varchar(60);not null"`
	SalesID         string    `gorm:"column:sales_id;type:uuid;not null"`
	PaymentDate     time.Time `gorm:"column:payment_date;type:date;not null"`
	Amount          int64     `gorm:"column:amount;not null"`
	Currency        string    `gorm:"column:currency;type:varchar(3);not null"`
	PaymentMethod   string    `gorm:"column:payment_method;type:varchar(20);not null"`
	ReferenceNumber *string   `gorm:"column:reference_number;type:varchar(100)"`
	Notes           *string   `gorm:"column:notes;type:text"`
	CreatedBy       string    `gorm:"column:created_by;type:uuid;not null"`
	CreatedAt       time.Time `gorm:"column:created_at;not null"`
}

// TableName returns the PostgreSQL table name for SalesPaymentModel.
func (SalesPaymentModel) TableName() string {
	return "sales_payments"
}

// ToDomain converts SalesPaymentModel to a pure domain SalesPayment entity.
func (m *SalesPaymentModel) ToDomain() *domain.SalesPayment {
	return &domain.SalesPayment{
		ID:              m.ID,
		PaymentNumber:   m.PaymentNumber,
		SalesID:         m.SalesID,
		PaymentDate:     m.PaymentDate,
		Amount:          money.MustNew(m.Amount, m.Currency),
		PaymentMethod:   domain.PaymentMethod(m.PaymentMethod),
		ReferenceNumber: m.ReferenceNumber,
		Notes:           m.Notes,
		CreatedBy:       m.CreatedBy,
		CreatedAt:       m.CreatedAt,
	}
}

// FromSalesPaymentDomain converts a domain SalesPayment entity to SalesPaymentModel.
func FromSalesPaymentDomain(p *domain.SalesPayment) *SalesPaymentModel {
	return &SalesPaymentModel{
		ID:              p.ID,
		PaymentNumber:   p.PaymentNumber,
		SalesID:         p.SalesID,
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
