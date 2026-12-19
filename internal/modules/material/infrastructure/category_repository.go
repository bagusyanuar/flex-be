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

type categoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository constructs a GORM-backed implementation of domain.CategoryRepository.
func NewCategoryRepository(db *gorm.DB) domain.CategoryRepository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db).WithContext(ctx)
}

func (r *categoryRepository) GetByID(ctx context.Context, id string) (*domain.Category, error) {
	var m CategoryModel
	err := r.getDB(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrCategoryNotFound
		}
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *categoryRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.Category, error) {
	if len(ids) == 0 {
		return []*domain.Category{}, nil
	}

	var models []CategoryModel
	err := r.getDB(ctx).
		Select("id", "parent_id", "code", "name", "description", "status", "created_at", "updated_at").
		Where("id IN ?", ids).
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	items := make([]*domain.Category, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

func (r *categoryRepository) GetByCode(ctx context.Context, code string) (*domain.Category, error) {
	var m CategoryModel
	err := r.getDB(ctx).
		Where("UPPER(code) = ?", domain.NormalizeCode(code)).
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrCategoryNotFound
		}
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *categoryRepository) HasChildren(ctx context.Context, id string) (bool, error) {
	var count int64
	err := r.getDB(ctx).Model(&CategoryModel{}).Where("parent_id = ?", id).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *categoryRepository) List(ctx context.Context, filter domain.CategoryFilter, params response.PaginationParams) ([]*domain.Category, int64, error) {
	query := r.getDB(ctx).Model(&CategoryModel{})

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("(code ILIKE ? OR name ILIKE ?)", like, like)
	}
	if filter.ParentID != nil {
		query = query.Scopes(gormscope.FilterExact("parent_id", filter.ParentID))
	}
	if filter.Status != nil {
		query = query.Scopes(gormscope.FilterExact("status", filter.Status))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []CategoryModel
	err := query.
		Select("id", "parent_id", "code", "name", "description", "status", "created_at", "updated_at").
		Order("created_at DESC").
		Scopes(params.Paginate()).
		Find(&models).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]*domain.Category, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, total, nil
}

func (r *categoryRepository) GetLookup(ctx context.Context, filter domain.CategoryLookupFilter, params response.PaginationParams) ([]*domain.CategoryLookup, int64, error) {
	query := r.getDB(ctx).Model(&CategoryModel{}).Where("status = ?", string(domain.StatusActive))

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("(code ILIKE ? OR name ILIKE ?)", like, like)
	}
	if filter.ParentID != nil {
		query = query.Scopes(gormscope.FilterExact("parent_id", filter.ParentID))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []domain.CategoryLookup
	err := query.
		Select("id", "parent_id", "code", "name").
		Order("name ASC").
		Scopes(params.Paginate()).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]*domain.CategoryLookup, len(rows))
	for i := range rows {
		row := rows[i]
		items[i] = &row
	}
	return items, total, nil
}

func (r *categoryRepository) Create(ctx context.Context, c *domain.Category) error {
	return r.getDB(ctx).Create(CategoryModelFromDomain(c)).Error
}

func (r *categoryRepository) Update(ctx context.Context, c *domain.Category) error {
	res := r.getDB(ctx).
		Model(&CategoryModel{}).
		Where("id = ?", c.ID).
		Updates(map[string]any{
			"parent_id":   c.ParentID,
			"code":        c.Code,
			"name":        c.Name,
			"description": c.Description,
			"status":      string(c.Status),
			"updated_at":  c.UpdatedAt,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrCategoryNotFound
	}
	return nil
}

func (r *categoryRepository) Delete(ctx context.Context, id string) error {
	res := r.getDB(ctx).Where("id = ?", id).Delete(&CategoryModel{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrCategoryNotFound
	}
	return nil
}
