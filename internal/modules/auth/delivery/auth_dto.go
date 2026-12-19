package delivery

import (
	"time"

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

// AuthUserResponse represents the authenticated user's safe profile.
type AuthUserResponse struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Username    string     `json:"username"`
	Email       *string    `json:"email"`
	Status      string     `json:"status"`
	LastLoginAt *time.Time `json:"last_login_at"`
}

// LoginResponse represents the response payload for login and token refresh.
type LoginResponse struct {
	AccessToken string           `json:"access_token"`
	TokenType   string           `json:"token_type"`
	ExpiresIn   int64            `json:"expires_in"`
	User        AuthUserResponse `json:"user"`
}

func toAuthUserResponse(u *userdomain.User) AuthUserResponse {
	return AuthUserResponse{
		ID:          u.ID,
		Name:        u.Name,
		Username:    u.Username,
		Email:       u.Email,
		Status:      string(u.Status),
		LastLoginAt: u.LastLoginAt,
	}
}
