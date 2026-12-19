package infrastructure

import (
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/internal/modules/customer/domain"
)

// CustomerModel represents the GORM persistence model for the customers table.
type CustomerModel struct {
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
func (CustomerModel) TableName() string {
	return "customers"
}

// ToDomain converts a CustomerModel into a pure domain.Customer entity.
func (m *CustomerModel) ToDomain() *domain.Customer {
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}

	return &domain.Customer{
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

// FromDomain converts a pure domain.Customer entity into a GORM CustomerModel.
func FromDomain(c *domain.Customer) *CustomerModel {
	var deletedAt gorm.DeletedAt
	if c.DeletedAt != nil {
		deletedAt = gorm.DeletedAt{Time: *c.DeletedAt, Valid: true}
	}

	return &CustomerModel{
		ID:        c.ID,
		Name:      c.Name,
		Phone:     c.Phone,
		Address:   c.Address,
		Status:    string(c.Status),
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
		DeletedAt: deletedAt,
	}
}
