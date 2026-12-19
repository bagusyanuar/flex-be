package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/auth/domain"
	userdomain "github.com/bagusyanuar/flex-be/internal/modules/user/domain"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/limiter"
	"github.com/bagusyanuar/flex-be/pkg/password"
)

// AuthConfig holds authentication timing and rate-limiting settings.
type AuthConfig struct {
	AccessExpiration  time.Duration
	RefreshExpiration time.Duration
	MaxLoginAttempts  int
	LockoutDuration   time.Duration
}

// LoginInput carries credentials and client metadata for login.
type LoginInput struct {
	Username  string
	Password  string
	UserAgent string
	IPAddress string
}

// RefreshInput carries the raw refresh token and client metadata.
type RefreshInput struct {
	RawRefreshToken string
	UserAgent       string
	IPAddress       string
}

// UserRoleSummary represents a minimal role attached to an authenticated user.
type UserRoleSummary struct {
	ID   string
	Code string
	Name string
}

// UserAuthContext represents effective RBAC roles and permissions for a user.
type UserAuthContext struct {
	IsAdministrator bool
	Roles           []UserRoleSummary
	Permissions     []string
}

// RBACProvider fetches effective RBAC roles and permissions for a user.
type RBACProvider interface {
	GetUserAuthContext(ctx context.Context, userID string) (UserAuthContext, error)
}

// AuthTokens contains the issued access token, refresh token, and user profile.
type AuthTokens struct {
	AccessToken      string
	ExpiresIn        int64
	RefreshToken     string
	RefreshExpiresAt time.Time
	User             *userdomain.User
	AuthContext      UserAuthContext
}

// MeResult contains the authenticated user's profile and effective RBAC context.
type MeResult struct {
	User        *userdomain.User
	AuthContext UserAuthContext
}

// AuthUsecase implements authentication, token rotation, and password change logic.
type AuthUsecase struct {
	userRepo     userdomain.UserRepository
	refreshRepo  domain.RefreshTokenRepository
	rbacProvider RBACProvider
	jwtManager   *jwt.Manager
	rateLimiter  limiter.RateLimiter
	cfg          AuthConfig
	log          *zap.Logger
}

// NewAuthUsecase constructs an AuthUsecase.
func NewAuthUsecase(
	userRepo userdomain.UserRepository,
	refreshRepo domain.RefreshTokenRepository,
	jwtManager *jwt.Manager,
	rateLimiter limiter.RateLimiter,
	cfg AuthConfig,
	log *zap.Logger,
) *AuthUsecase {
	return &AuthUsecase{
		userRepo:    userRepo,
		refreshRepo: refreshRepo,
		jwtManager:  jwtManager,
		rateLimiter: rateLimiter,
		cfg:         cfg,
		log:         log,
	}
}

// SetRBACProvider attaches an optional RBACProvider for populating roles and permissions.
func (uc *AuthUsecase) SetRBACProvider(provider RBACProvider) {
	uc.rbacProvider = provider
}

// Login authenticates a user by username and password and issues an access/refresh token pair.
func (uc *AuthUsecase) Login(ctx context.Context, input LoginInput) (*AuthTokens, error) {
	username := userdomain.NormalizeUsername(input.Username)
	limitKey := fmt.Sprintf("login:%s:%s", input.IPAddress, username)

	if uc.rateLimiter != nil {
		locked, _, err := uc.rateLimiter.CheckLockout(ctx, limitKey)
		if err != nil {
			uc.log.Warn("rate limiter check failed", zap.Error(err))
		} else if locked {
			return nil, domain.ErrTooManyAttempts
		}
	}

	u, err := uc.userRepo.GetByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, userdomain.ErrUserNotFound) {
			uc.recordFailedAttempt(ctx, limitKey)
			return nil, domain.ErrInvalidCredentials
		}
		uc.log.Error("failed to find user on login", zap.String("username", username), zap.Error(err))
		return nil, fmt.Errorf("find user: %w", err)
	}

	if u.Status != userdomain.StatusActive {
		return nil, domain.ErrUserInactive
	}

	if err := password.Compare(u.PasswordHash, input.Password); err != nil {
		uc.recordFailedAttempt(ctx, limitKey)
		return nil, domain.ErrInvalidCredentials
	}

	if uc.rateLimiter != nil {
		_ = uc.rateLimiter.Reset(ctx, limitKey)
	}

	tokens, err := uc.issueTokenPair(ctx, u, input.UserAgent, input.IPAddress)
	if err != nil {
		return nil, err
	}

	if err := uc.userRepo.UpdateLastLogin(ctx, u.ID, time.Now()); err != nil {
		uc.log.Warn("failed to update last_login_at", zap.String("user_id", u.ID), zap.Error(err))
	}

	return tokens, nil
}

