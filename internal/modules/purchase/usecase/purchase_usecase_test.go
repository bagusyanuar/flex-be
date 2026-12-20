package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/purchase/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/purchase/usecase"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type noopTxManager struct{}

func (m *noopTxManager) Execute(ctx context.Context, fn func(txCtx context.Context) error) error {
	return fn(ctx)
}

type memPurchaseRepo struct {
	purchases map[string]*domain.Purchase
	items     map[string][]*domain.PurchaseItem
	payments  map[string][]*domain.PurchasePayment
}

func newMemPurchaseRepo() *memPurchaseRepo {
	return &memPurchaseRepo{
		purchases: make(map[string]*domain.Purchase),
		items:     make(map[string][]*domain.PurchaseItem),
		payments:  make(map[string][]*domain.PurchasePayment),
	}
}

func (r *memPurchaseRepo) GetByID(_ context.Context, id string) (*domain.Purchase, error) {
	p, ok := r.purchases[id]
	if !ok {
		return nil, domain.ErrPurchaseNotFound
	}
	cp := *p
	return &cp, nil
}

func (r *memPurchaseRepo) GetByIDForUpdate(ctx context.Context, id string) (*domain.Purchase, error) {
	return r.GetByID(ctx, id)
}

func (r *memPurchaseRepo) List(_ context.Context, _ domain.PurchaseFilter, _ response.PaginationParams) ([]*domain.Purchase, int64, error) {
	out := make([]*domain.Purchase, 0, len(r.purchases))
	for _, p := range r.purchases {
		cp := *p
		out = append(out, &cp)
	}
	return out, int64(len(out)), nil
}

func (r *memPurchaseRepo) Create(_ context.Context, p *domain.Purchase, items []*domain.PurchaseItem) error {
	cp := *p
	r.purchases[p.ID] = &cp
	r.items[p.ID] = items
	return nil
}

func (r *memPurchaseRepo) UpdateWithItems(_ context.Context, p *domain.Purchase, items []*domain.PurchaseItem) error {
	cp := *p
	r.purchases[p.ID] = &cp
	r.items[p.ID] = items
	return nil
}

func (r *memPurchaseRepo) UpdateStatus(_ context.Context, p *domain.Purchase) error {
	cp := *p
	r.purchases[p.ID] = &cp
	return nil
}

func (r *memPurchaseRepo) Delete(_ context.Context, id string) error {
	delete(r.purchases, id)
	delete(r.items, id)
	return nil
}

func (r *memPurchaseRepo) GetItemsByPurchaseID(_ context.Context, purchaseID string) ([]*domain.PurchaseItem, error) {
	return r.items[purchaseID], nil
}

func (r *memPurchaseRepo) GetPaymentsByPurchaseID(_ context.Context, purchaseID string) ([]*domain.PurchasePayment, error) {
	return r.payments[purchaseID], nil
}

func (r *memPurchaseRepo) CreatePayment(_ context.Context, payment *domain.PurchasePayment) error {
	r.payments[payment.PurchaseID] = append(r.payments[payment.PurchaseID], payment)
	return nil
}

func (r *memPurchaseRepo) CountPurchasesByMonth(_ context.Context, _ int, _ time.Month) (int64, error) {
	return int64(len(r.purchases)), nil
}

func (r *memPurchaseRepo) CountPaymentsByMonth(_ context.Context, _ int, _ time.Month) (int64, error) {
	var total int64
	for _, list := range r.payments {
		total += int64(len(list))
	}
	return total, nil
}

type stubSupplierReader struct{}

func (r *stubSupplierReader) GetSupplierByID(_ context.Context, id string) (*domain.SupplierSummary, error) {
	if id == "sup-1" {
		return &domain.SupplierSummary{ID: "sup-1", Name: "PT Sumber Media", IsActive: true}, nil
	}
	return nil, domain.ErrSupplierNotFound
}
func (r *stubSupplierReader) GetSuppliersByIDs(_ context.Context, ids []string) ([]*domain.SupplierSummary, error) {
	return []*domain.SupplierSummary{{ID: "sup-1", Name: "PT Sumber Media", IsActive: true}}, nil
}

type stubMaterialReader struct{}

func (r *stubMaterialReader) GetMaterialsByIDs(_ context.Context, ids []string) ([]*domain.MaterialSummary, error) {
	out := make([]*domain.MaterialSummary, 0, len(ids))
	for _, id := range ids {
		out = append(out, &domain.MaterialSummary{ID: id, SKU: "FLX-280", VariantName: "127cm x 50m"})
	}
	return out, nil
}

type stubUoMReader struct{}

func (r *stubUoMReader) GetUoMsByIDs(_ context.Context, ids []string) ([]*domain.UoMSummary, error) {
	out := make([]*domain.UoMSummary, 0, len(ids))
	for _, id := range ids {
		out = append(out, &domain.UoMSummary{ID: id, Code: "DUS"})
	}
	return out, nil
}

type spyStockMutator struct {
	inCount   int
	voidCount int
}

func (s *spyStockMutator) PostPurchaseIn(_ context.Context, items []domain.StockMovementItem) error {
	s.inCount += len(items)
	return nil
}

func (s *spyStockMutator) PostPurchaseVoid(_ context.Context, items []domain.StockMovementItem) error {
	s.voidCount += len(items)
	return nil
}

