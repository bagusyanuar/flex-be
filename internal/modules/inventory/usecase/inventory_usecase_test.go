package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/inventory/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/inventory/usecase"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type noopTxManager struct{}

func (m *noopTxManager) Execute(ctx context.Context, fn func(txCtx context.Context) error) error {
	return fn(ctx)
}

type memStockRepo struct {
	stocks map[string]*domain.Stock
}

func newMemStockRepo() *memStockRepo {
	return &memStockRepo{stocks: make(map[string]*domain.Stock)}
}

func (r *memStockRepo) GetByMaterialID(_ context.Context, materialID string) (*domain.Stock, error) {
	s, ok := r.stocks[materialID]
	if !ok {
		return nil, domain.ErrStockNotFound
	}
	cp := *s
	return &cp, nil
}

func (r *memStockRepo) GetByMaterialIDs(_ context.Context, materialIDs []string) ([]*domain.Stock, error) {
	out := make([]*domain.Stock, 0, len(materialIDs))
	for _, id := range materialIDs {
		if s, ok := r.stocks[id]; ok {
			cp := *s
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (r *memStockRepo) GetOrCreateForUpdate(_ context.Context, materialID string) (*domain.Stock, error) {
	s, ok := r.stocks[materialID]
	if !ok {
		s = domain.NewStock(materialID)
		r.stocks[materialID] = s
	}
	cp := *s
	return &cp, nil
}

func (r *memStockRepo) UpdateQty(_ context.Context, stock *domain.Stock) error {
	cp := *stock
	r.stocks[stock.MaterialID] = &cp
	return nil
}

func (r *memStockRepo) List(_ context.Context, materialIDs []string, _ bool, _ response.PaginationParams) ([]*domain.Stock, int64, error) {
	out := make([]*domain.Stock, 0, len(r.stocks))
	for _, s := range r.stocks {
		cp := *s
		out = append(out, &cp)
	}
	return out, int64(len(out)), nil
}

func (r *memStockRepo) ListBalances(_ context.Context, _ []string) ([]*domain.Stock, error) {
	out := make([]*domain.Stock, 0, len(r.stocks))
	for _, s := range r.stocks {
		cp := *s
		out = append(out, &cp)
	}
	return out, nil
}

type memLedgerRepo struct {
	entries []*domain.StockLedger
}

func (r *memLedgerRepo) Create(_ context.Context, entry *domain.StockLedger) error {
	r.entries = append(r.entries, entry)
	return nil
}

func (r *memLedgerRepo) List(_ context.Context, _ domain.StockLedgerFilter, _ response.PaginationParams) ([]*domain.StockLedger, int64, error) {
	return r.entries, int64(len(r.entries)), nil
}

func (r *memLedgerRepo) HasMaterialLedgers(_ context.Context, materialID string) (bool, error) {
	for _, e := range r.entries {
		if e.MaterialID == materialID {
			return true, nil
		}
	}
	return false, nil
}

type memAdjRepo struct {
	items map[string]*domain.StockAdjustment
}

func newMemAdjRepo() *memAdjRepo {
	return &memAdjRepo{items: make(map[string]*domain.StockAdjustment)}
}

func (r *memAdjRepo) GetByID(_ context.Context, id string) (*domain.StockAdjustment, error) {
	a, ok := r.items[id]
	if !ok {
		return nil, domain.ErrAdjustmentNotFound
	}
	cp := *a
	return &cp, nil
}

func (r *memAdjRepo) GetByIDForUpdate(ctx context.Context, id string) (*domain.StockAdjustment, error) {
	return r.GetByID(ctx, id)
}

func (r *memAdjRepo) List(_ context.Context, _ domain.StockAdjustmentFilter, _ response.PaginationParams) ([]*domain.StockAdjustment, int64, error) {
	out := make([]*domain.StockAdjustment, 0, len(r.items))
	for _, a := range r.items {
		cp := *a
		out = append(out, &cp)
	}
	return out, int64(len(out)), nil
}

func (r *memAdjRepo) Create(_ context.Context, adj *domain.StockAdjustment) error {
	cp := *adj
	r.items[adj.ID] = &cp
	return nil
}

func (r *memAdjRepo) Update(_ context.Context, adj *domain.StockAdjustment) error {
	cp := *adj
	r.items[adj.ID] = &cp
	return nil
}

func (r *memAdjRepo) CountByMonth(_ context.Context, _ int, _ time.Month) (int64, error) {
	return int64(len(r.items)), nil
}

type memOpnameRepo struct {
	opnames map[string]*domain.StockOpname
	items   map[string][]*domain.StockOpnameItem
}

func newMemOpnameRepo() *memOpnameRepo {
	return &memOpnameRepo{
		opnames: make(map[string]*domain.StockOpname),
		items:   make(map[string][]*domain.StockOpnameItem),
	}
}

func (r *memOpnameRepo) GetByID(_ context.Context, id string) (*domain.StockOpname, error) {
	o, ok := r.opnames[id]
	if !ok {
		return nil, domain.ErrOpnameNotFound
	}
	cp := *o
	return &cp, nil
}

func (r *memOpnameRepo) GetByIDForUpdate(ctx context.Context, id string) (*domain.StockOpname, error) {
	return r.GetByID(ctx, id)
}

func (r *memOpnameRepo) List(_ context.Context, _ domain.StockOpnameFilter, _ response.PaginationParams) ([]*domain.StockOpname, int64, error) {
	out := make([]*domain.StockOpname, 0, len(r.opnames))
	for _, o := range r.opnames {
		cp := *o
		out = append(out, &cp)
	}
	return out, int64(len(out)), nil
}

func (r *memOpnameRepo) Create(_ context.Context, opname *domain.StockOpname, items []*domain.StockOpnameItem) error {
	cp := *opname
	r.opnames[opname.ID] = &cp
	r.items[opname.ID] = items
	return nil
}

func (r *memOpnameRepo) Update(_ context.Context, opname *domain.StockOpname) error {
	cp := *opname
	r.opnames[opname.ID] = &cp
	return nil
}

func (r *memOpnameRepo) GetItemsByOpnameID(_ context.Context, opnameID string) ([]*domain.StockOpnameItem, error) {
	return r.items[opnameID], nil
}

func (r *memOpnameRepo) CountItemsByOpnameIDs(_ context.Context, opnameIDs []string) (map[string]int64, error) {
	res := make(map[string]int64, len(opnameIDs))
	for _, id := range opnameIDs {
		res[id] = int64(len(r.items[id]))
	}
	return res, nil
}

func (r *memOpnameRepo) UpdateItems(_ context.Context, items []*domain.StockOpnameItem) error {
	for _, item := range items {
		list := r.items[item.OpnameID]
		for i, existing := range list {
			if existing.ID == item.ID {
				list[i] = item
			}
		}
	}
	return nil
}

func (r *memOpnameRepo) CountByMonth(_ context.Context, _ int, _ time.Month) (int64, error) {
	return int64(len(r.opnames)), nil
}

type stubMaterialReader struct {
	materials map[string]*domain.MaterialSummary
	convs     map[string][]*domain.ConversionSummary
}

func (r *stubMaterialReader) GetMaterialByID(_ context.Context, id string) (*domain.MaterialSummary, error) {
	m, ok := r.materials[id]
	if !ok {
		return nil, domain.ErrMaterialNotFound
	}
	return m, nil
}

func (r *stubMaterialReader) GetMaterialsByIDs(_ context.Context, ids []string) ([]*domain.MaterialSummary, error) {
	out := make([]*domain.MaterialSummary, 0, len(ids))
	for _, id := range ids {
		if m, ok := r.materials[id]; ok {
			out = append(out, m)
		}
	}
	return out, nil
}

func (r *stubMaterialReader) SearchMaterialIDs(_ context.Context, _ string, _, _ *string) ([]string, error) {
	out := make([]string, 0, len(r.materials))
	for id := range r.materials {
		out = append(out, id)
	}
	return out, nil
}

func (r *stubMaterialReader) GetProductsByIDs(_ context.Context, _ []string) ([]*domain.ProductSummary, error) {
	return []*domain.ProductSummary{{ID: "prod-1", Name: "Flexi Frontlit"}}, nil
}

func (r *stubMaterialReader) GetConversionsByMaterialID(_ context.Context, materialID string) ([]*domain.ConversionSummary, error) {
	return r.convs[materialID], nil
}

func (r *stubMaterialReader) GetConversionsByMaterialIDs(_ context.Context, materialIDs []string) ([]*domain.ConversionSummary, error) {
	var out []*domain.ConversionSummary
	for _, id := range materialIDs {
		for _, c := range r.convs[id] {
			cp := *c
			cp.MaterialID = id
			out = append(out, &cp)
		}
	}
	return out, nil
}

type stubUoMReader struct {
	uoms map[string]*domain.UoMSummary
}

func (r *stubUoMReader) GetUoMByID(_ context.Context, id string) (*domain.UoMSummary, error) {
	u, ok := r.uoms[id]
	if !ok {
		return nil, domain.ErrUoMNotFound
	}
	return u, nil
}

func (r *stubUoMReader) GetUoMsByIDs(_ context.Context, ids []string) ([]*domain.UoMSummary, error) {
	out := make([]*domain.UoMSummary, 0, len(ids))
	for _, id := range ids {
		if u, ok := r.uoms[id]; ok {
			out = append(out, u)
		}
	}
	return out, nil
}

func newTestFixture() (*usecase.StockUsecase, *usecase.StockAdjustmentUsecase, *usecase.StockOpnameUsecase, *memStockRepo, *memLedgerRepo) {
	stockRepo := newMemStockRepo()
	ledgerRepo := &memLedgerRepo{}
	adjRepo := newMemAdjRepo()
	opnameRepo := newMemOpnameRepo()
	txMgr := &noopTxManager{}
	log := zap.NewNop()

	matReader := &stubMaterialReader{
		materials: map[string]*domain.MaterialSummary{
			"mat-1": {
				ID:          "mat-1",
				ProductID:   "prod-1",
				SKU:         "FLX-280",
				VariantName: "127cm x 50m",
				BaseUoMID:   "uom-roll",
				MinStock:    decimal.NewFromInt(5),
			},
		},
		convs: map[string][]*domain.ConversionSummary{
			"mat-1": {
				{UoMID: "uom-dus", ConversionFactor: decimal.NewFromInt(10)},
			},
		},
	}

	uomReader := &stubUoMReader{
		uoms: map[string]*domain.UoMSummary{
			"uom-roll": {ID: "uom-roll", Code: "ROLL", Name: "Roll", AllowDecimal: false},
			"uom-dus":  {ID: "uom-dus", Code: "DUS", Name: "Dus", AllowDecimal: false},
			"uom-box":  {ID: "uom-box", Code: "BOX", Name: "Box", AllowDecimal: false},
		},
	}

	stockUC := usecase.NewStockUsecase(stockRepo, ledgerRepo, matReader, uomReader, txMgr, log)
	adjUC := usecase.NewStockAdjustmentUsecase(adjRepo, stockUC, matReader, uomReader, txMgr, log)
	opnameUC := usecase.NewStockOpnameUsecase(opnameRepo, stockRepo, ledgerRepo, stockUC, matReader, uomReader, txMgr, log)
	return stockUC, adjUC, opnameUC, stockRepo, ledgerRepo
}

func TestStockUsecase_MultiUoMConversionAndInsufficientStock(t *testing.T) {
	ctx := context.Background()
	stockUC, _, _, stockRepo, ledgerRepo := newTestFixture()

	// Purchase 2 DUS (1 DUS = 10 ROLL) => +20 ROLL
	err := stockUC.RecordMovements(ctx, []usecase.RecordStockMovementInput{
		{
			MaterialID:      "mat-1",
			MovementType:    domain.MovementPurchaseIn,
			ReferenceType:   domain.ReferencePurchase,
			ReferenceID:     "pur-1",
			ReferenceNumber: "PUR-202612-0001",
			UoMID:           "uom-dus",
			QtyInput:        decimal.NewFromInt(2),
			CreatedBy:       "user-1",
		},
	})
	if err != nil {
		t.Fatalf("expected purchase stock-in to succeed, got %v", err)
	}

	if got := stockRepo.stocks["mat-1"].QtyOnHand; !got.Equal(decimal.NewFromInt(20)) {
		t.Fatalf("expected 20 ROLL on hand, got %s", got.String())
	}

	// Sales 3 ROLL => 17 ROLL
	err = stockUC.RecordMovements(ctx, []usecase.RecordStockMovementInput{
		{
			MaterialID:      "mat-1",
			MovementType:    domain.MovementSalesOut,
			ReferenceType:   domain.ReferenceSales,
			ReferenceID:     "sls-1",
			ReferenceNumber: "SLS-202612-0001",
			UoMID:           "uom-roll",
			QtyInput:        decimal.NewFromInt(3),
			CreatedBy:       "user-1",
		},
	})
	if err != nil {
		t.Fatalf("expected sales stock-out to succeed, got %v", err)
	}

	if got := stockRepo.stocks["mat-1"].QtyOnHand; !got.Equal(decimal.NewFromInt(17)) {
		t.Fatalf("expected 17 ROLL on hand, got %s", got.String())
	}
	if len(ledgerRepo.entries) != 2 {
		t.Fatalf("expected 2 ledger entries, got %d", len(ledgerRepo.entries))
	}
	if !ledgerRepo.entries[0].ConversionFactor.Equal(decimal.NewFromInt(10)) {
		t.Fatalf("expected conversion factor snapshot 10, got %s", ledgerRepo.entries[0].ConversionFactor.String())
	}

	// Sales 2 DUS (20 ROLL) when only 17 ROLL left => ErrInsufficientStock
	err = stockUC.RecordMovements(ctx, []usecase.RecordStockMovementInput{
		{
			MaterialID:      "mat-1",
			MovementType:    domain.MovementSalesOut,
			ReferenceType:   domain.ReferenceSales,
			ReferenceID:     "sls-2",
			ReferenceNumber: "SLS-202612-0002",
			UoMID:           "uom-dus",
			QtyInput:        decimal.NewFromInt(2),
			CreatedBy:       "user-1",
		},
	})
	if err != domain.ErrInsufficientStock {
		t.Fatalf("expected ErrInsufficientStock, got %v", err)
	}

	// Decimal qty when allow_decimal=false => ErrDecimalNotAllowed
	err = stockUC.RecordMovements(ctx, []usecase.RecordStockMovementInput{
		{
			MaterialID:      "mat-1",
			MovementType:    domain.MovementPurchaseIn,
			ReferenceType:   domain.ReferencePurchase,
			ReferenceID:     "pur-2",
			ReferenceNumber: "PUR-202612-0002",
			UoMID:           "uom-roll",
			QtyInput:        decimal.RequireFromString("1.5"),
			CreatedBy:       "user-1",
		},
	})
	if err != domain.ErrDecimalNotAllowed {
		t.Fatalf("expected ErrDecimalNotAllowed, got %v", err)
	}

	// Unconfigured UoM conversion => ErrInvalidUoMConversion
	err = stockUC.RecordMovements(ctx, []usecase.RecordStockMovementInput{
		{
			MaterialID:      "mat-1",
			MovementType:    domain.MovementPurchaseIn,
			ReferenceType:   domain.ReferencePurchase,
			ReferenceID:     "pur-3",
			ReferenceNumber: "PUR-202612-0003",
			UoMID:           "uom-box",
			QtyInput:        decimal.NewFromInt(1),
			CreatedBy:       "user-1",
		},
	})
	if err != domain.ErrInvalidUoMConversion {
		t.Fatalf("expected ErrInvalidUoMConversion, got %v", err)
	}
}

func TestStockAdjustmentAndOpnameWorkflow(t *testing.T) {
	ctx := context.Background()
	stockUC, adjUC, opnameUC, stockRepo, ledgerRepo := newTestFixture()

	// Seed 10 ROLL
	if err := stockUC.RecordMovements(ctx, []usecase.RecordStockMovementInput{
		{
			MaterialID:      "mat-1",
			MovementType:    domain.MovementPurchaseIn,
			ReferenceType:   domain.ReferencePurchase,
			ReferenceID:     "pur-1",
			ReferenceNumber: "PUR-202612-0001",
			UoMID:           "uom-roll",
			QtyInput:        decimal.NewFromInt(10),
			CreatedBy:       "user-1",
		},
	}); err != nil {
		t.Fatal(err)
	}

	// Adjustment OUT 2 ROLL -> Approve -> 8 ROLL
	adj, err := adjUC.Create(ctx, "user-1", usecase.CreateStockAdjustmentInput{
		MaterialID: "mat-1",
		Direction:  domain.AdjustmentOut,
		UoMID:      "uom-roll",
		QtyInput:   decimal.NewFromInt(2),
		Reason:     domain.ReasonDamaged,
	})
	if err != nil {
		t.Fatalf("create adjustment failed: %v", err)
	}
	if adj.Status != domain.AdjustmentStatusDraft {
		t.Fatalf("expected DRAFT, got %s", adj.Status)
	}

	approvedAdj, err := adjUC.Approve(ctx, adj.ID, "mgr-1")
	if err != nil {
		t.Fatalf("approve adjustment failed: %v", err)
	}
	if approvedAdj.Status != domain.AdjustmentStatusApproved {
		t.Fatalf("expected APPROVED, got %s", approvedAdj.Status)
	}
	if got := stockRepo.stocks["mat-1"].QtyOnHand; !got.Equal(decimal.NewFromInt(8)) {
		t.Fatalf("expected 8 ROLL after adjustment, got %s", got.String())
	}

	// Double approve must fail
	if _, err := adjUC.Approve(ctx, adj.ID, "mgr-1"); err != domain.ErrInvalidAdjustmentState {
		t.Fatalf("expected ErrInvalidAdjustmentState, got %v", err)
	}

	// Opname: system=8, physical=7 => diff=-1 => Approve => 7 ROLL
	opn, err := opnameUC.Create(ctx, "user-1", usecase.CreateStockOpnameInput{
		OpnameDate:  time.Now(),
		MaterialIDs: []string{"mat-1"},
	})
	if err != nil {
		t.Fatalf("create opname failed: %v", err)
	}
	if !opn.Items[0].SystemQty.Equal(decimal.NewFromInt(8)) {
		t.Fatalf("expected system_qty=8, got %s", opn.Items[0].SystemQty.String())
	}

	updatedOpn, err := opnameUC.Update(ctx, opn.ID, usecase.UpdateStockOpnameInput{
		Items: []usecase.UpdateStockOpnameItemInput{
			{MaterialID: "mat-1", PhysicalQty: decimal.NewFromInt(7)},
		},
	})
	if err != nil {
		t.Fatalf("update opname failed: %v", err)
	}
	if !updatedOpn.Items[0].DiffQty.Equal(decimal.NewFromInt(-1)) {
		t.Fatalf("expected diff_qty=-1, got %s", updatedOpn.Items[0].DiffQty.String())
	}

	if _, err := opnameUC.Submit(ctx, opn.ID, "user-1"); err != nil {
		t.Fatalf("submit opname failed: %v", err)
	}
	approvedOpn, err := opnameUC.Approve(ctx, opn.ID, "mgr-1")
	if err != nil {
		t.Fatalf("approve opname failed: %v", err)
	}
	if approvedOpn.Status != domain.OpnameStatusApproved {
		t.Fatalf("expected APPROVED, got %s", approvedOpn.Status)
	}
	if got := stockRepo.stocks["mat-1"].QtyOnHand; !got.Equal(decimal.NewFromInt(7)) {
		t.Fatalf("expected 7 ROLL after opname, got %s", got.String())
	}
	if len(ledgerRepo.entries) != 3 {
		t.Fatalf("expected 3 ledger entries total, got %d", len(ledgerRepo.entries))
	}
}
