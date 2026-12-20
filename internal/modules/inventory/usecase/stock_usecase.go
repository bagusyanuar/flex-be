package usecase

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/inventory/domain"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

// StockUsecase handles stock balance queries, immutable ledger queries, and atomic stock mutations.
type StockUsecase struct {
	stockRepo      domain.StockRepository
	ledgerRepo     domain.StockLedgerRepository
	materialReader domain.MaterialReader
	uomReader      domain.UoMReader
	txManager      trx.Manager
	log            *zap.Logger
}

// NewStockUsecase creates a new StockUsecase instance.
func NewStockUsecase(
	stockRepo domain.StockRepository,
	ledgerRepo domain.StockLedgerRepository,
	materialReader domain.MaterialReader,
	uomReader domain.UoMReader,
	txManager trx.Manager,
	log *zap.Logger,
) *StockUsecase {
	return &StockUsecase{
		stockRepo:      stockRepo,
		ledgerRepo:     ledgerRepo,
		materialReader: materialReader,
		uomReader:      uomReader,
		txManager:      txManager,
		log:            log,
	}
}

// HasMaterialTransactions implements material/domain.MaterialTransactionChecker.
func (uc *StockUsecase) HasMaterialTransactions(ctx context.Context, materialID string) (bool, error) {
	return uc.ledgerRepo.HasMaterialLedgers(ctx, materialID)
}

// ListStocks returns paginated stock balances enriched with material, product, and base UoM metadata.
func (uc *StockUsecase) ListStocks(ctx context.Context, filter domain.StockFilter, params response.PaginationParams) ([]StockBalanceView, int64, error) {
	var matchingMaterialIDs []string
	if filter.Search != "" || filter.CategoryID != nil || filter.BrandID != nil {
		ids, err := uc.materialReader.SearchMaterialIDs(ctx, filter.Search, filter.CategoryID, filter.BrandID)
		if err != nil {
			return nil, 0, err
		}
		matchingMaterialIDs = ids
		if len(matchingMaterialIDs) == 0 {
			return []StockBalanceView{}, 0, nil
		}
	}

	if filter.LowStockOnly {
		return uc.listLowStocks(ctx, matchingMaterialIDs, params)
	}

	stocks, total, err := uc.stockRepo.List(ctx, matchingMaterialIDs, false, params)
	if err != nil {
		return nil, 0, err
	}
	views, err := uc.enrichStockViews(ctx, stocks)
	if err != nil {
		return nil, 0, err
	}
	return views, total, nil
}

func (uc *StockUsecase) listLowStocks(ctx context.Context, matchingMaterialIDs []string, params response.PaginationParams) ([]StockBalanceView, int64, error) {
	allStocks, err := uc.stockRepo.ListBalances(ctx, matchingMaterialIDs)
	if err != nil {
		return nil, 0, err
	}
	if len(allStocks) == 0 {
		return []StockBalanceView{}, 0, nil
	}

	matIDs := make([]string, len(allStocks))
	for i, s := range allStocks {
		matIDs[i] = s.MaterialID
	}
	matMap, err := uc.fetchMaterialMap(ctx, matIDs)
	if err != nil {
		return nil, 0, err
	}

	lowStocks := make([]*domain.Stock, 0)
	for _, s := range allStocks {
		mat, ok := matMap[s.MaterialID]
		if !ok {
			continue
		}
		if s.QtyOnHand.LessThanOrEqual(mat.MinStock) {
			lowStocks = append(lowStocks, s)
		}
	}

	total := int64(len(lowStocks))
	start := (params.Page - 1) * params.PerPage
	if start >= len(lowStocks) {
		return []StockBalanceView{}, total, nil
	}
	end := start + params.PerPage
	if end > len(lowStocks) {
		end = len(lowStocks)
	}

	views, err := uc.enrichStockViews(ctx, lowStocks[start:end])
	if err != nil {
		return nil, 0, err
	}
	return views, total, nil
}

