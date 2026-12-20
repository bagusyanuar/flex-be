package delivery_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/purchase/delivery"
	"github.com/bagusyanuar/flex-be/internal/modules/purchase/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/purchase/usecase"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type noopTxManager struct{}

func (m *noopTxManager) Execute(ctx context.Context, fn func(txCtx context.Context) error) error {
	return fn(ctx)
}

type stubPurchaseRepo struct{}

func (r *stubPurchaseRepo) GetByID(_ context.Context, _ string) (*domain.Purchase, error) {
	return nil, domain.ErrPurchaseNotFound
}
func (r *stubPurchaseRepo) GetByIDForUpdate(_ context.Context, _ string) (*domain.Purchase, error) {
	return nil, domain.ErrPurchaseNotFound
}
func (r *stubPurchaseRepo) List(_ context.Context, _ domain.PurchaseFilter, _ response.PaginationParams) ([]*domain.Purchase, int64, error) {
	return []*domain.Purchase{}, 0, nil
}
func (r *stubPurchaseRepo) Create(_ context.Context, _ *domain.Purchase, _ []*domain.PurchaseItem) error {
	return nil
}
func (r *stubPurchaseRepo) UpdateWithItems(_ context.Context, _ *domain.Purchase, _ []*domain.PurchaseItem) error {
	return nil
}
func (r *stubPurchaseRepo) UpdateStatus(_ context.Context, _ *domain.Purchase) error { return nil }
func (r *stubPurchaseRepo) Delete(_ context.Context, _ string) error               { return nil }
func (r *stubPurchaseRepo) GetItemsByPurchaseID(_ context.Context, _ string) ([]*domain.PurchaseItem, error) {
	return nil, nil
}
func (r *stubPurchaseRepo) GetPaymentsByPurchaseID(_ context.Context, _ string) ([]*domain.PurchasePayment, error) {
	return nil, nil
}
func (r *stubPurchaseRepo) CreatePayment(_ context.Context, _ *domain.PurchasePayment) error {
	return nil
}
func (r *stubPurchaseRepo) CountPurchasesByMonth(_ context.Context, _ int, _ time.Month) (int64, error) {
	return 0, nil
}
func (r *stubPurchaseRepo) CountPaymentsByMonth(_ context.Context, _ int, _ time.Month) (int64, error) {
	return 0, nil
}

type stubSupplierReader struct{}

func (r *stubSupplierReader) GetSupplierByID(_ context.Context, _ string) (*domain.SupplierSummary, error) {
	return nil, domain.ErrSupplierNotFound
}
func (r *stubSupplierReader) GetSuppliersByIDs(_ context.Context, _ []string) ([]*domain.SupplierSummary, error) {
	return nil, nil
}

type stubMatReader struct{}

func (r *stubMatReader) GetMaterialsByIDs(_ context.Context, _ []string) ([]*domain.MaterialSummary, error) {
	return nil, nil
}

type stubUoMReader struct{}

func (r *stubUoMReader) GetUoMsByIDs(_ context.Context, _ []string) ([]*domain.UoMSummary, error) {
	return nil, nil
}

type stubStockMutator struct{}

func (s *stubStockMutator) PostPurchaseIn(_ context.Context, _ []domain.StockMovementItem) error {
	return nil
}
func (s *stubStockMutator) PostPurchaseVoid(_ context.Context, _ []domain.StockMovementItem) error {
	return nil
}

func TestPurchaseHandler_Endpoints(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate RSA key: %v", err)
	}
	jwtMgr := jwt.NewRSAManager(priv, &priv.PublicKey, "flex-test", "flex-api")
	token, err := jwtMgr.GenerateToken(jwt.TokenPayload{
		UserID:   "11111111-1111-4111-8111-111111111111",
		Duration: time.Hour,
	})
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}

	app := fiber.New()
	api := app.Group("/api/v1")
	uc := usecase.NewPurchaseUsecase(
		&stubPurchaseRepo{},
		&stubSupplierReader{},
		&stubMatReader{},
		&stubUoMReader{},
		&stubStockMutator{},
		&noopTxManager{},
		zap.NewNop(),
	)
	delivery.NewPurchaseHandler(api, uc, jwtMgr, nil)

	cases := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{
			name:       "unauthenticated list purchases returns 401",
			method:     http.MethodGet,
			path:       "/api/v1/purchases",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "authenticated list purchases returns 200",
			method:     http.MethodGet,
			path:       "/api/v1/purchases",
			wantStatus: http.StatusOK,
		},
		{
			name:       "get missing purchase returns 404",
			method:     http.MethodGet,
			path:       "/api/v1/purchases/22222222-2222-4222-8222-222222222222",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "invalid create purchase payload returns 422",
			method:     http.MethodPost,
			path:       "/api/v1/purchases",
			body:       `{"supplier_id":"invalid"}`,
			wantStatus: http.StatusUnprocessableEntity,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			if tc.wantStatus != http.StatusUnauthorized {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test failed: %v", err)
			}
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("expected status %d, got %d", tc.wantStatus, resp.StatusCode)
			}
		})
	}
}
