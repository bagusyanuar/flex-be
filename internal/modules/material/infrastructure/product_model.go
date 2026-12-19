package infrastructure

import (
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/internal/modules/material/domain"
)

// ProductModel represents the GORM persistence model for the products table.
type ProductModel struct {
	ID           string         `gorm:"column:id;type:uuid;primaryKey"`
	Code         *string        `gorm:"column:code;type:varchar(50)"`
	Name         string         `gorm:"column:name;type:varchar(200);not null"`
	CategoryID   string         `gorm:"column:category_id;type:uuid;not null;index"`
	BrandID      *string        `gorm:"column:brand_id;type:uuid;index"`
	MaterialType string         `gorm:"column:material_type;type:varchar(30);not null;index"`
	Description  *string        `gorm:"column:description;type:text"`
	Status       string         `gorm:"column:status;type:varchar(20);not null;default:ACTIVE"`
	CreatedAt    time.Time      `gorm:"column:created_at;type:timestamptz;not null"`
	UpdatedAt    time.Time      `gorm:"column:updated_at;type:timestamptz;not null"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz;index"`
}

// TableName returns the database table name.
func (ProductModel) TableName() string {
	return "products"
}

// ToDomain converts a ProductModel into a pure domain.Product entity.
func (m *ProductModel) ToDomain() *domain.Product {
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}

	return &domain.Product{
		ID:           m.ID,
		Code:         m.Code,
		Name:         m.Name,
		CategoryID:   m.CategoryID,
		BrandID:      m.BrandID,
		MaterialType: domain.MaterialType(m.MaterialType),
		Description:  m.Description,
		Status:       domain.Status(m.Status),
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
		DeletedAt:    deletedAt,
	}
}

// ProductModelFromDomain converts a pure domain.Product entity into a GORM ProductModel.
func ProductModelFromDomain(p *domain.Product) *ProductModel {
	var deletedAt gorm.DeletedAt
	if p.DeletedAt != nil {
		deletedAt = gorm.DeletedAt{Time: *p.DeletedAt, Valid: true}
	}

	return &ProductModel{
		ID:           p.ID,
		Code:         p.Code,
		Name:         p.Name,
		CategoryID:   p.CategoryID,
		BrandID:      p.BrandID,
		MaterialType: string(p.MaterialType),
		Description:  p.Description,
		Status:       string(p.Status),
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
		DeletedAt:    deletedAt,
	}
}