// GetStockByMaterialID returns the stock balance detail for a single material SKU.
func (uc *StockUsecase) GetStockByMaterialID(ctx context.Context, materialID string) (*StockBalanceDetailView, error) {
	mat, err := uc.materialReader.GetMaterialByID(ctx, materialID)
	if err != nil {
		return nil, err
	}
	if mat == nil {
		return nil, domain.ErrMaterialNotFound
	}

	stock, err := uc.stockRepo.GetByMaterialID(ctx, materialID)
	if err != nil {
		if !errors.Is(err, domain.ErrStockNotFound) {
			return nil, err
		}
		stock = &domain.Stock{
			MaterialID: materialID,
			QtyOnHand:  decimal.Zero,
			UpdatedAt:  time.Now(),
		}
	}

	views, err := uc.enrichStockViews(ctx, []*domain.Stock{stock})
	if err != nil {
		return nil, err
	}
	if len(views) == 0 {
		return nil, domain.ErrMaterialNotFound
	}

	convs, err := uc.materialReader.GetConversionsByMaterialID(ctx, materialID)
	if err != nil {
		return nil, err
	}

	uomIDs := make([]string, 0, len(convs))
	for _, c := range convs {
		uomIDs = append(uomIDs, c.UoMID)
	}
	uoms, err := uc.uomReader.GetUoMsByIDs(ctx, uomIDs)
	if err != nil {
		return nil, err
	}
	uomMap := make(map[string]*domain.UoMSummary, len(uoms))
	for _, u := range uoms {
		uomMap[u.ID] = u
	}

	convViews := make([]UoMConversionView, 0, len(convs))
	for _, c := range convs {
		code := ""
		if u, ok := uomMap[c.UoMID]; ok {
			code = u.Code
		}
		convViews = append(convViews, UoMConversionView{
			UoMID:            c.UoMID,
			UoMCode:          code,
			ConversionFactor: c.ConversionFactor,
		})
	}

	return &StockBalanceDetailView{
		StockBalanceView: views[0],
		UoMConversions:   convViews,
	}, nil
}

// ListLedgers returns paginated immutable stock ledger entries enriched with material and UoM metadata.
func (uc *StockUsecase) ListLedgers(ctx context.Context, filter domain.StockLedgerFilter, params response.PaginationParams) ([]StockLedgerView, int64, error) {
	entries, total, err := uc.ledgerRepo.List(ctx, filter, params)
	if err != nil {
		return nil, 0, err
	}
	if len(entries) == 0 {
		return []StockLedgerView{}, total, nil
	}

	matIDSet := make(map[string]struct{}, len(entries))
	uomIDSet := make(map[string]struct{}, len(entries)*2)
	for _, e := range entries {
		matIDSet[e.MaterialID] = struct{}{}
		uomIDSet[e.UoMID] = struct{}{}
		uomIDSet[e.BaseUoMID] = struct{}{}
	}

	matMap, err := uc.fetchMaterialMap(ctx, mapKeys(matIDSet))
	if err != nil {
		return nil, 0, err
	}
	uomMap, err := uc.fetchUoMMap(ctx, mapKeys(uomIDSet))
	if err != nil {
		return nil, 0, err
	}

	views := make([]StockLedgerView, len(entries))
	for i, e := range entries {
		sku, variantName := "", ""
		if m, ok := matMap[e.MaterialID]; ok {
			sku = m.SKU
			variantName = m.VariantName
		}
		uomCode, baseUoMCode := "", ""
		if u, ok := uomMap[e.UoMID]; ok {
			uomCode = u.Code
		}
		if u, ok := uomMap[e.BaseUoMID]; ok {
			baseUoMCode = u.Code
		}

		views[i] = StockLedgerView{
			ID:               e.ID,
			MaterialID:       e.MaterialID,
			SKU:              sku,
			VariantName:      variantName,
			MovementType:     e.MovementType,
			ReferenceType:    e.ReferenceType,
			ReferenceID:      e.ReferenceID,
			ReferenceNumber:  e.ReferenceNumber,
			UoMID:            e.UoMID,
			UoMCode:          uomCode,
			QtyInput:         e.QtyInput,
			ConversionFactor: e.ConversionFactor,
			BaseUoMID:        e.BaseUoMID,
			BaseUoMCode:      baseUoMCode,
			QtyChange:        e.QtyChange,
			BalanceBefore:    e.BalanceBefore,
			BalanceAfter:     e.BalanceAfter,
			Notes:            e.Notes,
			CreatedBy:        e.CreatedBy,
			CreatedAt:        e.CreatedAt,
		}
	}
	return views, total, nil
}

