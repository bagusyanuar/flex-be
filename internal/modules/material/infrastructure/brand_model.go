package infrastructure

import (
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/internal/modules/material/domain"
)

// BrandModel represents the GORM persistence model for the brands table.
type BrandModel struct {
	ID          string         `gorm:"column:id;type:uuid;primaryKey"`
	Code        string         `gorm:"column:code;type:varchar(50);not null"`
	Name        string         `gorm:"column:name;type:varchar(150);not null"`
	Description *string        `gorm:"column:description;type:text"`
	Status      string         `gorm:"column:status;type:varchar(20);not null;default:ACTIVE"`
	CreatedAt   time.Time      `gorm:"column:created_at;type:timestamptz;not null"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;type:timestamptz;not null"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz;index"`
}

// TableName returns the database table name.
func (BrandModel) TableName() string {
	return "brands"
}

// ToDomain converts a BrandModel into a pure domain.Brand entity.
func (m *BrandModel) ToDomain() *domain.Brand {
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}

	return &domain.Brand{
		ID:          m.ID,
		Code:        m.Code,
		Name:        m.Name,
		Description: m.Description,
		Status:      domain.Status(m.Status),
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
		DeletedAt:   deletedAt,
	}
}

// BrandModelFromDomain converts a pure domain.Brand entity into a GORM BrandModel.
func BrandModelFromDomain(b *domain.Brand) *BrandModel {
	var deletedAt gorm.DeletedAt
	if b.DeletedAt != nil {
		deletedAt = gorm.DeletedAt{Time: *b.DeletedAt, Valid: true}
	}

	return &BrandModel{
		ID:          b.ID,
		Code:        b.Code,
		Name:        b.Name,
		Description: b.Description,
		Status:      string(b.Status),
		CreatedAt:   b.CreatedAt,
		UpdatedAt:   b.UpdatedAt,
		DeletedAt:   deletedAt,
	}
}
