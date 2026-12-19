package infrastructure

import (
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/internal/modules/material/domain"
)

// CategoryModel represents the GORM persistence model for the categories table.
type CategoryModel struct {
	ID          string         `gorm:"column:id;type:uuid;primaryKey"`
	ParentID    *string        `gorm:"column:parent_id;type:uuid;index"`
	Code        string         `gorm:"column:code;type:varchar(50);not null"`
	Name        string         `gorm:"column:name;type:varchar(150);not null"`
	Description *string        `gorm:"column:description;type:text"`
	Status      string         `gorm:"column:status;type:varchar(20);not null;default:ACTIVE"`
	CreatedAt   time.Time      `gorm:"column:created_at;type:timestamptz;not null"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;type:timestamptz;not null"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz;index"`
}

// TableName returns the database table name.
func (CategoryModel) TableName() string {
	return "categories"
}

// ToDomain converts a CategoryModel into a pure domain.Category entity.
func (m *CategoryModel) ToDomain() *domain.Category {
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}

	return &domain.Category{
		ID:          m.ID,
		ParentID:    m.ParentID,
		Code:        m.Code,
		Name:        m.Name,
		Description: m.Description,
		Status:      domain.Status(m.Status),
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
		DeletedAt:   deletedAt,
	}
}

// CategoryModelFromDomain converts a pure domain.Category entity into a GORM CategoryModel.
func CategoryModelFromDomain(c *domain.Category) *CategoryModel {
	var deletedAt gorm.DeletedAt
	if c.DeletedAt != nil {
		deletedAt = gorm.DeletedAt{Time: *c.DeletedAt, Valid: true}
	}

	return &CategoryModel{
		ID:          c.ID,
		ParentID:    c.ParentID,
		Code:        c.Code,
		Name:        c.Name,
		Description: c.Description,
		Status:      string(c.Status),
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
		DeletedAt:   deletedAt,
	}
}
