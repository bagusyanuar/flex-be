package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/auth/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/auth/usecase"
	userdomain "github.com/bagusyanuar/flex-be/internal/modules/user/domain"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/limiter"
	"github.com/bagusyanuar/flex-be/pkg/password"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type mockAuthUserRepo struct {
	users map[string]*userdomain.User
}

func (m *mockAuthUserRepo) GetByID(_ context.Context, id string) (*userdomain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, userdomain.ErrUserNotFound
	}
	cp := *u
	return &cp, nil
}
func (m *mockAuthUserRepo) GetByIDs(_ context.Context, _ []string) ([]*userdomain.User, error) {
	return nil, nil
}
func (m *mockAuthUserRepo) GetByUsername(_ context.Context, username string) (*userdomain.User, error) {
	norm := userdomain.NormalizeUsername(username)
	for _, u := range m.users {
		if u.Username == norm {
			cp := *u
			return &cp, nil
		}
	}
	return nil, userdomain.ErrUserNotFound
}
func (m *mockAuthUserRepo) List(_ context.Context, _ userdomain.UserFilter, _ response.PaginationParams) ([]*userdomain.User, int64, error) {
	return nil, 0, nil
}
func (m *mockAuthUserRepo) GetLookup(_ context.Context, _ userdomain.UserLookupFilter, _ response.PaginationParams) ([]*userdomain.UserLookup, int64, error) {
	return nil, 0, nil
}
func (m *mockAuthUserRepo) Create(_ context.Context, u *userdomain.User) error {
	m.users[u.ID] = u
	return nil
}
func (m *mockAuthUserRepo) Update(_ context.Context, u *userdomain.User) error {
	m.users[u.ID] = u
	return nil
}
func (m *mockAuthUserRepo) UpdateLastLogin(_ context.Context, _ string, _ time.Time) error {
	return nil
}
func (m *mockAuthUserRepo) Delete(_ context.Context, _ string) error {
	return nil
}

type mockRefreshRepo struct {
	tokens map[string]*domain.RefreshToken
}

func newMockRefreshRepo() *mockRefreshRepo {
	return &mockRefreshRepo{tokens: make(map[string]*domain.RefreshToken)}
}

func (m *mockRefreshRepo) Create(_ context.Context, token *domain.RefreshToken) error {
	cp := *token
	m.tokens[token.TokenHash] = &cp
	return nil
}

func (m *mockRefreshRepo) GetByTokenHash(_ context.Context, tokenHash string) (*domain.RefreshToken, error) {
	rt, ok := m.tokens[tokenHash]
	if !ok {
		return nil, domain.ErrInvalidRefreshToken
	}
	cp := *rt
	return &cp, nil
}

func (m *mockRefreshRepo) RevokeByID(_ context.Context, id string, revokedAt time.Time) error {
	for _, rt := range m.tokens {
		if rt.ID == id && rt.RevokedAt == nil {
			t := revokedAt
			rt.RevokedAt = &t
		}
	}
	return nil
}

func (m *mockRefreshRepo) RevokeByTokenHash(_ context.Context, tokenHash string, revokedAt time.Time) error {
	if rt, ok := m.tokens[tokenHash]; ok && rt.RevokedAt == nil {
		t := revokedAt
		rt.RevokedAt = &t
	}
	return nil
}

func (m *mockRefreshRepo) RevokeAllByUserID(_ context.Context, userID string) error {
	now := time.Now()
	for _, rt := range m.tokens {
		if rt.UserID == userID && rt.RevokedAt == nil {
			t := now
			rt.RevokedAt = &t
		}
	}
	return nil
}

