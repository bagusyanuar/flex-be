package infrastructure

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/bagusyanuar/flex-be/internal/modules/purchase/domain"
	"github.com/bagusyanuar/flex-be/pkg/gormscope"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

type purchaseRepository struct {
	db *gorm.DB
}

// NewPurchaseRepository creates a GORM-backed PurchaseRepository.
func NewPurchaseRepository(db *gorm.DB) domain.PurchaseRepository {
	return &purchaseRepository{db: db}
}

func (r *purchaseRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db)
}

func (r *purchaseRepository) GetByID(ctx context.Context, id string) (*domain.Purchase, error) {
	var model PurchaseModel
	if err := r.getDB(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrPurchaseNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *purchaseRepository) GetByIDForUpdate(ctx context.Context, id string) (*domain.Purchase, error) {
	var model PurchaseModel
	err := r.getDB(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", id).
		First(&model).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrPurchaseNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *purchaseRepository) List(ctx context.Context, filter domain.PurchaseFilter, params response.PaginationParams) ([]*domain.Purchase, int64, error) {
	query := r.getDB(ctx).Model(&PurchaseModel{})

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("(purchase_number ILIKE ? OR supplier_name ILIKE ? OR supplier_invoice_number ILIKE ? OR notes ILIKE ?)", like, like, like, like)
	}
	if filter.SupplierID != nil {
		query = query.Scopes(gormscope.FilterExact("supplier_id", filter.SupplierID))
	}
	if filter.Status != nil {
		query = query.Scopes(gormscope.FilterExact("status", filter.Status))
	}
	if filter.PaymentStatus != nil {
		query = query.Scopes(gormscope.FilterExact("payment_status", filter.PaymentStatus))
	}
	if filter.DateFrom != nil {
		query = query.Where("purchase_date >= ?", *filter.DateFrom)
	}
	if filter.DateTo != nil {
		query = query.Where("purchase_date <= ?", *filter.DateTo)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []PurchaseModel
	if err := query.Order("created_at DESC").Scopes(params.Paginate()).Find(&models).Error; err != nil {
		return nil, 0, err
	}

	items := make([]*domain.Purchase, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, total, nil
}

func (r *purchaseRepository) Create(ctx context.Context, purchase *domain.Purchase, items []*domain.PurchaseItem) error {
	db := r.getDB(ctx)
	if err := db.Create(FromPurchaseDomain(purchase)).Error; err != nil {
		return err
	}
	if len(items) > 0 {
		itemModels := make([]PurchaseItemModel, len(items))
		for i, item := range items {
			itemModels[i] = *FromPurchaseItemDomain(item)
		}
		if err := db.CreateInBatches(&itemModels, 100).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *purchaseRepository) UpdateWithItems(ctx context.Context, purchase *domain.Purchase, items []*domain.PurchaseItem) error {
	db := r.getDB(ctx)
	if err := db.Model(&PurchaseModel{}).
		Where("id = ?", purchase.ID).
		Updates(map[string]any{
			"supplier_id":             purchase.SupplierID,
			"supplier_name":           purchase.SupplierName,
			"supplier_invoice_number": purchase.SupplierInvoiceNumber,
			"purchase_date":           purchase.PurchaseDate,
			"due_date":                purchase.DueDate,
			"subtotal_amount":         purchase.SubtotalAmount.Amount(),
			"discount_amount":         purchase.DiscountAmount.Amount(),
			"total_amount":            purchase.TotalAmount.Amount(),
			"paid_amount":             purchase.PaidAmount.Amount(),
			"remaining_amount":        purchase.RemainingAmount.Amount(),
			"payment_status":          string(purchase.PaymentStatus),
			"notes":                   purchase.Notes,
			"updated_at":              purchase.UpdatedAt,
		}).Error; err != nil {
		return err
	}

	if err := db.Where("purchase_id = ?", purchase.ID).Delete(&PurchaseItemModel{}).Error; err != nil {
		return err
	}

	if len(items) > 0 {
		itemModels := make([]PurchaseItemModel, len(items))
		for i, item := range items {
			itemModels[i] = *FromPurchaseItemDomain(item)
		}
		if err := db.CreateInBatches(&itemModels, 100).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *purchaseRepository) UpdateStatus(ctx context.Context, purchase *domain.Purchase) error {
	return r.getDB(ctx).Model(&PurchaseModel{}).
		Where("id = ?", purchase.ID).
		Updates(map[string]any{
			"status":              string(purchase.Status),
			"paid_amount":         purchase.PaidAmount.Amount(),
			"remaining_amount":    purchase.RemainingAmount.Amount(),
			"payment_status":      string(purchase.PaymentStatus),
			"confirmed_by":        purchase.ConfirmedBy,
			"confirmed_at":        purchase.ConfirmedAt,
			"cancelled_by":        purchase.CancelledBy,
			"cancelled_at":        purchase.CancelledAt,
			"cancellation_reason": purchase.CancellationReason,
			"updated_at":          purchase.UpdatedAt,
		}).Error
}

func (r *purchaseRepository) Delete(ctx context.Context, id string) error {
	return r.getDB(ctx).Where("id = ?", id).Delete(&PurchaseModel{}).Error
}

func (r *purchaseRepository) GetItemsByPurchaseID(ctx context.Context, purchaseID string) ([]*domain.PurchaseItem, error) {
	var models []PurchaseItemModel
	if err := r.getDB(ctx).Where("purchase_id = ?", purchaseID).Order("created_at ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]*domain.PurchaseItem, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

func (r *purchaseRepository) GetPaymentsByPurchaseID(ctx context.Context, purchaseID string) ([]*domain.PurchasePayment, error) {
	var models []PurchasePaymentModel
	if err := r.getDB(ctx).Where("purchase_id = ?", purchaseID).Order("payment_date ASC, created_at ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]*domain.PurchasePayment, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

func (r *purchaseRepository) CreatePayment(ctx context.Context, payment *domain.PurchasePayment) error {
	return r.getDB(ctx).Create(FromPurchasePaymentDomain(payment)).Error
}

func (r *purchaseRepository) CountPurchasesByMonth(ctx context.Context, year int, month time.Month) (int64, error) {
	start := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	var count int64
	err := r.getDB(ctx).Unscoped().Model(&PurchaseModel{}).
		Where("created_at >= ? AND created_at < ?", start, end).
		Count(&count).Error
	return count, err
}

func (r *purchaseRepository) CountPaymentsByMonth(ctx context.Context, year int, month time.Month) (int64, error) {
	start := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	var count int64
	err := r.getDB(ctx).Model(&PurchasePaymentModel{}).
		Where("created_at >= ? AND created_at < ?", start, end).
		Count(&count).Error
	return count, err
}
