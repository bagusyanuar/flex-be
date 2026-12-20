package infrastructure

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/bagusyanuar/flex-be/internal/modules/inventory/domain"
	"github.com/bagusyanuar/flex-be/pkg/gormscope"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

type stockAdjustmentRepository struct {
	db *gorm.DB
}

// NewStockAdjustmentRepository creates a GORM-backed StockAdjustmentRepository.
func NewStockAdjustmentRepository(db *gorm.DB) domain.StockAdjustmentRepository {
	return &stockAdjustmentRepository{db: db}
}

func (r *stockAdjustmentRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db)
}

func (r *stockAdjustmentRepository) GetByID(ctx context.Context, id string) (*domain.StockAdjustment, error) {
	var model StockAdjustmentModel
	if err := r.getDB(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrAdjustmentNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *stockAdjustmentRepository) GetByIDForUpdate(ctx context.Context, id string) (*domain.StockAdjustment, error) {
	var model StockAdjustmentModel
	err := r.getDB(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", id).
		First(&model).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrAdjustmentNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *stockAdjustmentRepository) List(ctx context.Context, filter domain.StockAdjustmentFilter, params response.PaginationParams) ([]*domain.StockAdjustment, int64, error) {
	query := r.getDB(ctx).Model(&StockAdjustmentModel{})

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("(adjustment_number ILIKE ? OR notes ILIKE ?)", like, like)
	}
	if filter.MaterialID != nil {
		query = query.Scopes(gormscope.FilterExact("material_id", filter.MaterialID))
	}
	if filter.Status != nil {
		query = query.Scopes(gormscope.FilterExact("status", filter.Status))
	}
	if filter.Direction != nil {
		query = query.Scopes(gormscope.FilterExact("direction", filter.Direction))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []StockAdjustmentModel
	if err := query.Order("created_at DESC").Scopes(params.Paginate()).Find(&models).Error; err != nil {
		return nil, 0, err
	}

	items := make([]*domain.StockAdjustment, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, total, nil
}

func (r *stockAdjustmentRepository) Create(ctx context.Context, adj *domain.StockAdjustment) error {
	return r.getDB(ctx).Create(FromStockAdjustmentDomain(adj)).Error
}

func (r *stockAdjustmentRepository) Update(ctx context.Context, adj *domain.StockAdjustment) error {
	return r.getDB(ctx).Model(&StockAdjustmentModel{}).
		Where("id = ?", adj.ID).
		Updates(map[string]any{
			"status":           string(adj.Status),
			"approved_by":      adj.ApprovedBy,
			"approved_at":      adj.ApprovedAt,
			"rejection_reason": adj.RejectionReason,
			"updated_at":       adj.UpdatedAt,
		}).Error
}

func (r *stockAdjustmentRepository) CountByMonth(ctx context.Context, year int, month time.Month) (int64, error) {
	start := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	var count int64
	err := r.getDB(ctx).Model(&StockAdjustmentModel{}).
		Where("created_at >= ? AND created_at < ?", start, end).
		Count(&count).Error
	return count, err
}
