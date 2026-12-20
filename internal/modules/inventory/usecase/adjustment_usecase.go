package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/inventory/domain"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

// StockAdjustmentUsecase handles manual stock adjustment workflows.
type StockAdjustmentUsecase struct {
	adjRepo        domain.StockAdjustmentRepository
	stockUC        *StockUsecase
	materialReader domain.MaterialReader
	uomReader      domain.UoMReader
	txManager      trx.Manager
	log            *zap.Logger
}

// NewStockAdjustmentUsecase creates a new StockAdjustmentUsecase instance.
func NewStockAdjustmentUsecase(
	adjRepo domain.StockAdjustmentRepository,
	stockUC *StockUsecase,
	materialReader domain.MaterialReader,
	uomReader domain.UoMReader,
	txManager trx.Manager,
	log *zap.Logger,
) *StockAdjustmentUsecase {
	return &StockAdjustmentUsecase{
		adjRepo:        adjRepo,
		stockUC:        stockUC,
		materialReader: materialReader,
		uomReader:      uomReader,
		txManager:      txManager,
		log:            log,
	}
}

// List returns paginated stock adjustments enriched with material and UoM metadata.
func (uc *StockAdjustmentUsecase) List(ctx context.Context, filter domain.StockAdjustmentFilter, params response.PaginationParams) ([]StockAdjustmentView, int64, error) {
	items, total, err := uc.adjRepo.List(ctx, filter, params)
	if err != nil {
		return nil, 0, err
	}
	views, err := uc.enrichAdjustments(ctx, items)
	if err != nil {
		return nil, 0, err
	}
	return views, total, nil
}

// GetByID returns a single stock adjustment by ID.
func (uc *StockAdjustmentUsecase) GetByID(ctx context.Context, id string) (*StockAdjustmentView, error) {
	adj, err := uc.adjRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	views, err := uc.enrichAdjustments(ctx, []*domain.StockAdjustment{adj})
	if err != nil {
		return nil, err
	}
	return &views[0], nil
}

// Create creates a new DRAFT stock adjustment request after validating material, UoM, and conversion rules.
func (uc *StockAdjustmentUsecase) Create(ctx context.Context, userID string, input CreateStockAdjustmentInput) (*StockAdjustmentView, error) {
	if !input.Direction.IsValid() || !input.Reason.IsValid() {
		return nil, domain.ErrInvalidAdjustmentState
	}
	if input.QtyInput.LessThanOrEqual(decimal.Zero) {
		return nil, domain.ErrInvalidQuantity
	}

	if _, _, err := uc.stockUC.resolveMaterialAndConversion(ctx, input.MaterialID, input.UoMID, input.QtyInput); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	var createdID string
	for attempt := 0; attempt < 5; attempt++ {
		count, err := uc.adjRepo.CountByMonth(ctx, now.Year(), now.Month())
		if err != nil {
			return nil, err
		}
		number := fmt.Sprintf("ADJ-%s-%04d", now.Format("200601"), count+1+int64(attempt))

		adj := domain.NewStockAdjustment(
			number,
			input.MaterialID,
			input.Direction,
			input.UoMID,
			input.QtyInput,
			input.Reason,
			input.Notes,
			userID,
		)

		if err := uc.adjRepo.Create(ctx, adj); err != nil {
			if strings.Contains(err.Error(), "uq_stock_adjustments_number") || strings.Contains(err.Error(), "duplicate key") {
				continue
			}
			return nil, err
		}
		createdID = adj.ID
		break
	}
	if createdID == "" {
		return nil, fmt.Errorf("failed to generate unique adjustment number")
	}

	return uc.GetByID(ctx, createdID)
}

