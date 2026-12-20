package infrastructure

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/bagusyanuar/flex-be/internal/modules/inventory/domain"
	"github.com/bagusyanuar/flex-be/pkg/gormscope"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

type stockRepository struct {
	db *gorm.DB
}

// NewStockRepository creates a GORM-backed StockRepository.
func NewStockRepository(db *gorm.DB) domain.StockRepository {
	return &stockRepository{db: db}
}

func (r *stockRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db)
}

func (r *stockRepository) GetByMaterialID(ctx context.Context, materialID string) (*domain.Stock, error) {
	var model StockModel
	err := r.getDB(ctx).Where("material_id = ?", materialID).First(&model).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrStockNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *stockRepository) GetByMaterialIDs(ctx context.Context, materialIDs []string) ([]*domain.Stock, error) {
	if len(materialIDs) == 0 {
		return []*domain.Stock{}, nil
	}
	var models []StockModel
	if err := r.getDB(ctx).Where("material_id IN ?", materialIDs).Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]*domain.Stock, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

func (r *stockRepository) GetOrCreateForUpdate(ctx context.Context, materialID string) (*domain.Stock, error) {
	db := r.getDB(ctx)

	// Ensure a stock row exists without failing on concurrent inserts
	seed := FromStockDomain(domain.NewStock(materialID))
	if err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "material_id"}},
		DoNothing: true,
	}).Create(seed).Error; err != nil {
		return nil, err
	}

	var model StockModel
	err := db.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("material_id = ?", materialID).
		First(&model).Error
	if err != nil {
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *stockRepository) UpdateQty(ctx context.Context, stock *domain.Stock) error {
	return r.getDB(ctx).Model(&StockModel{}).
		Where("id = ?", stock.ID).
		Updates(map[string]any{
			"qty_on_hand": stock.QtyOnHand,
			"updated_at":  stock.UpdatedAt,
		}).Error
}

func (r *stockRepository) List(ctx context.Context, materialIDs []string, _ bool, params response.PaginationParams) ([]*domain.Stock, int64, error) {
	query := r.getDB(ctx).Model(&StockModel{})
	if materialIDs != nil {
		if len(materialIDs) == 0 {
			return []*domain.Stock{}, 0, nil
		}
		query = query.Where("material_id IN ?", materialIDs)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []StockModel
	if err := query.Order("updated_at DESC").Scopes(params.Paginate()).Find(&models).Error; err != nil {
		return nil, 0, err
	}

	items := make([]*domain.Stock, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, total, nil
}

func (r *stockRepository) ListBalances(ctx context.Context, materialIDs []string) ([]*domain.Stock, error) {
	query := r.getDB(ctx).Model(&StockModel{}).Select("id", "material_id", "qty_on_hand", "updated_at")
	if materialIDs != nil {
		if len(materialIDs) == 0 {
			return []*domain.Stock{}, nil
		}
		query = query.Where("material_id IN ?", materialIDs)
	}

	var models []StockModel
	if err := query.Order("updated_at DESC").Find(&models).Error; err != nil {
		return nil, err
	}

	items := make([]*domain.Stock, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

type stockLedgerRepository struct {
	db *gorm.DB
}

// NewStockLedgerRepository creates a GORM-backed StockLedgerRepository.
func NewStockLedgerRepository(db *gorm.DB) domain.StockLedgerRepository {
	return &stockLedgerRepository{db: db}
}

func (r *stockLedgerRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db)
}

func (r *stockLedgerRepository) Create(ctx context.Context, entry *domain.StockLedger) error {
	return r.getDB(ctx).Create(FromStockLedgerDomain(entry)).Error
}

func (r *stockLedgerRepository) List(ctx context.Context, filter domain.StockLedgerFilter, params response.PaginationParams) ([]*domain.StockLedger, int64, error) {
	query := r.getDB(ctx).Model(&StockLedgerModel{})

	if filter.MaterialID != nil {
		query = query.Scopes(gormscope.FilterExact("material_id", filter.MaterialID))
	}
	if filter.MovementType != nil {
		query = query.Scopes(gormscope.FilterExact("movement_type", filter.MovementType))
	}
	if filter.ReferenceType != nil {
		query = query.Scopes(gormscope.FilterExact("reference_type", filter.ReferenceType))
	}
	if filter.DateFrom != nil {
		query = query.Where("created_at >= ?", *filter.DateFrom)
	}
	if filter.DateTo != nil {
		query = query.Where("created_at <= ?", *filter.DateTo)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []StockLedgerModel
	if err := query.Order("created_at DESC").Scopes(params.Paginate()).Find(&models).Error; err != nil {
		return nil, 0, err
	}

	items := make([]*domain.StockLedger, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, total, nil
}

func (r *stockLedgerRepository) HasMaterialLedgers(ctx context.Context, materialID string) (bool, error) {
	var count int64
	err := r.getDB(ctx).Model(&StockLedgerModel{}).
		Where("material_id = ?", materialID).
		Limit(1).
		Count(&count).Error
	return count > 0, err
}
