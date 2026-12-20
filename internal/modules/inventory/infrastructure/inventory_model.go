package infrastructure

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/bagusyanuar/flex-be/internal/modules/inventory/domain"
)

// StockModel is the GORM persistence model for the stocks table.
type StockModel struct {
	ID         string          `gorm:"column:id;type:uuid;primaryKey"`
	MaterialID string          `gorm:"column:material_id;type:uuid;not null;uniqueIndex"`
	QtyOnHand  decimal.Decimal `gorm:"column:qty_on_hand;type:numeric(14,4);not null"`
	CreatedAt  time.Time       `gorm:"column:created_at;not null"`
	UpdatedAt  time.Time       `gorm:"column:updated_at;not null"`
}

// TableName returns the PostgreSQL table name for StockModel.
func (StockModel) TableName() string {
	return "stocks"
}

// ToDomain converts a StockModel to a pure domain Stock entity.
func (m *StockModel) ToDomain() *domain.Stock {
	return &domain.Stock{
		ID:         m.ID,
		MaterialID: m.MaterialID,
		QtyOnHand:  m.QtyOnHand,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
	}
}

// FromStockDomain converts a domain Stock entity to a StockModel.
func FromStockDomain(s *domain.Stock) *StockModel {
	return &StockModel{
		ID:         s.ID,
		MaterialID: s.MaterialID,
		QtyOnHand:  s.QtyOnHand,
		CreatedAt:  s.CreatedAt,
		UpdatedAt:  s.UpdatedAt,
	}
}

// StockLedgerModel is the GORM persistence model for the immutable stock_ledgers table.
type StockLedgerModel struct {
	ID               string          `gorm:"column:id;type:uuid;primaryKey"`
	MaterialID       string          `gorm:"column:material_id;type:uuid;not null"`
	MovementType     string          `gorm:"column:movement_type;type:varchar(30);not null"`
	ReferenceType    string          `gorm:"column:reference_type;type:varchar(30);not null"`
	ReferenceID      string          `gorm:"column:reference_id;type:uuid;not null"`
	ReferenceNumber  string          `gorm:"column:reference_number;type:varchar(60);not null"`
	UoMID            string          `gorm:"column:uom_id;type:uuid;not null"`
	QtyInput         decimal.Decimal `gorm:"column:qty_input;type:numeric(14,4);not null"`
	ConversionFactor decimal.Decimal `gorm:"column:conversion_factor;type:numeric(14,4);not null"`
	BaseUoMID        string          `gorm:"column:base_uom_id;type:uuid;not null"`
	QtyChange        decimal.Decimal `gorm:"column:qty_change;type:numeric(14,4);not null"`
	BalanceBefore    decimal.Decimal `gorm:"column:balance_before;type:numeric(14,4);not null"`
	BalanceAfter     decimal.Decimal `gorm:"column:balance_after;type:numeric(14,4);not null"`
	Notes            *string         `gorm:"column:notes;type:text"`
	CreatedBy        string          `gorm:"column:created_by;type:uuid;not null"`
	CreatedAt        time.Time       `gorm:"column:created_at;not null"`
}

// TableName returns the PostgreSQL table name for StockLedgerModel.
func (StockLedgerModel) TableName() string {
	return "stock_ledgers"
}

// ToDomain converts a StockLedgerModel to a pure domain StockLedger entity.
func (m *StockLedgerModel) ToDomain() *domain.StockLedger {
	return &domain.StockLedger{
		ID:               m.ID,
		MaterialID:       m.MaterialID,
		MovementType:     domain.MovementType(m.MovementType),
		ReferenceType:    domain.ReferenceType(m.ReferenceType),
		ReferenceID:      m.ReferenceID,
		ReferenceNumber:  m.ReferenceNumber,
		UoMID:            m.UoMID,
		QtyInput:         m.QtyInput,
		ConversionFactor: m.ConversionFactor,
		BaseUoMID:        m.BaseUoMID,
		QtyChange:        m.QtyChange,
		BalanceBefore:    m.BalanceBefore,
		BalanceAfter:     m.BalanceAfter,
		Notes:            m.Notes,
		CreatedBy:        m.CreatedBy,
		CreatedAt:        m.CreatedAt,
	}
}

