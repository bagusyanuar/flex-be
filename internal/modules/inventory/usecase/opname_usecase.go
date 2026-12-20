package usecase

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/inventory/domain"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

// StockOpnameUsecase handles periodic physical stock count (opname) workflows.
type StockOpnameUsecase struct {
	opnameRepo     domain.StockOpnameRepository
	stockRepo      domain.StockRepository
	ledgerRepo     domain.StockLedgerRepository
	stockUC        *StockUsecase
	materialReader domain.MaterialReader
	uomReader      domain.UoMReader
	txManager      trx.Manager
	log            *zap.Logger
}

// NewStockOpnameUsecase creates a new StockOpnameUsecase instance.
func NewStockOpnameUsecase(
	opnameRepo domain.StockOpnameRepository,
	stockRepo domain.StockRepository,
	ledgerRepo domain.StockLedgerRepository,
	stockUC *StockUsecase,
	materialReader domain.MaterialReader,
	uomReader domain.UoMReader,
	txManager trx.Manager,
	log *zap.Logger,
) *StockOpnameUsecase {
	return &StockOpnameUsecase{
		opnameRepo:     opnameRepo,
		stockRepo:      stockRepo,
		ledgerRepo:     ledgerRepo,
		stockUC:        stockUC,
		materialReader: materialReader,
		uomReader:      uomReader,
		txManager:      txManager,
		log:            log,
	}
}

// List returns paginated stock opname sessions.
func (uc *StockOpnameUsecase) List(ctx context.Context, filter domain.StockOpnameFilter, params response.PaginationParams) ([]StockOpnameSummaryView, int64, error) {
	opnames, total, err := uc.opnameRepo.List(ctx, filter, params)
	if err != nil {
		return nil, 0, err
	}
	if len(opnames) == 0 {
		return []StockOpnameSummaryView{}, total, nil
	}

	ids := make([]string, len(opnames))
	for i, o := range opnames {
		ids[i] = o.ID
	}
	counts, err := uc.opnameRepo.CountItemsByOpnameIDs(ctx, ids)
	if err != nil {
		return nil, 0, err
	}

	views := make([]StockOpnameSummaryView, len(opnames))
	for i, o := range opnames {
		views[i] = toOpnameSummaryView(o, counts[o.ID])
	}
	return views, total, nil
}

// GetByID returns a stock opname session with all its line items.
func (uc *StockOpnameUsecase) GetByID(ctx context.Context, id string) (*StockOpnameDetailView, error) {
	opname, err := uc.opnameRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	items, err := uc.opnameRepo.GetItemsByOpnameID(ctx, id)
	if err != nil {
		return nil, err
	}

	matIDs := make([]string, len(items))
	for i, item := range items {
		matIDs[i] = item.MaterialID
	}
	matMap, err := uc.stockUC.fetchMaterialMap(ctx, matIDs)
	if err != nil {
		return nil, err
	}

	uomIDSet := make(map[string]struct{}, len(matMap))
	for _, m := range matMap {
		uomIDSet[m.BaseUoMID] = struct{}{}
	}
	uomMap, err := uc.stockUC.fetchUoMMap(ctx, mapKeys(uomIDSet))
	if err != nil {
		return nil, err
	}

	itemViews := make([]StockOpnameItemView, len(items))
	for i, item := range items {
		sku, variantName, uomCode := "", "", ""
		if m, ok := matMap[item.MaterialID]; ok {
			sku = m.SKU
			variantName = m.VariantName
			if u, ok := uomMap[m.BaseUoMID]; ok {
				uomCode = u.Code
			}
		}
		itemViews[i] = StockOpnameItemView{
			ID:          item.ID,
			MaterialID:  item.MaterialID,
			SKU:         sku,
			VariantName: variantName,
			BaseUoMCode: uomCode,
			SystemQty:   item.SystemQty,
			PhysicalQty: item.PhysicalQty,
			DiffQty:     item.DiffQty,
			Notes:       item.Notes,
		}
	}

	return &StockOpnameDetailView{
		StockOpnameSummaryView: toOpnameSummaryView(opname, int64(len(items))),
		Items:                  itemViews,
	}, nil
}

