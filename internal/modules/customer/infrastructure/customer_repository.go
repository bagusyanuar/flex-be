package infrastructure

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/internal/modules/customer/domain"
	"github.com/bagusyanuar/flex-be/pkg/gormscope"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

type customerRepository struct {
	db *gorm.DB
}

// NewCustomerRepository constructs a GORM-backed implementation of domain.CustomerRepository.
func NewCustomerRepository(db *gorm.DB) domain.CustomerRepository {
	return &customerRepository{db: db}
}

func (r *customerRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db).WithContext(ctx)
}

func (r *customerRepository) GetByID(ctx context.Context, id string) (*domain.Customer, error) {
	var m CustomerModel
	err := r.getDB(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrCustomerNotFound
		}
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *customerRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.Customer, error) {
	if len(ids) == 0 {
		return []*domain.Customer{}, nil
	}

	var models []CustomerModel
	err := r.getDB(ctx).
		Select("id", "name", "phone", "address", "status", "created_at", "updated_at").
		Where("id IN ?", ids).
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	items := make([]*domain.Customer, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

func (r *customerRepository) List(ctx context.Context, filter domain.CustomerFilter, params response.PaginationParams) ([]*domain.Customer, int64, error) {
	query := r.getDB(ctx).Model(&CustomerModel{})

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

	var models []CustomerModel
	err := query.
		Select("id", "name", "phone", "address", "status", "created_at", "updated_at").
		Order("created_at DESC").
		Scopes(params.Paginate()).
		Find(&models).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]*domain.Customer, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, total, nil
}

func (r *customerRepository) GetLookup(ctx context.Context, filter domain.CustomerLookupFilter, params response.PaginationParams) ([]*domain.CustomerLookup, int64, error) {
	query := r.getDB(ctx).Model(&CustomerModel{}).Where("status = ?", string(domain.StatusActive))

	if filter.Search != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Search+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []domain.CustomerLookup
	err := query.
		Select("id", "name").
		Order("name ASC").
		Scopes(params.Paginate()).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]*domain.CustomerLookup, len(rows))
	for i := range rows {
		row := rows[i]
		items[i] = &row
	}
	return items, total, nil
}

func (r *customerRepository) Create(ctx context.Context, c *domain.Customer) error {
	return r.getDB(ctx).Create(FromDomain(c)).Error
}

func (r *customerRepository) Update(ctx context.Context, c *domain.Customer) error {
	res := r.getDB(ctx).
		Model(&CustomerModel{}).
		Where("id = ?", c.ID).
		Updates(map[string]any{
			"name":       c.Name,
			"phone":      c.Phone,
			"address":    c.Address,
			"status":     string(c.Status),
			"updated_at": c.UpdatedAt,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrCustomerNotFound
	}
	return nil
}

func (r *customerRepository) Delete(ctx context.Context, id string) error {
	res := r.getDB(ctx).Where("id = ?", id).Delete(&CustomerModel{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrCustomerNotFound
	}
	return nil
}
