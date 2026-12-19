package delivery_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/supplier/delivery"
	"github.com/bagusyanuar/flex-be/internal/modules/supplier/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/supplier/usecase"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type stubSupplierRepo struct {
	items map[string]*domain.Supplier
}

func newStubSupplierRepo() *stubSupplierRepo {
	return &stubSupplierRepo{items: make(map[string]*domain.Supplier)}
}

func (s *stubSupplierRepo) GetByID(_ context.Context, id string) (*domain.Supplier, error) {
	sup, ok := s.items[id]
	if !ok {
		return nil, domain.ErrSupplierNotFound
	}
	return sup, nil
}

func (s *stubSupplierRepo) GetByIDs(_ context.Context, ids []string) ([]*domain.Supplier, error) {
	return nil, nil
}

func (s *stubSupplierRepo) List(_ context.Context, _ domain.SupplierFilter, _ response.PaginationParams) ([]*domain.Supplier, int64, error) {
	return nil, 0, nil
}

func (s *stubSupplierRepo) GetLookup(_ context.Context, _ domain.SupplierLookupFilter, _ response.PaginationParams) ([]*domain.SupplierLookup, int64, error) {
	return []*domain.SupplierLookup{{ID: "sup-1", Name: "PT Surya Digital"}}, 1, nil
}

func (s *stubSupplierRepo) Create(_ context.Context, sup *domain.Supplier) error {
	s.items[sup.ID] = sup
	return nil
}

func (s *stubSupplierRepo) Update(_ context.Context, sup *domain.Supplier) error {
	s.items[sup.ID] = sup
	return nil
}

func (s *stubSupplierRepo) Delete(_ context.Context, id string) error {
	delete(s.items, id)
	return nil
}

func setupSupplierTestApp(t *testing.T) (*fiber.App, *jwt.Manager, *stubSupplierRepo) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	jwtMgr := jwt.NewRSAManager(priv, &priv.PublicKey, "flex-test", "flex-test")

	repo := newStubSupplierRepo()
	uc := usecase.NewSupplierUsecase(repo, zap.NewNop())

	app := fiber.New()
	api := app.Group("/api/v1")
	delivery.NewSupplierHandler(api, uc, jwtMgr, nil)
	return app, jwtMgr, repo
}

func TestSupplierHandler_LookupAndCreate(t *testing.T) {
	app, jwtMgr, _ := setupSupplierTestApp(t)

	// Unauthenticated -> 401
	req := httptest.NewRequest(http.MethodGet, "/api/v1/suppliers/lookup", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	token, err := jwtMgr.GenerateToken(jwt.TokenPayload{UserID: "user-1", Duration: time.Minute})
	require.NoError(t, err)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/suppliers/lookup", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var lookupBody struct {
		Success bool                              `json:"success"`
		Data    []delivery.SupplierLookupResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&lookupBody))
	require.Len(t, lookupBody.Data, 1)
	assert.Equal(t, "PT Surya Digital", lookupBody.Data[0].Name)

	// Validation error -> 422
	req = httptest.NewRequest(http.MethodPost, "/api/v1/suppliers", bytes.NewBufferString(`{"name":""}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)

	// Valid create -> 201
	req = httptest.NewRequest(http.MethodPost, "/api/v1/suppliers", bytes.NewBufferString(`{"name":"CV Indo Vinyl","phone":"0811223344"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}
