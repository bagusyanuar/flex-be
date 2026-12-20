package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/sales/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/sales/usecase"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type noopTxManager struct{}

func (m *noopTxManager) Execute(ctx context.Context, fn func(txCtx context.Context) error) error {
	return fn(ctx)
}

type memSalesRepo struct {
	sales    map[string]*domain.Sale
	items    map[string][]*domain.SalesItem
	payments map[string][]*domain.SalesPayment
}

func newMemSalesRepo() *memSalesRepo {
	return &memSalesRepo{
		sales:    make(map[string]*domain.Sale),
		items:    make(map[string][]*domain.SalesItem),
		payments: make(map[string][]*domain.SalesPayment),
	}
}

func (r *memSalesRepo) GetByID(_ context.Context, id string) (*domain.Sale, error) {
	s, ok := r.sales[id]
	if !ok {
		return nil, domain.ErrSalesNotFound
	}
	cp := *s
	return &cp, nil
}

func (r *memSalesRepo) GetByIDForUpdate(ctx context.Context, id string) (*domain.Sale, error) {
	return r.GetByID(ctx, id)
}

func (r *memSalesRepo) List(_ context.Context, _ domain.SalesFilter, _ response.PaginationParams) ([]*domain.Sale, int64, error) {
	out := make([]*domain.Sale, 0, len(r.sales))
	for _, s := range r.sales {
		cp := *s
		out = append(out, &cp)
	}
	return out, int64(len(out)), nil
}

func (r *memSalesRepo) Create(_ context.Context, s *domain.Sale, items []*domain.SalesItem) error {
	cp := *s
	r.sales[s.ID] = &cp
	r.items[s.ID] = items
	return nil
}

func (r *memSalesRepo) UpdateWithItems(_ context.Context, s *domain.Sale, items []*domain.SalesItem) error {
	cp := *s
	r.sales[s.ID] = &cp
	r.items[s.ID] = items
	return nil
}

func (r *memSalesRepo) UpdateStatus(_ context.Context, s *domain.Sale) error {
	cp := *s
	r.sales[s.ID] = &cp
	return nil
}

func (r *memSalesRepo) Delete(_ context.Context, id string) error {
	delete(r.sales, id)
	delete(r.items, id)
	return nil
}

func (r *memSalesRepo) GetItemsBySalesID(_ context.Context, salesID string) ([]*domain.SalesItem, error) {
	return r.items[salesID], nil
}

func (r *memSalesRepo) GetPaymentsBySalesID(_ context.Context, salesID string) ([]*domain.SalesPayment, error) {
	return r.payments[salesID], nil
}

func (r *memSalesRepo) CreatePayment(_ context.Context, payment *domain.SalesPayment) error {
	r.payments[payment.SalesID] = append(r.payments[payment.SalesID], payment)
	return nil
}

func (r *memSalesRepo) CountSalesByMonth(_ context.Context, _ int, _ time.Month) (int64, error) {
	return int64(len(r.sales)), nil
}

func (r *memSalesRepo) CountPaymentsByMonth(_ context.Context, _ int, _ time.Month) (int64, error) {
	var total int64
	for _, list := range r.payments {
		total += int64(len(list))
	}
	return total, nil
}

type stubCustomerReader struct{}

func (r *stubCustomerReader) GetCustomerByID(_ context.Context, id string) (*domain.CustomerSummary, error) {
	if id == "cust-1" {
		return &domain.CustomerSummary{ID: "cust-1", Name: "Percetakan Maju Jaya", IsActive: true}, nil
	}
	return nil, domain.ErrCustomerNotFound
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
		out = append(out, &domain.UoMSummary{ID: id, Code: "ROLL"})
	}
	return out, nil
}

type spyStockMutator struct {
	outCount  int
	voidCount int
}

func (s *spyStockMutator) PostSalesOut(_ context.Context, items []domain.StockMovementItem) error {
	s.outCount += len(items)
	return nil
}

func (s *spyStockMutator) PostSalesVoid(_ context.Context, items []domain.StockMovementItem) error {
	s.voidCount += len(items)
	return nil
}

