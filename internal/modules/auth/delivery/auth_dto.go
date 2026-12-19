package delivery

import (
	"time"

	"github.com/bagusyanuar/flex-be/internal/modules/auth/usecase"
	userdomain "github.com/bagusyanuar/flex-be/internal/modules/user/domain"
)

// LoginRequest defines the payload for username/password authentication.
type LoginRequest struct {
	Username string `json:"username" validate:"required,min=3,max=50"`
	Password string `json:"password" validate:"required,min=1,max=72"`
}

// ChangePasswordRequest defines the payload for changing the authenticated user's password.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required,min=1,max=72"`
	NewPassword     string `json:"new_password" validate:"required,min=8,max=72"`
}

// AuthRoleResponse represents a minimal role attached to the authenticated user.
type AuthRoleResponse struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// AuthUserResponse represents the authenticated user's safe profile and RBAC permissions.
type AuthUserResponse struct {
	ID              string             `json:"id"`
	Name            string             `json:"name"`
	Username        string             `json:"username"`
	Email           *string            `json:"email"`
	Status          string             `json:"status"`
	LastLoginAt     *time.Time         `json:"last_login_at"`
	IsAdministrator bool               `json:"is_administrator"`
	Roles           []AuthRoleResponse `json:"roles"`
	Permissions     []string           `json:"permissions"`
}

// LoginResponse represents the response payload for login and token refresh.
type LoginResponse struct {
	AccessToken string           `json:"access_token"`
	TokenType   string           `json:"token_type"`
	ExpiresIn   int64            `json:"expires_in"`
	User        AuthUserResponse `json:"user"`
}

func toAuthUserResponse(u *userdomain.User, authCtx usecase.UserAuthContext) AuthUserResponse {
	roles := make([]AuthRoleResponse, len(authCtx.Roles))
	for i, r := range authCtx.Roles {
		roles[i] = AuthRoleResponse{
			ID:   r.ID,
			Code: r.Code,
			Name: r.Name,
		}
	}
	perms := authCtx.Permissions
	if perms == nil {
		perms = []string{}
	}
	return AuthUserResponse{
		ID:              u.ID,
		Name:            u.Name,
		Username:        u.Username,
		Email:           u.Email,
		Status:          string(u.Status),
		LastLoginAt:     u.LastLoginAt,
		IsAdministrator: authCtx.IsAdministrator,
		Roles:           roles,
		Permissions:     perms,
	}
}
