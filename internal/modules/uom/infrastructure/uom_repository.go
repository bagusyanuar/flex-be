package infrastructure

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/internal/modules/uom/domain"
	"github.com/bagusyanuar/flex-be/pkg/gormscope"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

type uomRepository struct {
	db *gorm.DB
}

// NewUoMRepository constructs a GORM-backed implementation of domain.UoMRepository.
func NewUoMRepository(db *gorm.DB) domain.UoMRepository {
	return &uomRepository{db: db}
}

func (r *uomRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db).WithContext(ctx)
}

func (r *uomRepository) GetByID(ctx context.Context, id string) (*domain.UoM, error) {
	var m UoMModel
	err := r.getDB(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrUoMNotFound
		}
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *uomRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.UoM, error) {
	if len(ids) == 0 {
		return []*domain.UoM{}, nil
	}

	var models []UoMModel
	err := r.getDB(ctx).
		Select("id", "code", "name", "description", "allow_decimal", "status", "created_at", "updated_at").
		Where("id IN ?", ids).
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	uoms := make([]*domain.UoM, len(models))
	for i := range models {
		uoms[i] = models[i].ToDomain()
	}
	return uoms, nil
}

func (r *uomRepository) GetByCode(ctx context.Context, code string) (*domain.UoM, error) {
	var m UoMModel
	err := r.getDB(ctx).
		Where("UPPER(code) = ?", domain.NormalizeCode(code)).
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrUoMNotFound
		}
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *uomRepository) List(ctx context.Context, filter domain.UoMFilter, params response.PaginationParams) ([]*domain.UoM, int64, error) {
	query := r.getDB(ctx).Model(&UoMModel{})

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

	var models []UoMModel
	err := query.
		Select("id", "code", "name", "description", "allow_decimal", "status", "created_at", "updated_at").
		Order("created_at DESC").
		Scopes(params.Paginate()).
		Find(&models).Error
	if err != nil {
		return nil, 0, err
	}

	uoms := make([]*domain.UoM, len(models))
	for i := range models {
		uoms[i] = models[i].ToDomain()
	}
	return uoms, total, nil
}

func (r *uomRepository) GetLookup(ctx context.Context, filter domain.UoMLookupFilter, params response.PaginationParams) ([]*domain.UoMLookup, int64, error) {
	query := r.getDB(ctx).Model(&UoMModel{}).Where("status = ?", string(domain.StatusActive))

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("(code ILIKE ? OR name ILIKE ?)", like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []domain.UoMLookup
	err := query.
		Select("id", "code", "name", "allow_decimal").
		Order("name ASC").
		Scopes(params.Paginate()).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]*domain.UoMLookup, len(rows))
	for i := range rows {
		row := rows[i]
		items[i] = &row
	}
	return items, total, nil
}

func (r *uomRepository) Create(ctx context.Context, u *domain.UoM) error {
	return r.getDB(ctx).Create(FromDomain(u)).Error
}

func (r *uomRepository) Update(ctx context.Context, u *domain.UoM) error {
	res := r.getDB(ctx).
		Model(&UoMModel{}).
		Where("id = ?", u.ID).
		Updates(map[string]any{
			"code":          u.Code,
			"name":          u.Name,
			"description":   u.Description,
			"allow_decimal": u.AllowDecimal,
			"status":        string(u.Status),
			"updated_at":    u.UpdatedAt,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrUoMNotFound
	}
	return nil
}

func (r *uomRepository) Delete(ctx context.Context, id string) error {
	res := r.getDB(ctx).Where("id = ?", id).Delete(&UoMModel{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrUoMNotFound
	}
	return nil
}
