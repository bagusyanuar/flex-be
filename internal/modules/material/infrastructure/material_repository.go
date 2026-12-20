package infrastructure

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/internal/modules/material/domain"
	"github.com/bagusyanuar/flex-be/pkg/gormscope"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

type materialRepository struct {
	db *gorm.DB
}

// NewMaterialRepository constructs a GORM-backed implementation of domain.MaterialRepository.
func NewMaterialRepository(db *gorm.DB) domain.MaterialRepository {
	return &materialRepository{db: db}
}

func (r *materialRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db).WithContext(ctx)
}

func (r *materialRepository) GetByID(ctx context.Context, id string) (*domain.Material, error) {
	var m MaterialModel
	err := r.getDB(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrMaterialNotFound
		}
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *materialRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.Material, error) {
	if len(ids) == 0 {
		return []*domain.Material{}, nil
	}

	var models []MaterialModel
	err := r.getDB(ctx).Where("id IN ?", ids).Find(&models).Error
	if err != nil {
		return nil, err
	}

	items := make([]*domain.Material, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

func (r *materialRepository) GetBySKU(ctx context.Context, sku string) (*domain.Material, error) {
	var m MaterialModel
	err := r.getDB(ctx).
		Where("UPPER(sku) = ?", domain.NormalizeCode(sku)).
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrMaterialNotFound
		}
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *materialRepository) GetByProductID(ctx context.Context, productID string) ([]*domain.Material, error) {
	var models []MaterialModel
	err := r.getDB(ctx).
		Where("product_id = ?", productID).
		Order("sku ASC").
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	items := make([]*domain.Material, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

func (r *materialRepository) HasByProductID(ctx context.Context, productID string) (bool, error) {
	var count int64
	err := r.getDB(ctx).Model(&MaterialModel{}).Where("product_id = ?", productID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *materialRepository) buildListQuery(ctx context.Context, filter domain.MaterialFilter) *gorm.DB {
	query := r.getDB(ctx).Model(&MaterialModel{}).
		Joins("JOIN products ON products.id = materials.product_id AND products.deleted_at IS NULL")

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("(materials.sku ILIKE ? OR materials.variant_name ILIKE ? OR products.name ILIKE ?)", like, like, like)
	}
	if filter.ProductID != nil {
		query = query.Where("materials.product_id = ?", *filter.ProductID)
	}
	if filter.CategoryID != nil {
		query = query.Where("products.category_id = ?", *filter.CategoryID)
	}
	if filter.BrandID != nil {
		query = query.Where("products.brand_id = ?", *filter.BrandID)
	}
	if filter.MaterialType != nil {
		query = query.Where("products.material_type = ?", string(*filter.MaterialType))
	}
	if filter.Status != nil {
		query = query.Scopes(gormscope.FilterExact("materials.status", filter.Status))
	}
	return query
}

func (r *materialRepository) List(ctx context.Context, filter domain.MaterialFilter, params response.PaginationParams) ([]*domain.Material, int64, error) {
	query := r.buildListQuery(ctx, filter)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []MaterialModel
	err := query.
		Select("materials.*").
		Order("materials.created_at DESC").
		Scopes(params.Paginate()).
		Find(&models).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]*domain.Material, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, total, nil
}

func (r *materialRepository) SearchIDs(ctx context.Context, filter domain.MaterialFilter) ([]string, error) {
	var ids []string
	err := r.buildListQuery(ctx, filter).
		Pluck("materials.id", &ids).Error
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *materialRepository) GetLookup(ctx context.Context, filter domain.MaterialLookupFilter, params response.PaginationParams) ([]*domain.Material, int64, error) {
	query := r.getDB(ctx).Model(&MaterialModel{}).
		Joins("JOIN products ON products.id = materials.product_id AND products.deleted_at IS NULL").
		Where("materials.status = ?", string(domain.StatusActive)).
		Where("products.status = ?", string(domain.StatusActive))

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("(materials.sku ILIKE ? OR materials.variant_name ILIKE ? OR products.name ILIKE ?)", like, like, like)
	}
	if filter.MaterialType != nil {
		query = query.Where("products.material_type = ?", string(*filter.MaterialType))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []MaterialModel
	err := query.
		Select("materials.*").
		Order("products.name ASC, materials.variant_name ASC").
		Scopes(params.Paginate()).
		Find(&models).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]*domain.Material, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, total, nil
}

func (r *materialRepository) Create(ctx context.Context, m *domain.Material) error {
	return r.getDB(ctx).Create(MaterialModelFromDomain(m)).Error
}

func (r *materialRepository) Update(ctx context.Context, m *domain.Material) error {
	res := r.getDB(ctx).
		Model(&MaterialModel{}).
		Where("id = ?", m.ID).
		Updates(map[string]any{
			"sku":             m.SKU,
			"variant_name":    m.VariantName,
			"base_uom_id":     m.BaseUoMID,
			"base_sell_price": m.BaseSellPrice.Amount(),
			"min_stock":       m.MinStock,
			"width_cm":        m.Specs.WidthCM,
			"length_m":        m.Specs.LengthM,
			"height_cm":       m.Specs.HeightCM,
			"thickness_mm":    m.Specs.ThicknessMM,
			"gsm":             m.Specs.GSM,
			"finish":          m.Specs.Finish,
			"volume_ml":       m.Specs.VolumeML,
			"weight_gr":       m.Specs.WeightGR,
			"color":           m.Specs.Color,
			"ink_type":        m.Specs.InkType,
			"printhead_type":  m.Specs.PrintheadType,
			"status":          string(m.Status),
			"updated_at":      m.UpdatedAt,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrMaterialNotFound
	}
	return nil
}

func (r *materialRepository) Delete(ctx context.Context, id string) error {
	res := r.getDB(ctx).Where("id = ?", id).Delete(&MaterialModel{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrMaterialNotFound
	}
	return nil
}

type materialConversionRepository struct {
	db *gorm.DB
}

// NewMaterialConversionRepository constructs a GORM-backed domain.MaterialConversionRepository.
func NewMaterialConversionRepository(db *gorm.DB) domain.MaterialConversionRepository {
	return &materialConversionRepository{db: db}
}

func (r *materialConversionRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db).WithContext(ctx)
}

func (r *materialConversionRepository) GetByMaterialID(ctx context.Context, materialID string) ([]*domain.MaterialUoMConversion, error) {
	var models []MaterialUoMConversionModel
	err := r.getDB(ctx).
		Where("material_id = ?", materialID).
		Order("conversion_factor ASC").
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	items := make([]*domain.MaterialUoMConversion, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

func (r *materialConversionRepository) GetByMaterialIDs(ctx context.Context, materialIDs []string) ([]*domain.MaterialUoMConversion, error) {
	if len(materialIDs) == 0 {
		return []*domain.MaterialUoMConversion{}, nil
	}

	var models []MaterialUoMConversionModel
	err := r.getDB(ctx).
		Where("material_id IN ?", materialIDs).
		Order("conversion_factor ASC").
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	items := make([]*domain.MaterialUoMConversion, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

func (r *materialConversionRepository) ReplaceForMaterial(ctx context.Context, materialID string, conversions []*domain.MaterialUoMConversion) error {
	db := r.getDB(ctx)
	if err := db.Where("material_id = ?", materialID).Delete(&MaterialUoMConversionModel{}).Error; err != nil {
		return err
	}
	if len(conversions) == 0 {
		return nil
	}

	models := make([]*MaterialUoMConversionModel, len(conversions))
	for i, c := range conversions {
		models[i] = ConversionModelFromDomain(c)
	}
	return db.Create(&models).Error
}

func (r *materialConversionRepository) IsUoMInUse(ctx context.Context, uomID string) (bool, error) {
	var matCount int64
	if err := r.getDB(ctx).Model(&MaterialModel{}).Where("base_uom_id = ?", uomID).Count(&matCount).Error; err != nil {
		return false, err
	}
	if matCount > 0 {
		return true, nil
	}

	var convCount int64
	if err := r.getDB(ctx).Model(&MaterialUoMConversionModel{}).Where("uom_id = ?", uomID).Count(&convCount).Error; err != nil {
		return false, err
	}
	return convCount > 0, nil
}

// UsageCheckerAdapter implements CategoryUsageChecker and BrandUsageChecker backed by ProductModel.
type UsageCheckerAdapter struct {
	db *gorm.DB
}

// NewUsageCheckerAdapter constructs a UsageCheckerAdapter.
func NewUsageCheckerAdapter(db *gorm.DB) *UsageCheckerAdapter {
	return &UsageCheckerAdapter{db: db}
}

// IsCategoryInUse returns true if any active product references categoryID.
func (a *UsageCheckerAdapter) IsCategoryInUse(ctx context.Context, categoryID string) (bool, error) {
	var count int64
	err := trx.GetDB(ctx, a.db).WithContext(ctx).
		Model(&ProductModel{}).
		Where("category_id = ?", categoryID).
		Count(&count).Error
	return count > 0, err
}

// IsBrandInUse returns true if any active product references brandID.
func (a *UsageCheckerAdapter) IsBrandInUse(ctx context.Context, brandID string) (bool, error) {
	var count int64
	err := trx.GetDB(ctx, a.db).WithContext(ctx).
		Model(&ProductModel{}).
		Where("brand_id = ?", brandID).
		Count(&count).Error
	return count > 0, err
}
