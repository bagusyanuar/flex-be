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

type stockOpnameRepository struct {
	db *gorm.DB
}

// NewStockOpnameRepository creates a GORM-backed StockOpnameRepository.
func NewStockOpnameRepository(db *gorm.DB) domain.StockOpnameRepository {
	return &stockOpnameRepository{db: db}
}

func (r *stockOpnameRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db)
}

func (r *stockOpnameRepository) GetByID(ctx context.Context, id string) (*domain.StockOpname, error) {
	var model StockOpnameModel
	if err := r.getDB(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrOpnameNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *stockOpnameRepository) GetByIDForUpdate(ctx context.Context, id string) (*domain.StockOpname, error) {
	var model StockOpnameModel
	err := r.getDB(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", id).
		First(&model).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrOpnameNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *stockOpnameRepository) List(ctx context.Context, filter domain.StockOpnameFilter, params response.PaginationParams) ([]*domain.StockOpname, int64, error) {
	query := r.getDB(ctx).Model(&StockOpnameModel{})

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("(opname_number ILIKE ? OR notes ILIKE ?)", like, like)
	}
	if filter.Status != nil {
		query = query.Scopes(gormscope.FilterExact("status", filter.Status))
	}
	if filter.DateFrom != nil {
		query = query.Where("opname_date >= ?", *filter.DateFrom)
	}
	if filter.DateTo != nil {
		query = query.Where("opname_date <= ?", *filter.DateTo)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []StockOpnameModel
	if err := query.Order("created_at DESC").Scopes(params.Paginate()).Find(&models).Error; err != nil {
		return nil, 0, err
	}

	items := make([]*domain.StockOpname, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, total, nil
}

func (r *stockOpnameRepository) Create(ctx context.Context, opname *domain.StockOpname, items []*domain.StockOpnameItem) error {
	db := r.getDB(ctx)
	if err := db.Create(FromStockOpnameDomain(opname)).Error; err != nil {
		return err
	}
	if len(items) > 0 {
		itemModels := make([]StockOpnameItemModel, len(items))
		for i, item := range items {
			itemModels[i] = *FromStockOpnameItemDomain(item)
		}
		if err := db.CreateInBatches(&itemModels, 100).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *stockOpnameRepository) Update(ctx context.Context, opname *domain.StockOpname) error {
	return r.getDB(ctx).Model(&StockOpnameModel{}).
		Where("id = ?", opname.ID).
		Updates(map[string]any{
			"notes":            opname.Notes,
			"status":           string(opname.Status),
			"submitted_by":     opname.SubmittedBy,
			"submitted_at":     opname.SubmittedAt,
			"approved_by":      opname.ApprovedBy,
			"approved_at":      opname.ApprovedAt,
			"rejection_reason": opname.RejectionReason,
			"updated_at":       opname.UpdatedAt,
		}).Error
}

func (r *stockOpnameRepository) GetItemsByOpnameID(ctx context.Context, opnameID string) ([]*domain.StockOpnameItem, error) {
	var models []StockOpnameItemModel
	if err := r.getDB(ctx).Where("opname_id = ?", opnameID).Order("material_id ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]*domain.StockOpnameItem, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

func (r *stockOpnameRepository) CountItemsByOpnameIDs(ctx context.Context, opnameIDs []string) (map[string]int64, error) {
	result := make(map[string]int64, len(opnameIDs))
	if len(opnameIDs) == 0 {
		return result, nil
	}
	type row struct {
		OpnameID string `gorm:"column:opname_id"`
		Count    int64  `gorm:"column:cnt"`
	}
	var rows []row
	err := r.getDB(ctx).Model(&StockOpnameItemModel{}).
		Select("opname_id, COUNT(*) AS cnt").
		Where("opname_id IN ?", opnameIDs).
		Group("opname_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		result[r.OpnameID] = r.Count
	}
	return result, nil
}

func (r *stockOpnameRepository) UpdateItems(ctx context.Context, items []*domain.StockOpnameItem) error {
	if len(items) == 0 {
		return nil
	}
	models := make([]StockOpnameItemModel, len(items))
	for i, item := range items {
		models[i] = *FromStockOpnameItemDomain(item)
	}
	return r.getDB(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"physical_qty", "diff_qty", "notes", "updated_at"}),
	}).Create(&models).Error
}

func (r *stockOpnameRepository) CountByMonth(ctx context.Context, year int, month time.Month) (int64, error) {
	start := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	var count int64
	err := r.getDB(ctx).Model(&StockOpnameModel{}).
		Where("created_at >= ? AND created_at < ?", start, end).
		Count(&count).Error
	return count, err
}