// Create creates a DRAFT stock opname session and snapshots system_qty for all selected materials.
func (uc *StockOpnameUsecase) Create(ctx context.Context, userID string, input CreateStockOpnameInput) (*StockOpnameDetailView, error) {
	uniqueIDs := dedupeStrings(input.MaterialIDs)
	if len(uniqueIDs) == 0 {
		return nil, domain.ErrEmptyOpnameItems
	}

	matMap, err := uc.stockUC.fetchMaterialMap(ctx, uniqueIDs)
	if err != nil {
		return nil, err
	}
	if len(matMap) != len(uniqueIDs) {
		return nil, domain.ErrMaterialNotFound
	}

	stocks, err := uc.stockRepo.GetByMaterialIDs(ctx, uniqueIDs)
	if err != nil {
		return nil, err
	}
	stockMap := make(map[string]decimal.Decimal, len(stocks))
	for _, s := range stocks {
		stockMap[s.MaterialID] = s.QtyOnHand
	}

	now := time.Now().UTC()
	var createdID string
	for attempt := 0; attempt < 5; attempt++ {
		count, err := uc.opnameRepo.CountByMonth(ctx, now.Year(), now.Month())
		if err != nil {
			return nil, err
		}
		number := fmt.Sprintf("OPN-%s-%04d", now.Format("200601"), count+1+int64(attempt))

		opname := domain.NewStockOpname(number, input.OpnameDate, input.Notes, userID)
		items := make([]*domain.StockOpnameItem, len(uniqueIDs))
		for i, matID := range uniqueIDs {
			sysQty := stockMap[matID] // defaults to decimal.Zero if absent
			items[i] = domain.NewStockOpnameItem(opname.ID, matID, sysQty)
		}

		if err := uc.opnameRepo.Create(ctx, opname, items); err != nil {
			if strings.Contains(err.Error(), "uq_stock_opnames_number") || strings.Contains(err.Error(), "duplicate key") {
				continue
			}
			return nil, err
		}
		createdID = opname.ID
		break
	}
	if createdID == "" {
		return nil, fmt.Errorf("failed to generate unique opname number")
	}
	return uc.GetByID(ctx, createdID)
}

// Update updates physical_qty counts on a DRAFT stock opname session.
func (uc *StockOpnameUsecase) Update(ctx context.Context, id string, input UpdateStockOpnameInput) (*StockOpnameDetailView, error) {
	err := uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		opname, err := uc.opnameRepo.GetByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if opname.Status != domain.OpnameStatusDraft {
			return domain.ErrInvalidOpnameState
		}

		items, err := uc.opnameRepo.GetItemsByOpnameID(txCtx, id)
		if err != nil {
			return err
		}
		itemMap := make(map[string]*domain.StockOpnameItem, len(items))
		matIDs := make([]string, len(items))
		for i, item := range items {
			itemMap[item.MaterialID] = item
			matIDs[i] = item.MaterialID
		}

		matMap, err := uc.stockUC.fetchMaterialMap(txCtx, matIDs)
		if err != nil {
			return err
		}
		uomIDSet := make(map[string]struct{}, len(matMap))
		for _, m := range matMap {
			uomIDSet[m.BaseUoMID] = struct{}{}
		}
		uomMap, err := uc.stockUC.fetchUoMMap(txCtx, mapKeys(uomIDSet))
		if err != nil {
			return err
		}

		now := time.Now()
		toUpdate := make([]*domain.StockOpnameItem, 0, len(input.Items))
		for _, inItem := range input.Items {
			existing, ok := itemMap[inItem.MaterialID]
			if !ok {
				return domain.ErrMaterialNotFound
			}
			if inItem.PhysicalQty.IsNegative() {
				return domain.ErrInvalidQuantity
			}
			if mat, ok := matMap[inItem.MaterialID]; ok {
				if u, ok := uomMap[mat.BaseUoMID]; ok && !u.AllowDecimal && !inItem.PhysicalQty.Equal(inItem.PhysicalQty.Truncate(0)) {
					return domain.ErrDecimalNotAllowed
				}
			}

			existing.PhysicalQty = inItem.PhysicalQty
			existing.DiffQty = inItem.PhysicalQty.Sub(existing.SystemQty)
			existing.Notes = inItem.Notes
			existing.UpdatedAt = now
			toUpdate = append(toUpdate, existing)
		}

		if err := uc.opnameRepo.UpdateItems(txCtx, toUpdate); err != nil {
			return err
		}

		opname.Notes = input.Notes
		opname.UpdatedAt = now
		return uc.opnameRepo.Update(txCtx, opname)
	})
	if err != nil {
		return nil, err
	}
	return uc.GetByID(ctx, id)
}

// Submit transitions a DRAFT stock opname to SUBMITTED for manager approval.
func (uc *StockOpnameUsecase) Submit(ctx context.Context, id, userID string) (*StockOpnameDetailView, error) {
	err := uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		opname, err := uc.opnameRepo.GetByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if opname.Status != domain.OpnameStatusDraft {
			return domain.ErrInvalidOpnameState
		}

		now := time.Now()
		opname.Status = domain.OpnameStatusSubmitted
		opname.SubmittedBy = &userID
		opname.SubmittedAt = &now
		opname.UpdatedAt = now
		return uc.opnameRepo.Update(txCtx, opname)
	})
	if err != nil {
		return nil, err
	}
	return uc.GetByID(ctx, id)
}

