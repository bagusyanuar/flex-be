package infrastructure

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/bagusyanuar/flex-be/internal/modules/sales/domain"
	"github.com/bagusyanuar/flex-be/pkg/gormscope"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

type salesRepository struct {
	db *gorm.DB
}

// NewSalesRepository creates a GORM-backed SalesRepository.
func NewSalesRepository(db *gorm.DB) domain.SalesRepository {
	return &salesRepository{db: db}
}

func (r *salesRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db)
}

func (r *salesRepository) GetByID(ctx context.Context, id string) (*domain.Sale, error) {
	var model SalesModel
	if err := r.getDB(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrSalesNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *salesRepository) GetByIDForUpdate(ctx context.Context, id string) (*domain.Sale, error) {
	var model SalesModel
	err := r.getDB(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", id).
		First(&model).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrSalesNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *salesRepository) List(ctx context.Context, filter domain.SalesFilter, params response.PaginationParams) ([]*domain.Sale, int64, error) {
	query := r.getDB(ctx).Model(&SalesModel{})

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("(sales_number ILIKE ? OR customer_name ILIKE ? OR notes ILIKE ?)", like, like, like)
	}
	if filter.CustomerID != nil {
		query = query.Scopes(gormscope.FilterExact("customer_id", filter.CustomerID))
	}
	if filter.Status != nil {
		query = query.Scopes(gormscope.FilterExact("status", filter.Status))
	}
	if filter.PaymentStatus != nil {
		query = query.Scopes(gormscope.FilterExact("payment_status", filter.PaymentStatus))
	}
	if filter.DateFrom != nil {
		query = query.Where("sales_date >= ?", *filter.DateFrom)
	}
	if filter.DateTo != nil {
		query = query.Where("sales_date <= ?", *filter.DateTo)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []SalesModel
	if err := query.Order("created_at DESC").Scopes(params.Paginate()).Find(&models).Error; err != nil {
		return nil, 0, err
	}

	items := make([]*domain.Sale, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, total, nil
}

func (r *salesRepository) Create(ctx context.Context, sale *domain.Sale, items []*domain.SalesItem) error {
	db := r.getDB(ctx)
	if err := db.Create(FromSalesDomain(sale)).Error; err != nil {
		return err
	}
	if len(items) > 0 {
		itemModels := make([]SalesItemModel, len(items))
		for i, item := range items {
			itemModels[i] = *FromSalesItemDomain(item)
		}
		if err := db.CreateInBatches(&itemModels, 100).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *salesRepository) UpdateWithItems(ctx context.Context, sale *domain.Sale, items []*domain.SalesItem) error {
	db := r.getDB(ctx)
	if err := db.Model(&SalesModel{}).
		Where("id = ?", sale.ID).
		Updates(map[string]any{
			"customer_id":      sale.CustomerID,
			"customer_name":    sale.CustomerName,
			"sales_date":       sale.SalesDate,
			"due_date":         sale.DueDate,
			"subtotal_amount":  sale.SubtotalAmount.Amount(),
			"discount_amount":  sale.DiscountAmount.Amount(),
			"total_amount":     sale.TotalAmount.Amount(),
			"paid_amount":      sale.PaidAmount.Amount(),
			"remaining_amount": sale.RemainingAmount.Amount(),
			"payment_status":   string(sale.PaymentStatus),
			"notes":            sale.Notes,
			"updated_at":       sale.UpdatedAt,
		}).Error; err != nil {
		return err
	}

	if err := db.Where("sales_id = ?", sale.ID).Delete(&SalesItemModel{}).Error; err != nil {
		return err
	}

	if len(items) > 0 {
		itemModels := make([]SalesItemModel, len(items))
		for i, item := range items {
			itemModels[i] = *FromSalesItemDomain(item)
		}
		if err := db.CreateInBatches(&itemModels, 100).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *salesRepository) UpdateStatus(ctx context.Context, sale *domain.Sale) error {
	return r.getDB(ctx).Model(&SalesModel{}).
		Where("id = ?", sale.ID).
		Updates(map[string]any{
			"status":              string(sale.Status),
			"paid_amount":         sale.PaidAmount.Amount(),
			"remaining_amount":    sale.RemainingAmount.Amount(),
			"payment_status":      string(sale.PaymentStatus),
			"confirmed_by":        sale.ConfirmedBy,
			"confirmed_at":        sale.ConfirmedAt,
			"cancelled_by":        sale.CancelledBy,
			"cancelled_at":        sale.CancelledAt,
			"cancellation_reason": sale.CancellationReason,
			"updated_at":          sale.UpdatedAt,
		}).Error
}

func (r *salesRepository) Delete(ctx context.Context, id string) error {
	return r.getDB(ctx).Where("id = ?", id).Delete(&SalesModel{}).Error
}

func (r *salesRepository) GetItemsBySalesID(ctx context.Context, salesID string) ([]*domain.SalesItem, error) {
	var models []SalesItemModel
	if err := r.getDB(ctx).Where("sales_id = ?", salesID).Order("created_at ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]*domain.SalesItem, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

func (r *salesRepository) GetPaymentsBySalesID(ctx context.Context, salesID string) ([]*domain.SalesPayment, error) {
	var models []SalesPaymentModel
	if err := r.getDB(ctx).Where("sales_id = ?", salesID).Order("payment_date ASC, created_at ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]*domain.SalesPayment, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

func (r *salesRepository) CreatePayment(ctx context.Context, payment *domain.SalesPayment) error {
	return r.getDB(ctx).Create(FromSalesPaymentDomain(payment)).Error
}

func (r *salesRepository) CountSalesByMonth(ctx context.Context, year int, month time.Month) (int64, error) {
	start := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	var count int64
	err := r.getDB(ctx).Unscoped().Model(&SalesModel{}).
		Where("created_at >= ? AND created_at < ?", start, end).
		Count(&count).Error
	return count, err
}

func (r *salesRepository) CountPaymentsByMonth(ctx context.Context, year int, month time.Month) (int64, error) {
	start := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	var count int64
	err := r.getDB(ctx).Model(&SalesPaymentModel{}).
		Where("created_at >= ? AND created_at < ?", start, end).
		Count(&count).Error
	return count, err
}
