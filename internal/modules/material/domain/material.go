package domain

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/bagusyanuar/flex-be/pkg/money"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// MaterialSpecs holds explicit, type-safe technical attributes for a material variant.
type MaterialSpecs struct {
	WidthCM       *decimal.Decimal
	LengthM       *decimal.Decimal
	HeightCM      *decimal.Decimal
	ThicknessMM   *decimal.Decimal
	GSM           *int
	Finish        *string
	VolumeML      *int
	WeightGR      *int
	Color         *string
	InkType       *string
	PrintheadType *string
}

// Material represents Layer 2 of the catalog: a physical SKU variant tracked in inventory.
type Material struct {
	ID            string
	ProductID     string
	SKU           string
	VariantName   string
	BaseUoMID     string
	BaseSellPrice money.Money
	MinStock      decimal.Decimal
	Specs         MaterialSpecs
	Status        Status
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     *time.Time
}

// NewMaterial creates a new active Material SKU entity with a generated UUID v4 and normalized SKU.
func NewMaterial(productID, sku, variantName, baseUoMID string, baseSellPrice money.Money, minStock decimal.Decimal, specs MaterialSpecs) *Material {
	now := time.Now()
	return &Material{
		ID:            uuid.NewString(),
		ProductID:     strings.TrimSpace(productID),
		SKU:           NormalizeCode(sku),
		VariantName:   strings.TrimSpace(variantName),
		BaseUoMID:     strings.TrimSpace(baseUoMID),
		BaseSellPrice: baseSellPrice,
		MinStock:      minStock,
		Specs:         normalizeSpecs(specs),
		Status:        StatusActive,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

func normalizeSpecs(s MaterialSpecs) MaterialSpecs {
	s.Finish = trimUpperOptional(s.Finish)
	s.Color = trimUpperOptional(s.Color)
	s.InkType = trimUpperOptional(s.InkType)
	s.PrintheadType = trimUpperOptional(s.PrintheadType)
	return s
}

func trimUpperOptional(s *string) *string {
	t := trimOptional(s)
	if t == nil {
		return nil
	}
	u := strings.ToUpper(*t)
	return &u
}

// MaterialUoMConversion defines a single-direction conversion from an alternative UoM to base_uom_id.
type MaterialUoMConversion struct {
	ID                string
	MaterialID        string
	UoMID             string
	ConversionFactor  decimal.Decimal
	SellPrice         *money.Money
	IsDefaultPurchase bool
	IsDefaultSales    bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
}

// NewMaterialUoMConversion constructs a new MaterialUoMConversion entity.
func NewMaterialUoMConversion(materialID, uomID string, factor decimal.Decimal, sellPrice *money.Money, isDefaultPurchase, isDefaultSales bool) *MaterialUoMConversion {
	now := time.Now()
	return &MaterialUoMConversion{
		ID:                uuid.NewString(),
		MaterialID:        materialID,
		UoMID:             uomID,
		ConversionFactor:  factor,
		SellPrice:         sellPrice,
		IsDefaultPurchase: isDefaultPurchase,
		IsDefaultSales:    isDefaultSales,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
}

// MaterialFilter defines filter criteria for listing material SKU variants.
type MaterialFilter struct {
	Search       string
	ProductID    *string
	CategoryID   *string
	BrandID      *string
	MaterialType *MaterialType
	Status       *Status
}

// MaterialLookupFilter defines filter criteria for material lookup queries.
type MaterialLookupFilter struct {
	Search       string
	MaterialType *MaterialType
}

// MaterialTransactionChecker checks whether a material already has stock or transaction history.
// Implemented by inventory/purchase/sales modules to protect base_uom_id and deletion.
type MaterialTransactionChecker interface {
	HasMaterialTransactions(ctx context.Context, materialID string) (bool, error)
}

// MaterialRepository defines persistence operations for the Material entity.
type MaterialRepository interface {
	GetByID(ctx context.Context, id string) (*Material, error)
	GetByIDs(ctx context.Context, ids []string) ([]*Material, error)
	GetBySKU(ctx context.Context, sku string) (*Material, error)
	GetByProductID(ctx context.Context, productID string) ([]*Material, error)
	HasByProductID(ctx context.Context, productID string) (bool, error)
	List(ctx context.Context, filter MaterialFilter, params response.PaginationParams) ([]*Material, int64, error)
	SearchIDs(ctx context.Context, filter MaterialFilter) ([]string, error)
	GetLookup(ctx context.Context, filter MaterialLookupFilter, params response.PaginationParams) ([]*Material, int64, error)
	Create(ctx context.Context, material *Material) error
	Update(ctx context.Context, material *Material) error
	Delete(ctx context.Context, id string) error
}

// MaterialConversionRepository defines persistence operations for material UoM conversions.
type MaterialConversionRepository interface {
	GetByMaterialID(ctx context.Context, materialID string) ([]*MaterialUoMConversion, error)
	GetByMaterialIDs(ctx context.Context, materialIDs []string) ([]*MaterialUoMConversion, error)
	ReplaceForMaterial(ctx context.Context, materialID string, conversions []*MaterialUoMConversion) error
	IsUoMInUse(ctx context.Context, uomID string) (bool, error)
}