func TestPurchaseUsecase_DraftConfirmDiscountAndPayments(t *testing.T) {
	ctx := context.Background()
	repo := newMemPurchaseRepo()
	mutator := &spyStockMutator{}
	uc := usecase.NewPurchaseUsecase(
		repo,
		&stubSupplierReader{},
		&stubMaterialReader{},
		&stubUoMReader{},
		mutator,
		&noopTxManager{},
		zap.NewNop(),
	)

	supID := "sup-1"
	// 1. Create DRAFT: 2 DUS * 1.500.000 - 100.000 (item disc) = 2.900.000; global disc = 100.000 => total 2.800.000
	created, err := uc.Create(ctx, "user-1", usecase.CreatePurchaseInput{
		SupplierID:     &supID,
		PurchaseDate:   time.Now(),
		DiscountAmount: 100000,
		Items: []usecase.PurchaseItemInput{
			{
				MaterialID:     "mat-1",
				UoMID:          "uom-dus",
				Qty:            decimal.NewFromInt(2),
				UnitPrice:      1500000,
				DiscountAmount: 100000,
			},
		},
	})
	if err != nil {
		t.Fatalf("create draft failed: %v", err)
	}
	if created.Status != domain.PurchaseStatusDraft {
		t.Fatalf("expected DRAFT, got %s", created.Status)
	}
	if created.TotalAmount.Amount() != 2800000 {
		t.Fatalf("expected total 2800000, got %d", created.TotalAmount.Amount())
	}
	if mutator.inCount != 0 {
		t.Fatalf("expected 0 stock mutations on draft, got %d", mutator.inCount)
	}

	// 2. Confirm -> CONFIRMED & PostPurchaseIn called
	confirmed, err := uc.Confirm(ctx, created.ID, "mgr-1")
	if err != nil {
		t.Fatalf("confirm failed: %v", err)
	}
	if confirmed.Status != domain.PurchaseStatusConfirmed {
		t.Fatalf("expected CONFIRMED, got %s", confirmed.Status)
	}
	if mutator.inCount != 1 {
		t.Fatalf("expected 1 stock-in item, got %d", mutator.inCount)
	}

	// 3. Partial payment 1.000.000 -> PARTIAL (remaining 1.800.000)
	afterPart, err := uc.RecordPayment(ctx, created.ID, "fin-1", usecase.RecordPurchasePaymentInput{
		PaymentDate:   time.Now(),
		Amount:        1000000,
		PaymentMethod: domain.PaymentMethodTransfer,
	})
	if err != nil {
		t.Fatalf("partial payment failed: %v", err)
	}
	if afterPart.PaymentStatus != domain.PaymentStatusPartial || afterPart.RemainingAmount.Amount() != 1800000 {
		t.Fatalf("expected PARTIAL with 1800000 remaining, got %s (%d)", afterPart.PaymentStatus, afterPart.RemainingAmount.Amount())
	}

	// 4. Overpayment -> ErrPaymentExceedsBalance
	if _, err := uc.RecordPayment(ctx, created.ID, "fin-1", usecase.RecordPurchasePaymentInput{
		PaymentDate:   time.Now(),
		Amount:        2000000,
		PaymentMethod: domain.PaymentMethodCash,
	}); err != domain.ErrPaymentExceedsBalance {
		t.Fatalf("expected ErrPaymentExceedsBalance, got %v", err)
	}

	// 5. Cancel when paid > 0 -> ErrCannotCancelWithPaid
	if _, err := uc.Cancel(ctx, created.ID, "mgr-1", nil); err != domain.ErrCannotCancelWithPaid {
		t.Fatalf("expected ErrCannotCancelWithPaid, got %v", err)
	}

	// 6. Final payment 1.800.000 -> PAID
	afterPaid, err := uc.RecordPayment(ctx, created.ID, "fin-1", usecase.RecordPurchasePaymentInput{
		PaymentDate:   time.Now(),
		Amount:        1800000,
		PaymentMethod: domain.PaymentMethodTransfer,
	})
	if err != nil {
		t.Fatalf("final payment failed: %v", err)
	}
	if afterPaid.PaymentStatus != domain.PaymentStatusPaid || afterPaid.RemainingAmount.Amount() != 0 {
		t.Fatalf("expected PAID with 0 remaining, got %s (%d)", afterPaid.PaymentStatus, afterPaid.RemainingAmount.Amount())
	}
}

func TestPurchaseUsecase_AutoConfirmAndCancelVoid(t *testing.T) {
	ctx := context.Background()
	repo := newMemPurchaseRepo()
	mutator := &spyStockMutator{}
	uc := usecase.NewPurchaseUsecase(
		repo,
		&stubSupplierReader{},
		&stubMaterialReader{},
		&stubUoMReader{},
		mutator,
		&noopTxManager{},
		zap.NewNop(),
	)

	supName := "Toko Lakban Jaya"
	res, err := uc.Create(ctx, "user-1", usecase.CreatePurchaseInput{
		SupplierName: &supName,
		PurchaseDate: time.Now(),
		AutoConfirm:  true,
		Items: []usecase.PurchaseItemInput{
			{MaterialID: "mat-1", UoMID: "uom-dus", Qty: decimal.NewFromInt(1), UnitPrice: 500000},
		},
	})
	if err != nil {
		t.Fatalf("auto confirm create with free-text supplier failed: %v", err)
	}
	if res.SupplierID != nil || res.SupplierName != supName {
		t.Fatalf("expected nil supplier_id and free-text supplier_name %q, got %v / %q", supName, res.SupplierID, res.SupplierName)
	}
	if res.Status != domain.PurchaseStatusConfirmed || mutator.inCount != 1 {
		t.Fatalf("expected CONFIRMED with 1 stock-in, got %s (%d)", res.Status, mutator.inCount)
	}

	cancelled, err := uc.Cancel(ctx, res.ID, "mgr-1", nil)
	if err != nil {
		t.Fatalf("cancel failed: %v", err)
	}
	if cancelled.Status != domain.PurchaseStatusCancelled || mutator.voidCount != 1 {
		t.Fatalf("expected CANCELLED with 1 void, got %s (%d)", cancelled.Status, mutator.voidCount)
	}
}