// Approve transitions a SUBMITTED opname to APPROVED and posts all non-zero variances to stocks & stock_ledgers.
func (uc *StockOpnameUsecase) Approve(ctx context.Context, id, approverID string) (*StockOpnameDetailView, error) {
	err := uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		opname, err := uc.opnameRepo.GetByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if opname.Status != domain.OpnameStatusSubmitted {
			return domain.ErrInvalidOpnameState
		}

		items, err := uc.opnameRepo.GetItemsByOpnameID(txCtx, id)
		if err != nil {
			return err
		}

		// Sort items by MaterialID before locking stocks to prevent deadlocks
		sort.Slice(items, func(i, j int) bool {
			return items[i].MaterialID < items[j].MaterialID
		})

		matIDs := make([]string, len(items))
		for i, item := range items {
			matIDs[i] = item.MaterialID
		}
		matMap, err := uc.stockUC.fetchMaterialMap(txCtx, matIDs)
		if err != nil {
			return err
		}

		one := decimal.NewFromInt(1)
		now := time.Now()

		for _, item := range items {
			if item.DiffQty.IsZero() {
				continue
			}
			mat, ok := matMap[item.MaterialID]
			if !ok {
				return domain.ErrMaterialNotFound
			}

			stock, err := uc.stockRepo.GetOrCreateForUpdate(txCtx, item.MaterialID)
			if err != nil {
				return err
			}

			balanceBefore := stock.QtyOnHand
			balanceAfter := balanceBefore.Add(item.DiffQty)
			if balanceAfter.IsNegative() {
				return domain.ErrInsufficientStock
			}

			stock.QtyOnHand = balanceAfter
			stock.UpdatedAt = now
			if err := uc.stockRepo.UpdateQty(txCtx, stock); err != nil {
				return err
			}

			ledger := domain.NewStockLedger(
				item.MaterialID,
				domain.MovementOpname,
				domain.ReferenceOpname,
				opname.ID,
				opname.OpnameNumber,
				mat.BaseUoMID,
				item.DiffQty.Abs(),
				one,
				mat.BaseUoMID,
				item.DiffQty,
				balanceBefore,
				balanceAfter,
				item.Notes,
				approverID,
			)
			if err := uc.ledgerRepo.Create(txCtx, ledger); err != nil {
				return err
			}
		}

		opname.Status = domain.OpnameStatusApproved
		opname.ApprovedBy = &approverID
		opname.ApprovedAt = &now
		opname.UpdatedAt = now
		return uc.opnameRepo.Update(txCtx, opname)
	})
	if err != nil {
		return nil, err
	}
	return uc.GetByID(ctx, id)
}

// Reject transitions a SUBMITTED opname to REJECTED without mutating stock.
func (uc *StockOpnameUsecase) Reject(ctx context.Context, id, approverID string, reason *string) (*StockOpnameDetailView, error) {
	err := uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		opname, err := uc.opnameRepo.GetByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if opname.Status != domain.OpnameStatusSubmitted {
			return domain.ErrInvalidOpnameState
		}

		now := time.Now()
		opname.Status = domain.OpnameStatusRejected
		opname.ApprovedBy = &approverID
		opname.ApprovedAt = &now
		opname.RejectionReason = reason
		opname.UpdatedAt = now
		return uc.opnameRepo.Update(txCtx, opname)
	})
	if err != nil {
		return nil, err
	}
	return uc.GetByID(ctx, id)
}

func toOpnameSummaryView(o *domain.StockOpname, itemCount int64) StockOpnameSummaryView {
	return StockOpnameSummaryView{
		ID:              o.ID,
		OpnameNumber:    o.OpnameNumber,
		OpnameDate:      o.OpnameDate,
		Notes:           o.Notes,
		Status:          o.Status,
		ItemCount:       itemCount,
		CreatedBy:       o.CreatedBy,
		SubmittedBy:     o.SubmittedBy,
		SubmittedAt:     o.SubmittedAt,
		ApprovedBy:      o.ApprovedBy,
		ApprovedAt:      o.ApprovedAt,
		RejectionReason: o.RejectionReason,
		CreatedAt:       o.CreatedAt,
		UpdatedAt:       o.UpdatedAt,
	}
}

func dedupeStrings(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			out = append(out, s)
		}
	}
	return out
}