// FromStockLedgerDomain converts a domain StockLedger entity to a StockLedgerModel.
func FromStockLedgerDomain(l *domain.StockLedger) *StockLedgerModel {
	return &StockLedgerModel{
		ID:               l.ID,
		MaterialID:       l.MaterialID,
		MovementType:     string(l.MovementType),
		ReferenceType:    string(l.ReferenceType),
		ReferenceID:      l.ReferenceID,
		ReferenceNumber:  l.ReferenceNumber,
		UoMID:            l.UoMID,
		QtyInput:         l.QtyInput,
		ConversionFactor: l.ConversionFactor,
		BaseUoMID:        l.BaseUoMID,
		QtyChange:        l.QtyChange,
		BalanceBefore:    l.BalanceBefore,
		BalanceAfter:     l.BalanceAfter,
		Notes:            l.Notes,
		CreatedBy:        l.CreatedBy,
		CreatedAt:        l.CreatedAt,
	}
}

// StockAdjustmentModel is the GORM persistence model for the stock_adjustments table.
type StockAdjustmentModel struct {
	ID               string          `gorm:"column:id;type:uuid;primaryKey"`
	AdjustmentNumber string          `gorm:"column:adjustment_number;type:varchar(60);not null"`
	MaterialID       string          `gorm:"column:material_id;type:uuid;not null"`
	Direction        string          `gorm:"column:direction;type:varchar(10);not null"`
	UoMID            string          `gorm:"column:uom_id;type:uuid;not null"`
	QtyInput         decimal.Decimal `gorm:"column:qty_input;type:numeric(14,4);not null"`
	Reason           string          `gorm:"column:reason;type:varchar(30);not null"`
	Notes            *string         `gorm:"column:notes;type:text"`
	Status           string          `gorm:"column:status;type:varchar(20);not null"`
	CreatedBy        string          `gorm:"column:created_by;type:uuid;not null"`
	ApprovedBy       *string         `gorm:"column:approved_by;type:uuid"`
	ApprovedAt       *time.Time      `gorm:"column:approved_at"`
	RejectionReason  *string         `gorm:"column:rejection_reason;type:text"`
	CreatedAt        time.Time       `gorm:"column:created_at;not null"`
	UpdatedAt        time.Time       `gorm:"column:updated_at;not null"`
}

// TableName returns the PostgreSQL table name for StockAdjustmentModel.
func (StockAdjustmentModel) TableName() string {
	return "stock_adjustments"
}

// ToDomain converts a StockAdjustmentModel to a pure domain StockAdjustment entity.
func (m *StockAdjustmentModel) ToDomain() *domain.StockAdjustment {
	return &domain.StockAdjustment{
		ID:               m.ID,
		AdjustmentNumber: m.AdjustmentNumber,
		MaterialID:       m.MaterialID,
		Direction:        domain.AdjustmentDirection(m.Direction),
		UoMID:            m.UoMID,
		QtyInput:         m.QtyInput,
		Reason:           domain.AdjustmentReason(m.Reason),
		Notes:            m.Notes,
		Status:           domain.AdjustmentStatus(m.Status),
		CreatedBy:        m.CreatedBy,
		ApprovedBy:       m.ApprovedBy,
		ApprovedAt:       m.ApprovedAt,
		RejectionReason:  m.RejectionReason,
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
	}
}

// FromStockAdjustmentDomain converts a domain StockAdjustment entity to a StockAdjustmentModel.
func FromStockAdjustmentDomain(a *domain.StockAdjustment) *StockAdjustmentModel {
	return &StockAdjustmentModel{
		ID:               a.ID,
		AdjustmentNumber: a.AdjustmentNumber,
		MaterialID:       a.MaterialID,
		Direction:        string(a.Direction),
		UoMID:            a.UoMID,
		QtyInput:         a.QtyInput,
		Reason:           string(a.Reason),
		Notes:            a.Notes,
		Status:           string(a.Status),
		CreatedBy:        a.CreatedBy,
		ApprovedBy:       a.ApprovedBy,
		ApprovedAt:       a.ApprovedAt,
		RejectionReason:  a.RejectionReason,
		CreatedAt:        a.CreatedAt,
		UpdatedAt:        a.UpdatedAt,
	}
}

