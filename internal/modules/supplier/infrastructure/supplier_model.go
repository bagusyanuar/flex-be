package infrastructure

import (
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/internal/modules/supplier/domain"
)

// SupplierModel represents the GORM persistence model for the suppliers table.
type SupplierModel struct {
	ID        string         `gorm:"column:id;type:uuid;primaryKey"`
	Name      string         `gorm:"column:name;type:varchar(150);not null"`
	Phone     *string        `gorm:"column:phone;type:varchar(30)"`
	Address   *string        `gorm:"column:address;type:text"`
	Status    string         `gorm:"column:status;type:varchar(20);not null;default:ACTIVE"`
	CreatedAt time.Time      `gorm:"column:created_at;type:timestamptz;not null"`
	UpdatedAt time.Time      `gorm:"column:updated_at;type:timestamptz;not null"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz;index"`
}

// TableName returns the database table name.
func (SupplierModel) TableName() string {
	return "suppliers"
}

// ToDomain converts a SupplierModel into a pure domain.Supplier entity.
func (m *SupplierModel) ToDomain() *domain.Supplier {
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}

	return &domain.Supplier{
		ID:        m.ID,
		Name:      m.Name,
		Phone:     m.Phone,
		Address:   m.Address,
		Status:    domain.Status(m.Status),
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
		DeletedAt: deletedAt,
	}
}

// FromDomain converts a pure domain.Supplier entity into a GORM SupplierModel.
func FromDomain(s *domain.Supplier) *SupplierModel {
	var deletedAt gorm.DeletedAt
	if s.DeletedAt != nil {
		deletedAt = gorm.DeletedAt{Time: *s.DeletedAt, Valid: true}
	}

	return &SupplierModel{
		ID:        s.ID,
		Name:      s.Name,
		Phone:     s.Phone,
		Address:   s.Address,
		Status:    string(s.Status),
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
		DeletedAt: deletedAt,
	}
}
