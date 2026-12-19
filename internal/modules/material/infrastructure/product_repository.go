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

type productRepository struct {
	db *gorm.DB
}

// NewProductRepository constructs a GORM-backed implementation of domain.ProductRepository.
func NewProductRepository(db *gorm.DB) domain.ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db).WithContext(ctx)
}

func (r *productRepository) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	var m ProductModel
	err := r.getDB(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrProductNotFound
		}
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *productRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.Product, error) {
	if len(ids) == 0 {
		return []*domain.Product{}, nil
	}

	var models []ProductModel
	err := r.getDB(ctx).
		Select("id", "code", "name", "category_id", "brand_id", "material_type", "description", "status", "created_at", "updated_at").
		Where("id IN ?", ids).
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	items := make([]*domain.Product, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

func (r *productRepository) GetByCode(ctx context.Context, code string) (*domain.Product, error) {
	var m ProductModel
	err := r.getDB(ctx).
		Where("UPPER(code) = ?", domain.NormalizeCode(code)).
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrProductNotFound
		}
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *productRepository) List(ctx context.Context, filter domain.ProductFilter, params response.PaginationParams) ([]*domain.Product, int64, error) {
	query := r.getDB(ctx).Model(&ProductModel{})

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("(name ILIKE ? OR code ILIKE ?)", like, like)
	}
	if filter.CategoryID != nil {
		query = query.Scopes(gormscope.FilterExact("category_id", filter.CategoryID))
	}
	if filter.BrandID != nil {
		query = query.Scopes(gormscope.FilterExact("brand_id", filter.BrandID))
	}
	if filter.MaterialType != nil {
		query = query.Scopes(gormscope.FilterExact("material_type", filter.MaterialType))
	}
	if filter.Status != nil {
		query = query.Scopes(gormscope.FilterExact("status", filter.Status))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []ProductModel
	err := query.
		Select("id", "code", "name", "category_id", "brand_id", "material_type", "description", "status", "created_at", "updated_at").
		Order("created_at DESC").
		Scopes(params.Paginate()).
		Find(&models).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]*domain.Product, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, total, nil
}

func (r *productRepository) GetLookup(ctx context.Context, filter domain.ProductLookupFilter, params response.PaginationParams) ([]*domain.ProductLookup, int64, error) {
	query := r.getDB(ctx).Model(&ProductModel{}).Where("status = ?", string(domain.StatusActive))

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("(name ILIKE ? OR code ILIKE ?)", like, like)
	}
	if filter.MaterialType != nil {
		query = query.Scopes(gormscope.FilterExact("material_type", filter.MaterialType))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []domain.ProductLookup
	err := query.
		Select("id", "name", "material_type").
		Order("name ASC").
		Scopes(params.Paginate()).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]*domain.ProductLookup, len(rows))
	for i := range rows {
		row := rows[i]
		items[i] = &row
	}
	return items, total, nil
}

func (r *productRepository) Create(ctx context.Context, p *domain.Product) error {
	return r.getDB(ctx).Create(ProductModelFromDomain(p)).Error
}

func (r *productRepository) Update(ctx context.Context, p *domain.Product) error {
	res := r.getDB(ctx).
		Model(&ProductModel{}).
		Where("id = ?", p.ID).
		Updates(map[string]any{
			"code":          p.Code,
			"name":          p.Name,
			"category_id":   p.CategoryID,
			"brand_id":      p.BrandID,
			"material_type": string(p.MaterialType),
			"description":   p.Description,
			"status":        string(p.Status),
			"updated_at":    p.UpdatedAt,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrProductNotFound
	}
	return nil
}

func (r *productRepository) Delete(ctx context.Context, id string) error {
	res := r.getDB(ctx).Where("id = ?", id).Delete(&ProductModel{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrProductNotFound
	}
	return nil
}
