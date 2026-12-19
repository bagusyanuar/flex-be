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

	"github.com/bagusyanuar/flex-be/internal/modules/auth/delivery"
	"github.com/bagusyanuar/flex-be/internal/modules/auth/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/auth/usecase"
	userdomain "github.com/bagusyanuar/flex-be/internal/modules/user/domain"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/limiter"
	"github.com/bagusyanuar/flex-be/pkg/password"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type stubAuthUserRepo struct {
	users map[string]*userdomain.User
}

func (s *stubAuthUserRepo) GetByID(_ context.Context, id string) (*userdomain.User, error) {
	u, ok := s.users[id]
	if !ok {
		return nil, userdomain.ErrUserNotFound
	}
	return u, nil
}
func (s *stubAuthUserRepo) GetByIDs(_ context.Context, _ []string) ([]*userdomain.User, error) {
	return nil, nil
}
func (s *stubAuthUserRepo) GetByUsername(_ context.Context, username string) (*userdomain.User, error) {
	for _, u := range s.users {
		if u.Username == username {
			return u, nil
		}
	}
	return nil, userdomain.ErrUserNotFound
}
func (s *stubAuthUserRepo) List(_ context.Context, _ userdomain.UserFilter, _ response.PaginationParams) ([]*userdomain.User, int64, error) {
	return nil, 0, nil
}
func (s *stubAuthUserRepo) GetLookup(_ context.Context, _ userdomain.UserLookupFilter, _ response.PaginationParams) ([]*userdomain.UserLookup, int64, error) {
	return nil, 0, nil
}
func (s *stubAuthUserRepo) Create(_ context.Context, u *userdomain.User) error {
	s.users[u.ID] = u
	return nil
}
func (s *stubAuthUserRepo) Update(_ context.Context, u *userdomain.User) error {
	s.users[u.ID] = u
	return nil
}
func (s *stubAuthUserRepo) UpdateLastLogin(_ context.Context, _ string, _ time.Time) error {
	return nil
}
func (s *stubAuthUserRepo) Delete(_ context.Context, _ string) error {
	return nil
}

type stubRefreshRepo struct {
	tokens map[string]*domain.RefreshToken
}

func (s *stubRefreshRepo) Create(_ context.Context, token *domain.RefreshToken) error {
	cp := *token
	s.tokens[token.TokenHash] = &cp
	return nil
}
func (s *stubRefreshRepo) GetByTokenHash(_ context.Context, tokenHash string) (*domain.RefreshToken, error) {
	rt, ok := s.tokens[tokenHash]
	if !ok {
		return nil, domain.ErrInvalidRefreshToken
	}
	cp := *rt
	return &cp, nil
}
func (s *stubRefreshRepo) RevokeByID(_ context.Context, id string, revokedAt time.Time) error {
	for _, rt := range s.tokens {
		if rt.ID == id {
			t := revokedAt
			rt.RevokedAt = &t
		}
	}
	return nil
}
func (s *stubRefreshRepo) RevokeByTokenHash(_ context.Context, tokenHash string, revokedAt time.Time) error {
	if rt, ok := s.tokens[tokenHash]; ok {
		t := revokedAt
		rt.RevokedAt = &t
	}
	return nil
}
func (s *stubRefreshRepo) RevokeAllByUserID(_ context.Context, userID string) error {
	now := time.Now()
	for _, rt := range s.tokens {
		if rt.UserID == userID {
			t := now
			rt.RevokedAt = &t
		}
	}
	return nil
}

func TestAuthHandler_LoginRefreshCookieAndMe(t *testing.T) {
	priv, pub, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	jwtMgr := jwt.NewRSAManager(priv, pub, "flex-test", "flex-test")

	hashed, err := password.Hash("secret123")
	require.NoError(t, err)
	u := userdomain.NewUser("Admin", "admin", nil, hashed)

	userRepo := &stubAuthUserRepo{users: map[string]*userdomain.User{u.ID: u}}
	refreshRepo := &stubRefreshRepo{tokens: make(map[string]*domain.RefreshToken)}

	uc := usecase.NewAuthUsecase(userRepo, refreshRepo, jwtMgr, limiter.NewMemoryRateLimiter(), usecase.AuthConfig{
		AccessExpiration:  15 * time.Minute,
		RefreshExpiration: 24 * time.Hour,
		MaxLoginAttempts:  5,
		LockoutDuration:   time.Minute,
	}, zap.NewNop())

	app := fiber.New()
	api := app.Group("/api/v1")
	delivery.NewAuthHandler(api, uc, jwtMgr, "flex_refresh_token", false)

	// Login sets HttpOnly refresh cookie and returns access token
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"admin","password":"secret123"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	cookies := resp.Cookies()
	require.NotEmpty(t, cookies)
	var refreshCookie *http.Cookie
	for _, ck := range cookies {
		if ck.Name == "flex_refresh_token" {
			refreshCookie = ck
		}
	}
	require.NotNil(t, refreshCookie)
	assert.True(t, refreshCookie.HttpOnly)
	assert.NotEmpty(t, refreshCookie.Value)

	var loginBody struct {
		Success bool                   `json:"success"`
		Data    delivery.LoginResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&loginBody))
	assert.True(t, loginBody.Success)
	assert.NotEmpty(t, loginBody.Data.AccessToken)
	assert.Equal(t, "admin", loginBody.Data.User.Username)

	// /auth/me with Bearer token
	meReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meReq.Header.Set("Authorization", "Bearer "+loginBody.Data.AccessToken)
	meResp, err := app.Test(meReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, meResp.StatusCode)

	// /auth/refresh with cookie
	refReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	refReq.AddCookie(refreshCookie)
	refResp, err := app.Test(refReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, refResp.StatusCode)
}
