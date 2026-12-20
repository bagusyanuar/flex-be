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
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/inventory/delivery"
	"github.com/bagusyanuar/flex-be/internal/modules/inventory/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/inventory/usecase"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type noopTxManager struct{}

func (m *noopTxManager) Execute(ctx context.Context, fn func(txCtx context.Context) error) error {
	return fn(ctx)
}

type stubStockRepo struct{}

func (r *stubStockRepo) GetByMaterialID(_ context.Context, _ string) (*domain.Stock, error) {
	return nil, domain.ErrStockNotFound
}
func (r *stubStockRepo) GetByMaterialIDs(_ context.Context, _ []string) ([]*domain.Stock, error) {
	return []*domain.Stock{}, nil
}
func (r *stubStockRepo) GetOrCreateForUpdate(_ context.Context, materialID string) (*domain.Stock, error) {
	return domain.NewStock(materialID), nil
}
func (r *stubStockRepo) UpdateQty(_ context.Context, _ *domain.Stock) error { return nil }
func (r *stubStockRepo) List(_ context.Context, _ []string, _ bool, _ response.PaginationParams) ([]*domain.Stock, int64, error) {
	return []*domain.Stock{}, 0, nil
}
func (r *stubStockRepo) ListBalances(_ context.Context, _ []string) ([]*domain.Stock, error) {
	return []*domain.Stock{}, nil
}

type stubLedgerRepo struct{}

func (r *stubLedgerRepo) Create(_ context.Context, _ *domain.StockLedger) error { return nil }
func (r *stubLedgerRepo) List(_ context.Context, _ domain.StockLedgerFilter, _ response.PaginationParams) ([]*domain.StockLedger, int64, error) {
	return []*domain.StockLedger{}, 0, nil
}
func (r *stubLedgerRepo) HasMaterialLedgers(_ context.Context, _ string) (bool, error) {
	return false, nil
}

type stubAdjRepo struct{}

func (r *stubAdjRepo) GetByID(_ context.Context, _ string) (*domain.StockAdjustment, error) {
	return nil, domain.ErrAdjustmentNotFound
}
func (r *stubAdjRepo) GetByIDForUpdate(_ context.Context, _ string) (*domain.StockAdjustment, error) {
	return nil, domain.ErrAdjustmentNotFound
}
func (r *stubAdjRepo) List(_ context.Context, _ domain.StockAdjustmentFilter, _ response.PaginationParams) ([]*domain.StockAdjustment, int64, error) {
	return []*domain.StockAdjustment{}, 0, nil
}
func (r *stubAdjRepo) Create(_ context.Context, _ *domain.StockAdjustment) error { return nil }
func (r *stubAdjRepo) Update(_ context.Context, _ *domain.StockAdjustment) error { return nil }
func (r *stubAdjRepo) CountByMonth(_ context.Context, _ int, _ time.Month) (int64, error) {
	return 0, nil
}

type stubOpnameRepo struct{}

func (r *stubOpnameRepo) GetByID(_ context.Context, _ string) (*domain.StockOpname, error) {
	return nil, domain.ErrOpnameNotFound
}
func (r *stubOpnameRepo) GetByIDForUpdate(_ context.Context, _ string) (*domain.StockOpname, error) {
	return nil, domain.ErrOpnameNotFound
}
func (r *stubOpnameRepo) List(_ context.Context, _ domain.StockOpnameFilter, _ response.PaginationParams) ([]*domain.StockOpname, int64, error) {
	return []*domain.StockOpname{}, 0, nil
}
func (r *stubOpnameRepo) Create(_ context.Context, _ *domain.StockOpname, _ []*domain.StockOpnameItem) error {
	return nil
}
func (r *stubOpnameRepo) Update(_ context.Context, _ *domain.StockOpname) error { return nil }
func (r *stubOpnameRepo) GetItemsByOpnameID(_ context.Context, _ string) ([]*domain.StockOpnameItem, error) {
	return []*domain.StockOpnameItem{}, nil
}
func (r *stubOpnameRepo) CountItemsByOpnameIDs(_ context.Context, _ []string) (map[string]int64, error) {
	return map[string]int64{}, nil
}
func (r *stubOpnameRepo) UpdateItems(_ context.Context, _ []*domain.StockOpnameItem) error { return nil }
func (r *stubOpnameRepo) CountByMonth(_ context.Context, _ int, _ time.Month) (int64, error) {
	return 0, nil
}

