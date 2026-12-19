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

	"github.com/bagusyanuar/flex-be/internal/modules/uom/delivery"
	"github.com/bagusyanuar/flex-be/internal/modules/uom/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/uom/usecase"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type stubUoMRepo struct {
	items map[string]*domain.UoM
}

func newStubUoMRepo() *stubUoMRepo {
	return &stubUoMRepo{items: make(map[string]*domain.UoM)}
}

func (s *stubUoMRepo) GetByID(_ context.Context, id string) (*domain.UoM, error) {
	u, ok := s.items[id]
	if !ok {
		return nil, domain.ErrUoMNotFound
	}
	return u, nil
}

func (s *stubUoMRepo) GetByIDs(_ context.Context, ids []string) ([]*domain.UoM, error) {
	res := make([]*domain.UoM, 0, len(ids))
	for _, id := range ids {
		if u, ok := s.items[id]; ok {
			res = append(res, u)
		}
	}
	return res, nil
}

func (s *stubUoMRepo) GetByCode(_ context.Context, code string) (*domain.UoM, error) {
	normalized := domain.NormalizeCode(code)
	for _, u := range s.items {
		if u.Code == normalized {
			return u, nil
		}
	}
	return nil, domain.ErrUoMNotFound
}

func (s *stubUoMRepo) List(_ context.Context, _ domain.UoMFilter, _ response.PaginationParams) ([]*domain.UoM, int64, error) {
	res := make([]*domain.UoM, 0, len(s.items))
	for _, u := range s.items {
		res = append(res, u)
	}
	return res, int64(len(res)), nil
}

func (s *stubUoMRepo) GetLookup(_ context.Context, _ domain.UoMLookupFilter, _ response.PaginationParams) ([]*domain.UoMLookup, int64, error) {
	return []*domain.UoMLookup{
		{ID: "uom-1", Code: "ROLL", Name: "Roll", AllowDecimal: false},
	}, 1, nil
}

func (s *stubUoMRepo) Create(_ context.Context, u *domain.UoM) error {
	s.items[u.ID] = u
	return nil
}

func (s *stubUoMRepo) Update(_ context.Context, u *domain.UoM) error {
	s.items[u.ID] = u
	return nil
}

func (s *stubUoMRepo) Delete(_ context.Context, id string) error {
	delete(s.items, id)
	return nil
}

func setupUoMTestApp(t *testing.T) (*fiber.App, *jwt.Manager, *stubUoMRepo) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	pub := &priv.PublicKey
	jwtMgr := jwt.NewRSAManager(priv, pub, "flex-test", "flex-test")

	repo := newStubUoMRepo()
	uc := usecase.NewUoMUsecase(repo, zap.NewNop())

	app := fiber.New()
	api := app.Group("/api/v1")
	delivery.NewUoMHandler(api, uc, jwtMgr, nil)
	return app, jwtMgr, repo
}

func TestUoMHandler_LookupRouteOrderAndAuth(t *testing.T) {
	app, jwtMgr, _ := setupUoMTestApp(t)

	// Unauthenticated should return 401
	req := httptest.NewRequest(http.MethodGet, "/api/v1/uoms/lookup", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	token, err := jwtMgr.GenerateToken(jwt.TokenPayload{UserID: "user-1", Duration: time.Minute})
	require.NoError(t, err)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/uoms/lookup", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body struct {
		Success bool                         `json:"success"`
		Data    []delivery.UoMLookupResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.True(t, body.Success)
	require.Len(t, body.Data, 1)
	assert.Equal(t, "ROLL", body.Data[0].Code)
}

func TestUoMHandler_CreateAndUpdateStatus(t *testing.T) {
	app, jwtMgr, repo := setupUoMTestApp(t)
	token, err := jwtMgr.GenerateToken(jwt.TokenPayload{UserID: "user-1", Duration: time.Minute})
	require.NoError(t, err)

	// Invalid payload -> 422
	req := httptest.NewRequest(http.MethodPost, "/api/v1/uoms", bytes.NewBufferString(`{"code":""}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)

	// Valid create -> 201
	req = httptest.NewRequest(http.MethodPost, "/api/v1/uoms", bytes.NewBufferString(`{"code":"dus","name":"Dus"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	// Duplicate code -> 409
	req = httptest.NewRequest(http.MethodPost, "/api/v1/uoms", bytes.NewBufferString(`{"code":"DUS","name":"Dus 2"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusConflict, resp.StatusCode)

	var createdID string
	for id := range repo.items {
		createdID = id
	}

	// Update status -> 200
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/uoms/"+createdID+"/status", bytes.NewBufferString(`{"status":"INACTIVE"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}