// RecordMovements atomically executes one or more stock mutations inside a single database transaction.
// Inputs are sorted by MaterialID before locking rows via SELECT ... FOR UPDATE to prevent deadlocks.
// Material and UoM metadata are batch-prefetched before acquiring row locks to minimize lock hold time.
func (uc *StockUsecase) RecordMovements(ctx context.Context, inputs []RecordStockMovementInput) error {
	if len(inputs) == 0 {
		return nil
	}

	matIDSet := make(map[string]struct{}, len(inputs))
	uomIDSet := make(map[string]struct{}, len(inputs))
	for _, in := range inputs {
		if !in.MovementType.IsValid() {
			return domain.ErrInvalidMovementType
		}
		if in.QtyInput.LessThanOrEqual(decimal.Zero) {
			return domain.ErrInvalidQuantity
		}
		matIDSet[in.MaterialID] = struct{}{}
		uomIDSet[in.UoMID] = struct{}{}
	}

	matIDs := mapKeys(matIDSet)
	matMap, err := uc.fetchMaterialMap(ctx, matIDs)
	if err != nil {
		return err
	}
	for _, matID := range matIDs {
		if _, ok := matMap[matID]; !ok {
			return domain.ErrMaterialNotFound
		}
	}
	uomMap, err := uc.fetchUoMMap(ctx, mapKeys(uomIDSet))
	if err != nil {
		return err
	}

	convs, err := uc.materialReader.GetConversionsByMaterialIDs(ctx, matIDs)
	if err != nil {
		return err
	}
	convMap := make(map[string][]*domain.ConversionSummary, len(matMap))
	for _, c := range convs {
		convMap[c.MaterialID] = append(convMap[c.MaterialID], c)
	}

	sorted := make([]RecordStockMovementInput, len(inputs))
	copy(sorted, inputs)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].MaterialID < sorted[j].MaterialID
	})

	return uc.txManager.Execute(ctx, func(txCtx context.Context) error {
		for _, in := range sorted {
			if err := uc.applySingleMovement(txCtx, in, matMap, uomMap, convMap); err != nil {
				return err
			}
		}
		return nil
	})
}

func (uc *StockUsecase) applySingleMovement(
	ctx context.Context,
	in RecordStockMovementInput,
	matMap map[string]*domain.MaterialSummary,
	uomMap map[string]*domain.UoMSummary,
	convMap map[string][]*domain.ConversionSummary,
) error {
	mat, ok := matMap[in.MaterialID]
	if !ok {
		return domain.ErrMaterialNotFound
	}
	uom, ok := uomMap[in.UoMID]
	if !ok {
		return domain.ErrUoMNotFound
	}
	if !uom.AllowDecimal && !in.QtyInput.Equal(in.QtyInput.Truncate(0)) {
		return domain.ErrDecimalNotAllowed
	}

	factor := decimal.NewFromInt(1)
	if in.UoMID != mat.BaseUoMID {
		found := false
		for _, c := range convMap[in.MaterialID] {
			if c.UoMID == in.UoMID && c.ConversionFactor.GreaterThan(decimal.Zero) {
				factor = c.ConversionFactor
				found = true
				break
			}
		}
		if !found {
			return domain.ErrInvalidUoMConversion
		}
	}

	qtyBase := in.QtyInput.Mul(factor)
	qtyChange := qtyBase
	if isOutgoingMovement(in.MovementType) {
		qtyChange = qtyBase.Neg()
	}

	stock, err := uc.stockRepo.GetOrCreateForUpdate(ctx, in.MaterialID)
	if err != nil {
		return err
	}

	balanceBefore := stock.QtyOnHand
	balanceAfter := balanceBefore.Add(qtyChange)
	if balanceAfter.IsNegative() {
		return domain.ErrInsufficientStock
	}

	stock.QtyOnHand = balanceAfter
	stock.UpdatedAt = time.Now()
	if err := uc.stockRepo.UpdateQty(ctx, stock); err != nil {
		return err
	}

	ledger := domain.NewStockLedger(
		in.MaterialID,
		in.MovementType,
		in.ReferenceType,
		in.ReferenceID,
		in.ReferenceNumber,
		in.UoMID,
		in.QtyInput,
		factor,
		mat.BaseUoMID,
		qtyChange,
		balanceBefore,
		balanceAfter,
		in.Notes,
		in.CreatedBy,
	)
	return uc.ledgerRepo.Create(ctx, ledger)
}

