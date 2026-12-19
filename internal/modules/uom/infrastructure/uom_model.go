package infrastructure

import (
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/internal/modules/uom/domain"
)

// UoMModel represents the GORM persistence model for the uoms table.
type UoMModel struct {
	ID           string         `gorm:"column:id;type:uuid;primaryKey"`
	Code         string         `gorm:"column:code;type:varchar(30);not null"`
	Name         string         `gorm:"column:name;type:varchar(100);not null"`
	Description  *string        `gorm:"column:description;type:text"`
	AllowDecimal bool           `gorm:"column:allow_decimal;type:boolean;not null;default:false"`
	Status       string         `gorm:"column:status;type:varchar(20);not null;default:ACTIVE"`
	CreatedAt    time.Time      `gorm:"column:created_at;type:timestamptz;not null"`
	UpdatedAt    time.Time      `gorm:"column:updated_at;type:timestamptz;not null"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz;index"`
}

// TableName returns the database table name.
func (UoMModel) TableName() string {
	return "uoms"
}

// ToDomain converts a UoMModel into a pure domain.UoM entity.
func (m *UoMModel) ToDomain() *domain.UoM {
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}

	return &domain.UoM{
		ID:           m.ID,
		Code:         m.Code,
		Name:         m.Name,
		Description:  m.Description,
		AllowDecimal: m.AllowDecimal,
		Status:       domain.Status(m.Status),
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
		DeletedAt:    deletedAt,
	}
}

// FromDomain converts a pure domain.UoM entity into a GORM UoMModel.
func FromDomain(u *domain.UoM) *UoMModel {
	var deletedAt gorm.DeletedAt
	if u.DeletedAt != nil {
		deletedAt = gorm.DeletedAt{Time: *u.DeletedAt, Valid: true}
	}

	return &UoMModel{
		ID:           u.ID,
		Code:         u.Code,
		Name:         u.Name,
		Description:  u.Description,
		AllowDecimal: u.AllowDecimal,
		Status:       string(u.Status),
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
		DeletedAt:    deletedAt,
	}
}