type stubMatReader struct{}

func (r *stubMatReader) GetMaterialByID(_ context.Context, _ string) (*domain.MaterialSummary, error) {
	return nil, domain.ErrMaterialNotFound
}
func (r *stubMatReader) GetMaterialsByIDs(_ context.Context, _ []string) ([]*domain.MaterialSummary, error) {
	return []*domain.MaterialSummary{}, nil
}
func (r *stubMatReader) SearchMaterialIDs(_ context.Context, _ string, _, _ *string) ([]string, error) {
	return []string{}, nil
}
func (r *stubMatReader) GetProductsByIDs(_ context.Context, _ []string) ([]*domain.ProductSummary, error) {
	return []*domain.ProductSummary{}, nil
}
func (r *stubMatReader) GetConversionsByMaterialID(_ context.Context, _ string) ([]*domain.ConversionSummary, error) {
	return []*domain.ConversionSummary{}, nil
}
func (r *stubMatReader) GetConversionsByMaterialIDs(_ context.Context, _ []string) ([]*domain.ConversionSummary, error) {
	return []*domain.ConversionSummary{}, nil
}

type stubUoMReader struct{}

func (r *stubUoMReader) GetUoMByID(_ context.Context, _ string) (*domain.UoMSummary, error) {
	return &domain.UoMSummary{ID: "uom-1", Code: "ROLL", AllowDecimal: false}, nil
}
func (r *stubUoMReader) GetUoMsByIDs(_ context.Context, _ []string) ([]*domain.UoMSummary, error) {
	return []*domain.UoMSummary{}, nil
}

func setupTestApp(t *testing.T) (*fiber.App, string) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate RSA keys: %v", err)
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

	log := zap.NewNop()
	txMgr := &noopTxManager{}
	stockRepo := &stubStockRepo{}
	ledgerRepo := &stubLedgerRepo{}
	matReader := &stubMatReader{}
	uomReader := &stubUoMReader{}

	stockUC := usecase.NewStockUsecase(stockRepo, ledgerRepo, matReader, uomReader, txMgr, log)
	adjUC := usecase.NewStockAdjustmentUsecase(&stubAdjRepo{}, stockUC, matReader, uomReader, txMgr, log)
	opnameUC := usecase.NewStockOpnameUsecase(&stubOpnameRepo{}, stockRepo, ledgerRepo, stockUC, matReader, uomReader, txMgr, log)

	delivery.NewInventoryHandler(api, stockUC, adjUC, opnameUC, jwtMgr, nil)
	return app, token
}

func TestInventoryHandler_Endpoints(t *testing.T) {
	app, token := setupTestApp(t)
	_ = decimal.Zero

	cases := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{
			name:       "unauthenticated list stocks returns 401",
			method:     http.MethodGet,
			path:       "/api/v1/inventory/stocks",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "authenticated list stocks returns 200",
			method:     http.MethodGet,
			path:       "/api/v1/inventory/stocks",
			wantStatus: http.StatusOK,
		},
		{
			name:       "authenticated list ledgers returns 200",
			method:     http.MethodGet,
			path:       "/api/v1/inventory/ledgers",
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid adjustment payload returns 422",
			method:     http.MethodPost,
			path:       "/api/v1/inventory/adjustments",
			body:       `{"material_id":"invalid"}`,
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:       "get missing opname returns 404",
			method:     http.MethodGet,
			path:       "/api/v1/inventory/opnames/22222222-2222-4222-8222-222222222222",
			wantStatus: http.StatusNotFound,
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