func (uc *StockUsecase) resolveMaterialAndConversion(ctx context.Context, materialID, uomID string, qty decimal.Decimal) (*domain.MaterialSummary, decimal.Decimal, error) {
	mat, err := uc.materialReader.GetMaterialByID(ctx, materialID)
	if err != nil {
		return nil, decimal.Zero, err
	}
	if mat == nil {
		return nil, decimal.Zero, domain.ErrMaterialNotFound
	}

	uom, err := uc.uomReader.GetUoMByID(ctx, uomID)
	if err != nil {
		return nil, decimal.Zero, err
	}
	if uom == nil {
		return nil, decimal.Zero, domain.ErrUoMNotFound
	}

	if !uom.AllowDecimal && !qty.Equal(qty.Truncate(0)) {
		return nil, decimal.Zero, domain.ErrDecimalNotAllowed
	}

	if uomID == mat.BaseUoMID {
		return mat, decimal.NewFromInt(1), nil
	}

	convs, err := uc.materialReader.GetConversionsByMaterialID(ctx, materialID)
	if err != nil {
		return nil, decimal.Zero, err
	}
	for _, c := range convs {
		if c.UoMID == uomID && c.ConversionFactor.GreaterThan(decimal.Zero) {
			return mat, c.ConversionFactor, nil
		}
	}
	return nil, decimal.Zero, domain.ErrInvalidUoMConversion
}

func isOutgoingMovement(mt domain.MovementType) bool {
	switch mt {
	case domain.MovementSalesOut, domain.MovementPurchaseVoid, domain.MovementAdjustmentOut:
		return true
	default:
		return false
	}
}

func (uc *StockUsecase) enrichStockViews(ctx context.Context, stocks []*domain.Stock) ([]StockBalanceView, error) {
	if len(stocks) == 0 {
		return []StockBalanceView{}, nil
	}

	matIDs := make([]string, len(stocks))
	for i, s := range stocks {
		matIDs[i] = s.MaterialID
	}

	matMap, err := uc.fetchMaterialMap(ctx, matIDs)
	if err != nil {
		return nil, err
	}

	prodIDSet := make(map[string]struct{}, len(matMap))
	uomIDSet := make(map[string]struct{}, len(matMap))
	for _, m := range matMap {
		prodIDSet[m.ProductID] = struct{}{}
		uomIDSet[m.BaseUoMID] = struct{}{}
	}

	prodMap, err := uc.fetchProductMap(ctx, mapKeys(prodIDSet))
	if err != nil {
		return nil, err
	}
	uomMap, err := uc.fetchUoMMap(ctx, mapKeys(uomIDSet))
	if err != nil {
		return nil, err
	}

	views := make([]StockBalanceView, 0, len(stocks))
	for _, s := range stocks {
		mat, ok := matMap[s.MaterialID]
		if !ok {
			continue
		}
		prodName := ""
		if p, ok := prodMap[mat.ProductID]; ok {
			prodName = p.Name
		}
		baseUoMCode := ""
		if u, ok := uomMap[mat.BaseUoMID]; ok {
			baseUoMCode = u.Code
		}

		views = append(views, StockBalanceView{
			MaterialID:  s.MaterialID,
			SKU:         mat.SKU,
			ProductName: prodName,
			VariantName: mat.VariantName,
			BaseUoMID:   mat.BaseUoMID,
			BaseUoMCode: baseUoMCode,
			QtyOnHand:   s.QtyOnHand,
			MinStock:    mat.MinStock,
			IsLowStock:  s.QtyOnHand.LessThanOrEqual(mat.MinStock),
			UpdatedAt:   s.UpdatedAt,
		})
	}
	return views, nil
}

func (uc *StockUsecase) fetchMaterialMap(ctx context.Context, ids []string) (map[string]*domain.MaterialSummary, error) {
	items, err := uc.materialReader.GetMaterialsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	res := make(map[string]*domain.MaterialSummary, len(items))
	for _, item := range items {
		res[item.ID] = item
	}
	return res, nil
}

func (uc *StockUsecase) fetchProductMap(ctx context.Context, ids []string) (map[string]*domain.ProductSummary, error) {
	if len(ids) == 0 {
		return map[string]*domain.ProductSummary{}, nil
	}
	items, err := uc.materialReader.GetProductsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	res := make(map[string]*domain.ProductSummary, len(items))
	for _, item := range items {
		res[item.ID] = item
	}
	return res, nil
}

func (uc *StockUsecase) fetchUoMMap(ctx context.Context, ids []string) (map[string]*domain.UoMSummary, error) {
	if len(ids) == 0 {
		return map[string]*domain.UoMSummary{}, nil
	}
	items, err := uc.uomReader.GetUoMsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	res := make(map[string]*domain.UoMSummary, len(items))
	for _, item := range items {
		res[item.ID] = item
	}
	return res, nil
}

func mapKeys(set map[string]struct{}) []string {
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	return keys
}