func TestSalesUsecase_DraftConfirmDiscountAndPayments(t *testing.T) {
	ctx := context.Background()
	repo := newMemSalesRepo()
	mutator := &spyStockMutator{}
	uc := usecase.NewSalesUsecase(
		repo,
		&stubCustomerReader{},
		&stubMaterialReader{},
		&stubUoMReader{},
		mutator,
		&noopTxManager{},
		zap.NewNop(),
	)

	custID := "cust-1"
	created, err := uc.Create(ctx, "user-1", usecase.CreateSalesInput{
		CustomerID:     &custID,
		SalesDate:      time.Now(),
		DiscountAmount: 100000,
		Items: []usecase.SalesItemInput{
			{
				MaterialID:     "mat-1",
				UoMID:          "uom-roll",
				Qty:            decimal.NewFromInt(2),
				UnitPrice:      1850000,
				DiscountAmount: 100000,
			},
		},
	})
	if err != nil {
		t.Fatalf("create draft failed: %v", err)
	}
	if created.Status != domain.SalesStatusDraft {
		t.Fatalf("expected DRAFT, got %s", created.Status)
	}
	if created.TotalAmount.Amount() != 3500000 {
		t.Fatalf("expected total 3500000, got %d", created.TotalAmount.Amount())
	}
	if mutator.outCount != 0 {
		t.Fatalf("expected 0 stock-out on draft, got %d", mutator.outCount)
	}

	confirmed, err := uc.Confirm(ctx, created.ID, "sales-1")
	if err != nil {
		t.Fatalf("confirm failed: %v", err)
	}
	if confirmed.Status != domain.SalesStatusConfirmed || mutator.outCount != 1 {
		t.Fatalf("expected CONFIRMED with 1 stock-out, got %s (%d)", confirmed.Status, mutator.outCount)
	}

	afterPart, err := uc.RecordPayment(ctx, created.ID, "fin-1", usecase.RecordSalesPaymentInput{
		PaymentDate:   time.Now(),
		Amount:        1500000,
		PaymentMethod: domain.PaymentMethodTransfer,
	})
	if err != nil {
		t.Fatalf("partial payment failed: %v", err)
	}
	if afterPart.PaymentStatus != domain.PaymentStatusPartial || afterPart.RemainingAmount.Amount() != 2000000 {
		t.Fatalf("expected PARTIAL with 2000000 remaining, got %s (%d)", afterPart.PaymentStatus, afterPart.RemainingAmount.Amount())
	}

	if _, err := uc.RecordPayment(ctx, created.ID, "fin-1", usecase.RecordSalesPaymentInput{
		PaymentDate:   time.Now(),
		Amount:        2500000,
		PaymentMethod: domain.PaymentMethodCash,
	}); err != domain.ErrPaymentExceedsBalance {
		t.Fatalf("expected ErrPaymentExceedsBalance, got %v", err)
	}

	if _, err := uc.Cancel(ctx, created.ID, "mgr-1", nil); err != domain.ErrCannotCancelWithPaid {
		t.Fatalf("expected ErrCannotCancelWithPaid, got %v", err)
	}

	afterPaid, err := uc.RecordPayment(ctx, created.ID, "fin-1", usecase.RecordSalesPaymentInput{
		PaymentDate:   time.Now(),
		Amount:        2000000,
		PaymentMethod: domain.PaymentMethodTransfer,
	})
	if err != nil {
		t.Fatalf("final payment failed: %v", err)
	}
	if afterPaid.PaymentStatus != domain.PaymentStatusPaid || afterPaid.RemainingAmount.Amount() != 0 {
		t.Fatalf("expected PAID with 0 remaining, got %s (%d)", afterPaid.PaymentStatus, afterPaid.RemainingAmount.Amount())
	}
}

func TestSalesUsecase_FreeTextCustomerAutoConfirmAndCancelVoid(t *testing.T) {
	ctx := context.Background()
	repo := newMemSalesRepo()
	mutator := &spyStockMutator{}
	uc := usecase.NewSalesUsecase(
		repo,
		&stubCustomerReader{},
		&stubMaterialReader{},
		&stubUoMReader{},
		mutator,
		&noopTxManager{},
		zap.NewNop(),
	)

	custName := "Walk-in - Budi"
	res, err := uc.Create(ctx, "user-1", usecase.CreateSalesInput{
		CustomerName: &custName,
		SalesDate:    time.Now(),
		AutoConfirm:  true,
		Items: []usecase.SalesItemInput{
			{MaterialID: "mat-1", UoMID: "uom-roll", Qty: decimal.NewFromInt(1), UnitPrice: 600000},
		},
	})
	if err != nil {
		t.Fatalf("auto confirm create with free-text customer failed: %v", err)
	}
	if res.CustomerID != nil || res.CustomerName != custName {
		t.Fatalf("expected nil customer_id and %q, got %v / %q", custName, res.CustomerID, res.CustomerName)
	}
	if res.Status != domain.SalesStatusConfirmed || mutator.outCount != 1 {
		t.Fatalf("expected CONFIRMED with 1 stock-out, got %s (%d)", res.Status, mutator.outCount)
	}

	cancelled, err := uc.Cancel(ctx, res.ID, "mgr-1", nil)
	if err != nil {
		t.Fatalf("cancel failed: %v", err)
	}
	if cancelled.Status != domain.SalesStatusCancelled || mutator.voidCount != 1 {
		t.Fatalf("expected CANCELLED with 1 void, got %s (%d)", cancelled.Status, mutator.voidCount)
	}
}