// Approve transitions a DRAFT adjustment to APPROVED and posts the stock mutation to stocks & stock_ledgers.
func (uc *StockAdjustmentUsecase) Approve(ctx context.Context, id, approverID string) (*StockAdjustmentView, error) {
	err := uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		adj, err := uc.adjRepo.GetByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if adj.Status != domain.AdjustmentStatusDraft {
			return domain.ErrInvalidAdjustmentState
		}

		movementType := domain.MovementAdjustmentIn
		if adj.Direction == domain.AdjustmentOut {
			movementType = domain.MovementAdjustmentOut
		}

		err = uc.stockUC.RecordMovements(txCtx, []RecordStockMovementInput{
			{
				MaterialID:      adj.MaterialID,
				MovementType:    movementType,
				ReferenceType:   domain.ReferenceAdjustment,
				ReferenceID:     adj.ID,
				ReferenceNumber: adj.AdjustmentNumber,
				UoMID:           adj.UoMID,
				QtyInput:        adj.QtyInput,
				Notes:           adj.Notes,
				CreatedBy:       approverID,
			},
		})
		if err != nil {
			return err
		}

		now := time.Now()
		adj.Status = domain.AdjustmentStatusApproved
		adj.ApprovedBy = &approverID
		adj.ApprovedAt = &now
		adj.UpdatedAt = now
		return uc.adjRepo.Update(txCtx, adj)
	})
	if err != nil {
		return nil, err
	}

	return uc.GetByID(ctx, id)
}

// Reject transitions a DRAFT adjustment to REJECTED without mutating stock.
func (uc *StockAdjustmentUsecase) Reject(ctx context.Context, id, approverID string, reason *string) (*StockAdjustmentView, error) {
	err := uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		adj, err := uc.adjRepo.GetByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if adj.Status != domain.AdjustmentStatusDraft {
			return domain.ErrInvalidAdjustmentState
		}

		now := time.Now()
		adj.Status = domain.AdjustmentStatusRejected
		adj.ApprovedBy = &approverID
		adj.ApprovedAt = &now
		adj.RejectionReason = reason
		adj.UpdatedAt = now
		return uc.adjRepo.Update(txCtx, adj)
	})
	if err != nil {
		return nil, err
	}

	return uc.GetByID(ctx, id)
}

func (uc *StockAdjustmentUsecase) enrichAdjustments(ctx context.Context, items []*domain.StockAdjustment) ([]StockAdjustmentView, error) {
	if len(items) == 0 {
		return []StockAdjustmentView{}, nil
	}

	matIDSet := make(map[string]struct{}, len(items))
	uomIDSet := make(map[string]struct{}, len(items))
	for _, item := range items {
		matIDSet[item.MaterialID] = struct{}{}
		uomIDSet[item.UoMID] = struct{}{}
	}

	matMap, err := uc.stockUC.fetchMaterialMap(ctx, mapKeys(matIDSet))
	if err != nil {
		return nil, err
	}
	uomMap, err := uc.stockUC.fetchUoMMap(ctx, mapKeys(uomIDSet))
	if err != nil {
		return nil, err
	}

	views := make([]StockAdjustmentView, len(items))
	for i, item := range items {
		sku, variantName, uomCode := "", "", ""
		if m, ok := matMap[item.MaterialID]; ok {
			sku = m.SKU
			variantName = m.VariantName
		}
		if u, ok := uomMap[item.UoMID]; ok {
			uomCode = u.Code
		}
		views[i] = StockAdjustmentView{
			ID:               item.ID,
			AdjustmentNumber: item.AdjustmentNumber,
			MaterialID:       item.MaterialID,
			SKU:              sku,
			VariantName:      variantName,
			Direction:        item.Direction,
			UoMID:            item.UoMID,
			UoMCode:          uomCode,
			QtyInput:         item.QtyInput,
			Reason:           item.Reason,
			Notes:            item.Notes,
			Status:           item.Status,
			CreatedBy:        item.CreatedBy,
			ApprovedBy:       item.ApprovedBy,
			ApprovedAt:       item.ApprovedAt,
			RejectionReason:  item.RejectionReason,
			CreatedAt:        item.CreatedAt,
			UpdatedAt:        item.UpdatedAt,
		}
	}
	return views, nil
}
