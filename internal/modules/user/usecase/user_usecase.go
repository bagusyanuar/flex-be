package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/user/domain"
	"github.com/bagusyanuar/flex-be/pkg/password"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// CreateUserInput carries data required to create a new user.
type CreateUserInput struct {
	Name     string
	Username string
	Email    *string
	Password string
}

// UpdateUserInput carries mutable profile fields for a user.
type UpdateUserInput struct {
	Name     string
	Username string
	Email    *string
}

// UserUsecase implements application business rules for user management.
type UserUsecase struct {
	repo           domain.UserRepository
	sessionRevoker domain.SessionRevoker
	log            *zap.Logger
}

// NewUserUsecase constructs a UserUsecase.
func NewUserUsecase(
	repo domain.UserRepository,
	sessionRevoker domain.SessionRevoker,
	log *zap.Logger,
) *UserUsecase {
	return &UserUsecase{
		repo:           repo,
		sessionRevoker: sessionRevoker,
		log:            log,
	}
}

// Create registers a new active user account.
func (uc *UserUsecase) Create(ctx context.Context, input CreateUserInput) (*domain.User, error) {
	username := domain.NormalizeUsername(input.Username)

	existing, err := uc.repo.GetByUsername(ctx, username)
	if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
		uc.log.Error("failed to check existing username", zap.String("username", username), zap.Error(err))
		return nil, fmt.Errorf("check username: %w", err)
	}
	if existing != nil {
		return nil, domain.ErrUsernameAlreadyExists
	}

	hashed, err := password.Hash(input.Password)
	if err != nil {
		uc.log.Error("failed to hash password", zap.Error(err))
		return nil, fmt.Errorf("hash password: %w", err)
	}

	u := domain.NewUser(input.Name, username, normalizeOptionalEmail(input.Email), hashed)
	if err := uc.repo.Create(ctx, u); err != nil {
		uc.log.Error("failed to create user", zap.String("username", username), zap.Error(err))
		return nil, fmt.Errorf("create user: %w", err)
	}

	return u, nil
}

// GetByID retrieves a user by ID.
func (uc *UserUsecase) GetByID(ctx context.Context, id string) (*domain.User, error) {
	u, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		if !errors.Is(err, domain.ErrUserNotFound) {
			uc.log.Error("failed to get user", zap.String("user_id", id), zap.Error(err))
		}
		return nil, err
	}
	return u, nil
}

// List returns a paginated list of users matching the filter.
func (uc *UserUsecase) List(ctx context.Context, filter domain.UserFilter, params response.PaginationParams) ([]*domain.User, int64, error) {
	if filter.Status != nil && !filter.Status.IsValid() {
		return nil, 0, domain.ErrInvalidUserStatus
	}

	users, total, err := uc.repo.List(ctx, filter, params)
	if err != nil {
		uc.log.Error("failed to list users", zap.Error(err))
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	return users, total, nil
}

// GetLookup returns minimal active user records for UI dropdowns.
func (uc *UserUsecase) GetLookup(ctx context.Context, filter domain.UserLookupFilter, params response.PaginationParams) ([]*domain.UserLookup, int64, error) {
	items, total, err := uc.repo.GetLookup(ctx, filter, params)
	if err != nil {
		uc.log.Error("failed to lookup users", zap.Error(err))
		return nil, 0, fmt.Errorf("lookup users: %w", err)
	}
	return items, total, nil
}

// Update updates a user's profile details.
func (uc *UserUsecase) Update(ctx context.Context, id string, input UpdateUserInput) (*domain.User, error) {
	u, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	normalizedUsername := domain.NormalizeUsername(input.Username)
	if normalizedUsername != u.Username {
		existing, err := uc.repo.GetByUsername(ctx, normalizedUsername)
		if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
			uc.log.Error("failed to check existing username on update", zap.String("username", normalizedUsername), zap.Error(err))
			return nil, fmt.Errorf("check username: %w", err)
		}
		if existing != nil && existing.ID != u.ID {
			return nil, domain.ErrUsernameAlreadyExists
		}
	}

	u.Name = strings.TrimSpace(input.Name)
	u.Username = normalizedUsername
	u.Email = normalizeOptionalEmail(input.Email)
	u.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, u); err != nil {
		uc.log.Error("failed to update user", zap.String("user_id", id), zap.Error(err))
		return nil, fmt.Errorf("update user: %w", err)
	}

	return u, nil
}

// UpdateStatus toggles a user's status and revokes active sessions on deactivation.
func (uc *UserUsecase) UpdateStatus(ctx context.Context, actorID, targetID string, status domain.Status) (*domain.User, error) {
	if !status.IsValid() {
		return nil, domain.ErrInvalidUserStatus
	}
	if actorID == targetID && status == domain.StatusInactive {
		return nil, domain.ErrCannotDeactivateSelf
	}

	u, err := uc.repo.GetByID(ctx, targetID)
	if err != nil {
		return nil, err
	}

	u.Status = status
	u.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, u); err != nil {
		uc.log.Error("failed to update user status", zap.String("user_id", targetID), zap.Error(err))
		return nil, fmt.Errorf("update user status: %w", err)
	}

	if status == domain.StatusInactive && uc.sessionRevoker != nil {
		if err := uc.sessionRevoker.RevokeAllByUserID(ctx, targetID); err != nil {
			uc.log.Error("failed to revoke sessions on user deactivation", zap.String("user_id", targetID), zap.Error(err))
			return nil, fmt.Errorf("revoke user sessions: %w", err)
		}
	}

	return u, nil
}

// ResetPassword replaces a user's password and revokes all active refresh tokens.
func (uc *UserUsecase) ResetPassword(ctx context.Context, targetID, newPassword string) error {
	u, err := uc.repo.GetByID(ctx, targetID)
	if err != nil {
		return err
	}

	hashed, err := password.Hash(newPassword)
	if err != nil {
		uc.log.Error("failed to hash reset password", zap.Error(err))
		return fmt.Errorf("hash password: %w", err)
	}

	u.PasswordHash = hashed
	u.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, u); err != nil {
		uc.log.Error("failed to update password on reset", zap.String("user_id", targetID), zap.Error(err))
		return fmt.Errorf("update user password: %w", err)
	}

	if uc.sessionRevoker != nil {
		if err := uc.sessionRevoker.RevokeAllByUserID(ctx, targetID); err != nil {
			uc.log.Error("failed to revoke sessions on password reset", zap.String("user_id", targetID), zap.Error(err))
			return fmt.Errorf("revoke user sessions: %w", err)
		}
	}

	return nil
}

// Delete soft-deletes a user and revokes all active sessions.
func (uc *UserUsecase) Delete(ctx context.Context, actorID, targetID string) error {
	if actorID == targetID {
		return domain.ErrCannotDeleteSelf
	}

	if _, err := uc.repo.GetByID(ctx, targetID); err != nil {
		return err
	}

	if err := uc.repo.Delete(ctx, targetID); err != nil {
		uc.log.Error("failed to delete user", zap.String("user_id", targetID), zap.Error(err))
		return fmt.Errorf("delete user: %w", err)
	}

	if uc.sessionRevoker != nil {
		if err := uc.sessionRevoker.RevokeAllByUserID(ctx, targetID); err != nil {
			uc.log.Error("failed to revoke sessions on user delete", zap.String("user_id", targetID), zap.Error(err))
			return fmt.Errorf("revoke user sessions: %w", err)
		}
	}

	return nil
}

func normalizeOptionalEmail(email *string) *string {
	if email == nil {
		return nil
	}
	trimmed := strings.ToLower(strings.TrimSpace(*email))
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