// Refresh validates a refresh token, rotates it, and issues a new token pair.
func (uc *AuthUsecase) Refresh(ctx context.Context, input RefreshInput) (*AuthTokens, error) {
	if input.RawRefreshToken == "" {
		return nil, domain.ErrInvalidRefreshToken
	}

	tokenHash := hashToken(input.RawRefreshToken)
	rt, err := uc.refreshRepo.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidRefreshToken) {
			return nil, domain.ErrInvalidRefreshToken
		}
		uc.log.Error("failed to lookup refresh token", zap.Error(err))
		return nil, fmt.Errorf("lookup refresh token: %w", err)
	}

	now := time.Now()
	if rt.RevokedAt != nil {
		// Reuse of a revoked token: revoke all sessions for this user.
		if revokeErr := uc.refreshRepo.RevokeAllByUserID(ctx, rt.UserID); revokeErr != nil {
			uc.log.Error("failed to revoke all sessions after token reuse", zap.String("user_id", rt.UserID), zap.Error(revokeErr))
		}
		return nil, domain.ErrRefreshTokenRevoked
	}

	if !rt.ExpiresAt.After(now) {
		return nil, domain.ErrRefreshTokenExpired
	}

	u, err := uc.userRepo.GetByID(ctx, rt.UserID)
	if err != nil {
		if errors.Is(err, userdomain.ErrUserNotFound) {
			return nil, domain.ErrInvalidRefreshToken
		}
		return nil, fmt.Errorf("get user for refresh: %w", err)
	}

	if u.Status != userdomain.StatusActive {
		_ = uc.refreshRepo.RevokeAllByUserID(ctx, u.ID)
		return nil, domain.ErrUserInactive
	}

	if err := uc.refreshRepo.RevokeByID(ctx, rt.ID, now); err != nil {
		uc.log.Error("failed to revoke rotated refresh token", zap.String("token_id", rt.ID), zap.Error(err))
		return nil, fmt.Errorf("revoke refresh token: %w", err)
	}

	return uc.issueTokenPair(ctx, u, input.UserAgent, input.IPAddress)
}

// Logout revokes the provided refresh token if present.
func (uc *AuthUsecase) Logout(ctx context.Context, rawRefreshToken string) error {
	if rawRefreshToken == "" {
		return nil
	}
	tokenHash := hashToken(rawRefreshToken)
	if err := uc.refreshRepo.RevokeByTokenHash(ctx, tokenHash, time.Now()); err != nil {
		uc.log.Error("failed to revoke refresh token on logout", zap.Error(err))
		return fmt.Errorf("logout: %w", err)
	}
	return nil
}

// Me returns the currently authenticated user's profile and RBAC context.
func (uc *AuthUsecase) Me(ctx context.Context, userID string) (*MeResult, error) {
	u, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if u.Status != userdomain.StatusActive {
		return nil, domain.ErrUserInactive
	}
	return &MeResult{
		User:        u,
		AuthContext: uc.loadAuthContext(ctx, u.ID),
	}, nil
}

// ChangePassword verifies the current password, updates the password, and revokes all sessions.
func (uc *AuthUsecase) ChangePassword(ctx context.Context, userID, currentPassword, newPassword string) error {
	u, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if err := password.Compare(u.PasswordHash, currentPassword); err != nil {
		return domain.ErrInvalidCurrentPassword
	}

	hashed, err := password.Hash(newPassword)
	if err != nil {
		uc.log.Error("failed to hash new password", zap.Error(err))
		return fmt.Errorf("hash password: %w", err)
	}

	u.PasswordHash = hashed
	u.UpdatedAt = time.Now()
	if err := uc.userRepo.Update(ctx, u); err != nil {
		uc.log.Error("failed to update user password", zap.String("user_id", userID), zap.Error(err))
		return fmt.Errorf("update password: %w", err)
	}

	if err := uc.refreshRepo.RevokeAllByUserID(ctx, userID); err != nil {
		uc.log.Error("failed to revoke sessions on change password", zap.String("user_id", userID), zap.Error(err))
		return fmt.Errorf("revoke sessions: %w", err)
	}

	return nil
}

func (uc *AuthUsecase) issueTokenPair(ctx context.Context, u *userdomain.User, userAgent, ipAddress string) (*AuthTokens, error) {
	email := ""
	if u.Email != nil {
		email = *u.Email
	}

	accessToken, err := uc.jwtManager.GenerateToken(jwt.TokenPayload{
		UserID:   u.ID,
		Email:    email,
		Duration: uc.cfg.AccessExpiration,
	})
	if err != nil {
		uc.log.Error("failed to generate access token", zap.String("user_id", u.ID), zap.Error(err))
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	rawRefresh, err := generateRandomToken(32)
	if err != nil {
		uc.log.Error("failed to generate refresh token", zap.Error(err))
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	refreshExpiresAt := time.Now().Add(uc.cfg.RefreshExpiration)
	rt := domain.NewRefreshToken(u.ID, hashToken(rawRefresh), userAgent, ipAddress, refreshExpiresAt)
	if err := uc.refreshRepo.Create(ctx, rt); err != nil {
		uc.log.Error("failed to persist refresh token", zap.String("user_id", u.ID), zap.Error(err))
		return nil, fmt.Errorf("persist refresh token: %w", err)
	}

	return &AuthTokens{
		AccessToken:      accessToken,
		ExpiresIn:        int64(uc.cfg.AccessExpiration.Seconds()),
		RefreshToken:     rawRefresh,
		RefreshExpiresAt: refreshExpiresAt,
		User:             u,
		AuthContext:      uc.loadAuthContext(ctx, u.ID),
	}, nil
}

func (uc *AuthUsecase) loadAuthContext(ctx context.Context, userID string) UserAuthContext {
	if uc.rbacProvider == nil {
		return UserAuthContext{Roles: []UserRoleSummary{}, Permissions: []string{}}
	}
	authCtx, err := uc.rbacProvider.GetUserAuthContext(ctx, userID)
	if err != nil {
		uc.log.Warn("failed to load RBAC auth context", zap.String("user_id", userID), zap.Error(err))
		return UserAuthContext{Roles: []UserRoleSummary{}, Permissions: []string{}}
	}
	return authCtx
}

func (uc *AuthUsecase) recordFailedAttempt(ctx context.Context, key string) {
	if uc.rateLimiter == nil {
		return
	}
	_, _, _, _ = uc.rateLimiter.RecordFailedAttempt(ctx, key, uc.cfg.MaxLoginAttempts, uc.cfg.LockoutDuration)
}

func generateRandomToken(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
