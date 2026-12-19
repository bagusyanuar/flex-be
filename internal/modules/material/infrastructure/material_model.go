package infrastructure

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/internal/modules/material/domain"
	"github.com/bagusyanuar/flex-be/pkg/money"
)

// MaterialModel represents the GORM persistence model for the materials table.
type MaterialModel struct {
	ID            string           `gorm:"column:id;type:uuid;primaryKey"`
	ProductID     string           `gorm:"column:product_id;type:uuid;not null;index"`
	SKU           string           `gorm:"column:sku;type:varchar(80);not null"`
	VariantName   string           `gorm:"column:variant_name;type:varchar(200);not null"`
	BaseUoMID     string           `gorm:"column:base_uom_id;type:uuid;not null;index"`
	BaseSellPrice int64            `gorm:"column:base_sell_price;type:bigint;not null;default:0"`
	Currency      string           `gorm:"column:currency;type:varchar(3);not null;default:IDR"`
	MinStock      decimal.Decimal  `gorm:"column:min_stock;type:numeric(14,4);not null;default:0"`
	WidthCM       *decimal.Decimal `gorm:"column:width_cm;type:numeric(10,2)"`
	LengthM       *decimal.Decimal `gorm:"column:length_m;type:numeric(10,2)"`
	HeightCM      *decimal.Decimal `gorm:"column:height_cm;type:numeric(10,2)"`
	ThicknessMM   *decimal.Decimal `gorm:"column:thickness_mm;type:numeric(10,2)"`
	GSM           *int             `gorm:"column:gsm;type:integer"`
	Finish        *string          `gorm:"column:finish;type:varchar(50)"`
	VolumeML      *int             `gorm:"column:volume_ml;type:integer"`
	WeightGR      *int             `gorm:"column:weight_gr;type:integer"`
	Color         *string          `gorm:"column:color;type:varchar(50)"`
	InkType       *string          `gorm:"column:ink_type;type:varchar(50)"`
	PrintheadType *string          `gorm:"column:printhead_type;type:varchar(50)"`
	Status        string           `gorm:"column:status;type:varchar(20);not null;default:ACTIVE"`
	CreatedAt     time.Time        `gorm:"column:created_at;type:timestamptz;not null"`
	UpdatedAt     time.Time        `gorm:"column:updated_at;type:timestamptz;not null"`
	DeletedAt     gorm.DeletedAt   `gorm:"column:deleted_at;type:timestamptz;index"`
}

// TableName returns the database table name.
func (MaterialModel) TableName() string {
	return "materials"
}

// ToDomain converts a MaterialModel into a pure domain.Material entity.
func (m *MaterialModel) ToDomain() *domain.Material {
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}

	return &domain.Material{
		ID:            m.ID,
		ProductID:     m.ProductID,
		SKU:           m.SKU,
		VariantName:   m.VariantName,
		BaseUoMID:     m.BaseUoMID,
		BaseSellPrice: money.MustNew(m.BaseSellPrice, m.Currency),
		MinStock:      m.MinStock,
		Specs: domain.MaterialSpecs{
			WidthCM:       m.WidthCM,
			LengthM:       m.LengthM,
			HeightCM:      m.HeightCM,
			ThicknessMM:   m.ThicknessMM,
			GSM:           m.GSM,
			Finish:        m.Finish,
			VolumeML:      m.VolumeML,
			WeightGR:      m.WeightGR,
			Color:         m.Color,
			InkType:       m.InkType,
			PrintheadType: m.PrintheadType,
		},
		Status:    domain.Status(m.Status),
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
		DeletedAt: deletedAt,
	}
}

