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

	"github.com/bagusyanuar/flex-be/internal/modules/customer/delivery"
	"github.com/bagusyanuar/flex-be/internal/modules/customer/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/customer/usecase"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type stubCustomerRepo struct {
	items map[string]*domain.Customer
}

func newStubCustomerRepo() *stubCustomerRepo {
	return &stubCustomerRepo{items: make(map[string]*domain.Customer)}
}

func (s *stubCustomerRepo) GetByID(_ context.Context, id string) (*domain.Customer, error) {
	c, ok := s.items[id]
	if !ok {
		return nil, domain.ErrCustomerNotFound
	}
	return c, nil
}

func (s *stubCustomerRepo) GetByIDs(_ context.Context, _ []string) ([]*domain.Customer, error) {
	return nil, nil
}

func (s *stubCustomerRepo) List(_ context.Context, _ domain.CustomerFilter, _ response.PaginationParams) ([]*domain.Customer, int64, error) {
	return nil, 0, nil
}

func (s *stubCustomerRepo) GetLookup(_ context.Context, _ domain.CustomerLookupFilter, _ response.PaginationParams) ([]*domain.CustomerLookup, int64, error) {
	return []*domain.CustomerLookup{{ID: "cust-1", Name: "Percetakan Maju Jaya"}}, 1, nil
}

func (s *stubCustomerRepo) Create(_ context.Context, c *domain.Customer) error {
	s.items[c.ID] = c
	return nil
}

func (s *stubCustomerRepo) Update(_ context.Context, c *domain.Customer) error {
	s.items[c.ID] = c
	return nil
}

func (s *stubCustomerRepo) Delete(_ context.Context, id string) error {
	delete(s.items, id)
	return nil
}

func setupCustomerTestApp(t *testing.T) (*fiber.App, *jwt.Manager, *stubCustomerRepo) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	jwtMgr := jwt.NewRSAManager(priv, &priv.PublicKey, "flex-test", "flex-test")

	repo := newStubCustomerRepo()
	uc := usecase.NewCustomerUsecase(repo, zap.NewNop())

	app := fiber.New()
	api := app.Group("/api/v1")
	delivery.NewCustomerHandler(api, uc, jwtMgr, nil)
	return app, jwtMgr, repo
}

func TestCustomerHandler_LookupAndCreate(t *testing.T) {
	app, jwtMgr, _ := setupCustomerTestApp(t)

	// Unauthenticated -> 401
	req := httptest.NewRequest(http.MethodGet, "/api/v1/customers/lookup", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	token, err := jwtMgr.GenerateToken(jwt.TokenPayload{UserID: "user-1", Duration: time.Minute})
	require.NoError(t, err)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/customers/lookup", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var lookupBody struct {
		Success bool                              `json:"success"`
		Data    []delivery.CustomerLookupResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&lookupBody))
	require.Len(t, lookupBody.Data, 1)
	assert.Equal(t, "Percetakan Maju Jaya", lookupBody.Data[0].Name)

	// Validation error -> 422
	req = httptest.NewRequest(http.MethodPost, "/api/v1/customers", bytes.NewBufferString(`{"name":""}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)

	// Valid create -> 201
	req = httptest.NewRequest(http.MethodPost, "/api/v1/customers", bytes.NewBufferString(`{"name":"Digital Sign Studio","phone":"0812998877"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}
