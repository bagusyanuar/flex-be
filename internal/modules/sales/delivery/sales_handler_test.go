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

	"github.com/bagusyanuar/flex-be/internal/modules/sales/delivery"
	"github.com/bagusyanuar/flex-be/internal/modules/sales/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/sales/usecase"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type noopTxManager struct{}

func (m *noopTxManager) Execute(ctx context.Context, fn func(txCtx context.Context) error) error {
	return fn(ctx)
}

type stubSalesRepo struct{}

func (r *stubSalesRepo) GetByID(_ context.Context, _ string) (*domain.Sale, error) {
	return nil, domain.ErrSalesNotFound
}
func (r *stubSalesRepo) GetByIDForUpdate(_ context.Context, _ string) (*domain.Sale, error) {
	return nil, domain.ErrSalesNotFound
}
func (r *stubSalesRepo) List(_ context.Context, _ domain.SalesFilter, _ response.PaginationParams) ([]*domain.Sale, int64, error) {
	return []*domain.Sale{}, 0, nil
}
func (r *stubSalesRepo) Create(_ context.Context, _ *domain.Sale, _ []*domain.SalesItem) error {
	return nil
}
func (r *stubSalesRepo) UpdateWithItems(_ context.Context, _ *domain.Sale, _ []*domain.SalesItem) error {
	return nil
}
func (r *stubSalesRepo) UpdateStatus(_ context.Context, _ *domain.Sale) error { return nil }
func (r *stubSalesRepo) Delete(_ context.Context, _ string) error           { return nil }
func (r *stubSalesRepo) GetItemsBySalesID(_ context.Context, _ string) ([]*domain.SalesItem, error) {
	return nil, nil
}
func (r *stubSalesRepo) GetPaymentsBySalesID(_ context.Context, _ string) ([]*domain.SalesPayment, error) {
	return nil, nil
}
func (r *stubSalesRepo) CreatePayment(_ context.Context, _ *domain.SalesPayment) error {
	return nil
}
func (r *stubSalesRepo) CountSalesByMonth(_ context.Context, _ int, _ time.Month) (int64, error) {
	return 0, nil
}
func (r *stubSalesRepo) CountPaymentsByMonth(_ context.Context, _ int, _ time.Month) (int64, error) {
	return 0, nil
}

type stubCustomerReader struct{}

func (r *stubCustomerReader) GetCustomerByID(_ context.Context, _ string) (*domain.CustomerSummary, error) {
	return nil, domain.ErrCustomerNotFound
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

func (s *stubStockMutator) PostSalesOut(_ context.Context, _ []domain.StockMovementItem) error {
	return nil
}
func (s *stubStockMutator) PostSalesVoid(_ context.Context, _ []domain.StockMovementItem) error {
	return nil
}

func TestSalesHandler_Endpoints(t *testing.T) {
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
	uc := usecase.NewSalesUsecase(
		&stubSalesRepo{},
		&stubCustomerReader{},
		&stubMatReader{},
		&stubUoMReader{},
		&stubStockMutator{},
		&noopTxManager{},
		zap.NewNop(),
	)
	delivery.NewSalesHandler(api, uc, jwtMgr, nil)

	cases := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{
			name:       "unauthenticated list sales returns 401",
			method:     http.MethodGet,
			path:       "/api/v1/sales",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "authenticated list sales returns 200",
			method:     http.MethodGet,
			path:       "/api/v1/sales",
			wantStatus: http.StatusOK,
		},
		{
			name:       "get missing sale returns 404",
			method:     http.MethodGet,
			path:       "/api/v1/sales/22222222-2222-4222-8222-222222222222",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "invalid create sale payload returns 422",
			method:     http.MethodPost,
			path:       "/api/v1/sales",
			body:       `{"customer_id":"invalid"}`,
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