// StockOpnameModel is the GORM persistence model for the stock_opnames table.
type StockOpnameModel struct {
	ID              string     `gorm:"column:id;type:uuid;primaryKey"`
	OpnameNumber    string     `gorm:"column:opname_number;type:varchar(60);not null"`
	OpnameDate      time.Time  `gorm:"column:opname_date;type:date;not null"`
	Notes           *string    `gorm:"column:notes;type:text"`
	Status          string     `gorm:"column:status;type:varchar(20);not null"`
	CreatedBy       string     `gorm:"column:created_by;type:uuid;not null"`
	SubmittedBy     *string    `gorm:"column:submitted_by;type:uuid"`
	SubmittedAt     *time.Time `gorm:"column:submitted_at"`
	ApprovedBy      *string    `gorm:"column:approved_by;type:uuid"`
	ApprovedAt      *time.Time `gorm:"column:approved_at"`
	RejectionReason *string    `gorm:"column:rejection_reason;type:text"`
	CreatedAt       time.Time  `gorm:"column:created_at;not null"`
	UpdatedAt       time.Time  `gorm:"column:updated_at;not null"`
}

// TableName returns the PostgreSQL table name for StockOpnameModel.
func (StockOpnameModel) TableName() string {
	return "stock_opnames"
}

// ToDomain converts a StockOpnameModel to a pure domain StockOpname entity.
func (m *StockOpnameModel) ToDomain() *domain.StockOpname {
	return &domain.StockOpname{
		ID:              m.ID,
		OpnameNumber:    m.OpnameNumber,
		OpnameDate:      m.OpnameDate,
		Notes:           m.Notes,
		Status:          domain.OpnameStatus(m.Status),
		CreatedBy:       m.CreatedBy,
		SubmittedBy:     m.SubmittedBy,
		SubmittedAt:     m.SubmittedAt,
		ApprovedBy:      m.ApprovedBy,
		ApprovedAt:      m.ApprovedAt,
		RejectionReason: m.RejectionReason,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}
}

// FromStockOpnameDomain converts a domain StockOpname entity to a StockOpnameModel.
func FromStockOpnameDomain(o *domain.StockOpname) *StockOpnameModel {
	return &StockOpnameModel{
		ID:              o.ID,
		OpnameNumber:    o.OpnameNumber,
		OpnameDate:      o.OpnameDate,
		Notes:           o.Notes,
		Status:          string(o.Status),
		CreatedBy:       o.CreatedBy,
		SubmittedBy:     o.SubmittedBy,
		SubmittedAt:     o.SubmittedAt,
		ApprovedBy:      o.ApprovedBy,
		ApprovedAt:      o.ApprovedAt,
		RejectionReason: o.RejectionReason,
		CreatedAt:       o.CreatedAt,
		UpdatedAt:       o.UpdatedAt,
	}
}

// StockOpnameItemModel is the GORM persistence model for the stock_opname_items table.
type StockOpnameItemModel struct {
	ID          string          `gorm:"column:id;type:uuid;primaryKey"`
	OpnameID    string          `gorm:"column:opname_id;type:uuid;not null"`
	MaterialID  string          `gorm:"column:material_id;type:uuid;not null"`
	SystemQty   decimal.Decimal `gorm:"column:system_qty;type:numeric(14,4);not null"`
	PhysicalQty decimal.Decimal `gorm:"column:physical_qty;type:numeric(14,4);not null"`
	DiffQty     decimal.Decimal `gorm:"column:diff_qty;type:numeric(14,4);not null"`
	Notes       *string         `gorm:"column:notes;type:text"`
	CreatedAt   time.Time       `gorm:"column:created_at;not null"`
	UpdatedAt   time.Time       `gorm:"column:updated_at;not null"`
}

// TableName returns the PostgreSQL table name for StockOpnameItemModel.
func (StockOpnameItemModel) TableName() string {
	return "stock_opname_items"
}

// ToDomain converts a StockOpnameItemModel to a pure domain StockOpnameItem entity.
func (m *StockOpnameItemModel) ToDomain() *domain.StockOpnameItem {
	return &domain.StockOpnameItem{
		ID:          m.ID,
		OpnameID:    m.OpnameID,
		MaterialID:  m.MaterialID,
		SystemQty:   m.SystemQty,
		PhysicalQty: m.PhysicalQty,
		DiffQty:     m.DiffQty,
		Notes:       m.Notes,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

// FromStockOpnameItemDomain converts a domain StockOpnameItem entity to a StockOpnameItemModel.
func FromStockOpnameItemDomain(item *domain.StockOpnameItem) *StockOpnameItemModel {
	return &StockOpnameItemModel{
		ID:          item.ID,
		OpnameID:    item.OpnameID,
		MaterialID:  item.MaterialID,
		SystemQty:   item.SystemQty,
		PhysicalQty: item.PhysicalQty,
		DiffQty:     item.DiffQty,
		Notes:       item.Notes,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}
