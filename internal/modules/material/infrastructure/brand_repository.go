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

type brandRepository struct {
	db *gorm.DB
}

// NewBrandRepository constructs a GORM-backed implementation of domain.BrandRepository.
func NewBrandRepository(db *gorm.DB) domain.BrandRepository {
	return &brandRepository{db: db}
}

func (r *brandRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db).WithContext(ctx)
}

func (r *brandRepository) GetByID(ctx context.Context, id string) (*domain.Brand, error) {
	var m BrandModel
	err := r.getDB(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrBrandNotFound
		}
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *brandRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.Brand, error) {
	if len(ids) == 0 {
		return []*domain.Brand{}, nil
	}

	var models []BrandModel
	err := r.getDB(ctx).
		Select("id", "code", "name", "description", "status", "created_at", "updated_at").
		Where("id IN ?", ids).
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	items := make([]*domain.Brand, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

func (r *brandRepository) GetByCode(ctx context.Context, code string) (*domain.Brand, error) {
	var m BrandModel
	err := r.getDB(ctx).
		Where("UPPER(code) = ?", domain.NormalizeCode(code)).
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrBrandNotFound
		}
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *brandRepository) List(ctx context.Context, filter domain.BrandFilter, params response.PaginationParams) ([]*domain.Brand, int64, error) {
	query := r.getDB(ctx).Model(&BrandModel{})

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("(code ILIKE ? OR name ILIKE ?)", like, like)
	}
	if filter.Status != nil {
		query = query.Scopes(gormscope.FilterExact("status", filter.Status))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []BrandModel
	err := query.
		Select("id", "code", "name", "description", "status", "created_at", "updated_at").
		Order("created_at DESC").
		Scopes(params.Paginate()).
		Find(&models).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]*domain.Brand, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, total, nil
}

func (r *brandRepository) GetLookup(ctx context.Context, filter domain.BrandLookupFilter, params response.PaginationParams) ([]*domain.BrandLookup, int64, error) {
	query := r.getDB(ctx).Model(&BrandModel{}).Where("status = ?", string(domain.StatusActive))

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("(code ILIKE ? OR name ILIKE ?)", like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []domain.BrandLookup
	err := query.
		Select("id", "code", "name").
		Order("name ASC").
		Scopes(params.Paginate()).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]*domain.BrandLookup, len(rows))
	for i := range rows {
		row := rows[i]
		items[i] = &row
	}
	return items, total, nil
}

func (r *brandRepository) Create(ctx context.Context, b *domain.Brand) error {
	return r.getDB(ctx).Create(BrandModelFromDomain(b)).Error
}

func (r *brandRepository) Update(ctx context.Context, b *domain.Brand) error {
	res := r.getDB(ctx).
		Model(&BrandModel{}).
		Where("id = ?", b.ID).
		Updates(map[string]any{
			"code":        b.Code,
			"name":        b.Name,
			"description": b.Description,
			"status":      string(b.Status),
			"updated_at":  b.UpdatedAt,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrBrandNotFound
	}
	return nil
}

func (r *brandRepository) Delete(ctx context.Context, id string) error {
	res := r.getDB(ctx).Where("id = ?", id).Delete(&BrandModel{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrBrandNotFound
	}
	return nil
}
