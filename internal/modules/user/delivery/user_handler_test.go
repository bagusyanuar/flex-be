package delivery_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/user/delivery"
	"github.com/bagusyanuar/flex-be/internal/modules/user/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/user/usecase"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type stubUserRepo struct {
	users map[string]*domain.User
}

func newStubUserRepo() *stubUserRepo {
	return &stubUserRepo{users: make(map[string]*domain.User)}
}

func (s *stubUserRepo) GetByID(_ context.Context, id string) (*domain.User, error) {
	u, ok := s.users[id]
	if !ok {
		return nil, domain.ErrUserNotFound
	}
	return u, nil
}
func (s *stubUserRepo) GetByIDs(_ context.Context, _ []string) ([]*domain.User, error) {
	return nil, nil
}
func (s *stubUserRepo) GetByUsername(_ context.Context, username string) (*domain.User, error) {
	for _, u := range s.users {
		if u.Username == username {
			return u, nil
		}
	}
	return nil, domain.ErrUserNotFound
}
func (s *stubUserRepo) List(_ context.Context, _ domain.UserFilter, _ response.PaginationParams) ([]*domain.User, int64, error) {
	var res []*domain.User
	for _, u := range s.users {
		res = append(res, u)
	}
	return res, int64(len(res)), nil
}
func (s *stubUserRepo) GetLookup(_ context.Context, _ domain.UserLookupFilter, _ response.PaginationParams) ([]*domain.UserLookup, int64, error) {
	return []*domain.UserLookup{{ID: "u-1", Name: "Budi"}}, 1, nil
}
func (s *stubUserRepo) Create(_ context.Context, u *domain.User) error {
	s.users[u.ID] = u
	return nil
}
func (s *stubUserRepo) Update(_ context.Context, u *domain.User) error {
	s.users[u.ID] = u
	return nil
}
func (s *stubUserRepo) UpdateLastLogin(_ context.Context, _ string, _ time.Time) error {
	return nil
}
func (s *stubUserRepo) Delete(_ context.Context, id string) error {
	delete(s.users, id)
	return nil
}

func setupUserTestApp(t *testing.T) (*fiber.App, *jwt.Manager, *stubUserRepo) {
	t.Helper()
	priv, pub, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	jwtMgr := jwt.NewRSAManager(priv, pub, "flex-test", "flex-test")

	repo := newStubUserRepo()
	uc := usecase.NewUserUsecase(repo, nil, zap.NewNop())

	app := fiber.New()
	api := app.Group("/api/v1")
	delivery.NewUserHandler(api, uc, jwtMgr, nil)
	return app, jwtMgr, repo
}

func TestUserHandler_LookupRouteOrderAndAuth(t *testing.T) {
	app, jwtMgr, _ := setupUserTestApp(t)

	// Unauthenticated should return 401
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/lookup", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	token, err := jwtMgr.GenerateToken(jwt.TokenPayload{UserID: "user-1", Duration: time.Minute})
	require.NoError(t, err)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/users/lookup", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body struct {
		Success bool                          `json:"success"`
		Data    []delivery.UserLookupResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.True(t, body.Success)
	require.Len(t, body.Data, 1)
	assert.Equal(t, "u-1", body.Data[0].ID)
	assert.Equal(t, "Budi", body.Data[0].Name)
}

func TestUserHandler_CreateAndResetPassword(t *testing.T) {
	app, jwtMgr, repo := setupUserTestApp(t)
	token, err := jwtMgr.GenerateToken(jwt.TokenPayload{UserID: "admin-1", Duration: time.Minute})
	require.NoError(t, err)

	// Invalid payload returns 422
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewBufferString(`{"name":"A"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)

	// Valid create returns 201
	req = httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewBufferString(`{"name":"Kasir Gudang","username":"gudang1","password":"password123"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var createdID string
	for id := range repo.users {
		createdID = id
	}
	require.NotEmpty(t, createdID)

	// Reset password returns 200
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/users/"+createdID+"/reset-password", bytes.NewBufferString(`{"new_password":"newpassword123"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}