func setupAuthUsecase(t *testing.T) (*usecase.AuthUsecase, *mockAuthUserRepo, *mockRefreshRepo) {
	t.Helper()
	priv, pub, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	jwtMgr := jwt.NewRSAManager(priv, pub, "flex-test", "flex-test")

	userRepo := &mockAuthUserRepo{users: make(map[string]*userdomain.User)}
	refreshRepo := newMockRefreshRepo()

	hashed, err := password.Hash("secret123")
	require.NoError(t, err)
	u := userdomain.NewUser("Admin", "admin", nil, hashed)
	userRepo.users[u.ID] = u

	uc := usecase.NewAuthUsecase(userRepo, refreshRepo, jwtMgr, limiter.NewMemoryRateLimiter(), usecase.AuthConfig{
		AccessExpiration:  15 * time.Minute,
		RefreshExpiration: 24 * time.Hour,
		MaxLoginAttempts:  3,
		LockoutDuration:   time.Minute,
	}, zap.NewNop())

	return uc, userRepo, refreshRepo
}

func TestAuthUsecase_LoginRefreshLogout(t *testing.T) {
	uc, _, _ := setupAuthUsecase(t)
	ctx := context.Background()

	// Login success
	tokens, err := uc.Login(ctx, usecase.LoginInput{
		Username:  "Admin",
		Password:  "secret123",
		IPAddress: "127.0.0.1",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, tokens.AccessToken)
	assert.NotEmpty(t, tokens.RefreshToken)

	// Refresh rotates token
	rotated, err := uc.Refresh(ctx, usecase.RefreshInput{
		RawRefreshToken: tokens.RefreshToken,
		IPAddress:       "127.0.0.1",
	})
	require.NoError(t, err)
	assert.NotEqual(t, tokens.RefreshToken, rotated.RefreshToken)

	// Reusing old token triggers revocation of all sessions
	_, err = uc.Refresh(ctx, usecase.RefreshInput{
		RawRefreshToken: tokens.RefreshToken,
		IPAddress:       "127.0.0.1",
	})
	assert.ErrorIs(t, err, domain.ErrRefreshTokenRevoked)

	// Previously rotated token should now also be revoked
	_, err = uc.Refresh(ctx, usecase.RefreshInput{
		RawRefreshToken: rotated.RefreshToken,
		IPAddress:       "127.0.0.1",
	})
	assert.ErrorIs(t, err, domain.ErrRefreshTokenRevoked)
}

func TestAuthUsecase_LoginRateLimitAndInactive(t *testing.T) {
	uc, userRepo, _ := setupAuthUsecase(t)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		_, err := uc.Login(ctx, usecase.LoginInput{
			Username:  "admin",
			Password:  "wrong",
			IPAddress: "10.0.0.1",
		})
		assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
	}

	// 4th attempt should lock out
	_, err := uc.Login(ctx, usecase.LoginInput{
		Username:  "admin",
		Password:  "secret123",
		IPAddress: "10.0.0.1",
	})
	assert.ErrorIs(t, err, domain.ErrTooManyAttempts)

	// Inactive user from another IP
	for _, u := range userRepo.users {
		u.Status = userdomain.StatusInactive
	}
	_, err = uc.Login(ctx, usecase.LoginInput{
		Username:  "admin",
		Password:  "secret123",
		IPAddress: "10.0.0.2",
	})
	assert.ErrorIs(t, err, domain.ErrUserInactive)
}

func TestAuthUsecase_ChangePasswordRevokesTokens(t *testing.T) {
	uc, userRepo, _ := setupAuthUsecase(t)
	ctx := context.Background()

	tokens, err := uc.Login(ctx, usecase.LoginInput{
		Username:  "admin",
		Password:  "secret123",
		IPAddress: "127.0.0.1",
	})
	require.NoError(t, err)

	var uid string
	for id := range userRepo.users {
		uid = id
	}

	err = uc.ChangePassword(ctx, uid, "wrong", "newpass123")
	assert.ErrorIs(t, err, domain.ErrInvalidCurrentPassword)

	err = uc.ChangePassword(ctx, uid, "secret123", "newpass123")
	require.NoError(t, err)

	// Old refresh token should be revoked
	_, err = uc.Refresh(ctx, usecase.RefreshInput{RawRefreshToken: tokens.RefreshToken})
	assert.ErrorIs(t, err, domain.ErrRefreshTokenRevoked)
}
