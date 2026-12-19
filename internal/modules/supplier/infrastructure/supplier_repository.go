package infrastructure

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/internal/modules/supplier/domain"
	"github.com/bagusyanuar/flex-be/pkg/gormscope"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

type supplierRepository struct {
	db *gorm.DB
}

// NewSupplierRepository constructs a GORM-backed implementation of domain.SupplierRepository.
func NewSupplierRepository(db *gorm.DB) domain.SupplierRepository {
	return &supplierRepository{db: db}
}

func (r *supplierRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db).WithContext(ctx)
}

func (r *supplierRepository) GetByID(ctx context.Context, id string) (*domain.Supplier, error) {
	var m SupplierModel
	err := r.getDB(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrSupplierNotFound
		}
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *supplierRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.Supplier, error) {
	if len(ids) == 0 {
		return []*domain.Supplier{}, nil
	}

	var models []SupplierModel
	err := r.getDB(ctx).
		Select("id", "name", "phone", "address", "status", "created_at", "updated_at").
		Where("id IN ?", ids).
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	items := make([]*domain.Supplier, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

func (r *supplierRepository) List(ctx context.Context, filter domain.SupplierFilter, params response.PaginationParams) ([]*domain.Supplier, int64, error) {
	query := r.getDB(ctx).Model(&SupplierModel{})

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("(name ILIKE ? OR phone ILIKE ? OR address ILIKE ?)", like, like, like)
	}
	if filter.Status != nil {
		query = query.Scopes(gormscope.FilterExact("status", filter.Status))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []SupplierModel
	err := query.
		Select("id", "name", "phone", "address", "status", "created_at", "updated_at").
		Order("created_at DESC").
		Scopes(params.Paginate()).
		Find(&models).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]*domain.Supplier, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, total, nil
}

func (r *supplierRepository) GetLookup(ctx context.Context, filter domain.SupplierLookupFilter, params response.PaginationParams) ([]*domain.SupplierLookup, int64, error) {
	query := r.getDB(ctx).Model(&SupplierModel{}).Where("status = ?", string(domain.StatusActive))

	if filter.Search != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Search+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []domain.SupplierLookup
	err := query.
		Select("id", "name").
		Order("name ASC").
		Scopes(params.Paginate()).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]*domain.SupplierLookup, len(rows))
	for i := range rows {
		row := rows[i]
		items[i] = &row
	}
	return items, total, nil
}

func (r *supplierRepository) Create(ctx context.Context, s *domain.Supplier) error {
	return r.getDB(ctx).Create(FromDomain(s)).Error
}

func (r *supplierRepository) Update(ctx context.Context, s *domain.Supplier) error {
	res := r.getDB(ctx).
		Model(&SupplierModel{}).
		Where("id = ?", s.ID).
		Updates(map[string]any{
			"name":       s.Name,
			"phone":      s.Phone,
			"address":    s.Address,
			"status":     string(s.Status),
			"updated_at": s.UpdatedAt,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrSupplierNotFound
	}
	return nil
}

func (r *supplierRepository) Delete(ctx context.Context, id string) error {
	res := r.getDB(ctx).Where("id = ?", id).Delete(&SupplierModel{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrSupplierNotFound
	}
	return nil
}