// MaterialModelFromDomain converts a pure domain.Material entity into a GORM MaterialModel.
func MaterialModelFromDomain(m *domain.Material) *MaterialModel {
	var deletedAt gorm.DeletedAt
	if m.DeletedAt != nil {
		deletedAt = gorm.DeletedAt{Time: *m.DeletedAt, Valid: true}
	}

	currency := m.BaseSellPrice.Currency()
	if currency == "" {
		currency = "IDR"
	}

	return &MaterialModel{
		ID:            m.ID,
		ProductID:     m.ProductID,
		SKU:           m.SKU,
		VariantName:   m.VariantName,
		BaseUoMID:     m.BaseUoMID,
		BaseSellPrice: m.BaseSellPrice.Amount(),
		Currency:      currency,
		MinStock:      m.MinStock,
		WidthCM:       m.Specs.WidthCM,
		LengthM:       m.Specs.LengthM,
		HeightCM:      m.Specs.HeightCM,
		ThicknessMM:   m.Specs.ThicknessMM,
		GSM:           m.Specs.GSM,
		Finish:        m.Specs.Finish,
		VolumeML:      m.Specs.VolumeML,
		WeightGR:      m.Specs.WeightGR,
		Color:         m.Specs.Color,
		InkType:       m.Specs.InkType,
		PrintheadType: m.Specs.PrintheadType,
		Status:        string(m.Status),
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt,
		DeletedAt:     deletedAt,
	}
}

// MaterialUoMConversionModel represents the GORM persistence model for material_uom_conversions.
type MaterialUoMConversionModel struct {
	ID                string          `gorm:"column:id;type:uuid;primaryKey"`
	MaterialID        string          `gorm:"column:material_id;type:uuid;not null;index"`
	UoMID             string          `gorm:"column:uom_id;type:uuid;not null;index"`
	ConversionFactor  decimal.Decimal `gorm:"column:conversion_factor;type:numeric(14,4);not null"`
	SellPrice         *int64          `gorm:"column:sell_price;type:bigint"`
	Currency          string          `gorm:"column:currency;type:varchar(3);not null;default:IDR"`
	IsDefaultPurchase bool            `gorm:"column:is_default_purchase;type:boolean;not null;default:false"`
	IsDefaultSales    bool            `gorm:"column:is_default_sales;type:boolean;not null;default:false"`
	CreatedAt         time.Time       `gorm:"column:created_at;type:timestamptz;not null"`
	UpdatedAt         time.Time       `gorm:"column:updated_at;type:timestamptz;not null"`
	DeletedAt         gorm.DeletedAt  `gorm:"column:deleted_at;type:timestamptz;index"`
}

// TableName returns the database table name.
func (MaterialUoMConversionModel) TableName() string {
	return "material_uom_conversions"
}

// ToDomain converts a MaterialUoMConversionModel into a pure domain.MaterialUoMConversion entity.
func (m *MaterialUoMConversionModel) ToDomain() *domain.MaterialUoMConversion {
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}

	var sp *money.Money
	if m.SellPrice != nil {
		p := money.MustNew(*m.SellPrice, m.Currency)
		sp = &p
	}

	return &domain.MaterialUoMConversion{
		ID:                m.ID,
		MaterialID:        m.MaterialID,
		UoMID:             m.UoMID,
		ConversionFactor:  m.ConversionFactor,
		SellPrice:         sp,
		IsDefaultPurchase: m.IsDefaultPurchase,
		IsDefaultSales:    m.IsDefaultSales,
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
		DeletedAt:         deletedAt,
	}
}

// ConversionModelFromDomain converts a domain.MaterialUoMConversion into a GORM model.
func ConversionModelFromDomain(c *domain.MaterialUoMConversion) *MaterialUoMConversionModel {
	var deletedAt gorm.DeletedAt
	if c.DeletedAt != nil {
		deletedAt = gorm.DeletedAt{Time: *c.DeletedAt, Valid: true}
	}

	var sp *int64
	currency := "IDR"
	if c.SellPrice != nil {
		amt := c.SellPrice.Amount()
		sp = &amt
		if c.SellPrice.Currency() != "" {
			currency = c.SellPrice.Currency()
		}
	}

	return &MaterialUoMConversionModel{
		ID:                c.ID,
		MaterialID:        c.MaterialID,
		UoMID:             c.UoMID,
		ConversionFactor:  c.ConversionFactor,
		SellPrice:         sp,
		Currency:          currency,
		IsDefaultPurchase: c.IsDefaultPurchase,
		IsDefaultSales:    c.IsDefaultSales,
		CreatedAt:         c.CreatedAt,
		UpdatedAt:         c.UpdatedAt,
		DeletedAt:         deletedAt,
	}
}
