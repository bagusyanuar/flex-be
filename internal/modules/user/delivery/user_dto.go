package delivery

import (
	"time"

	"github.com/bagusyanuar/flex-be/internal/modules/user/domain"
)

// CreateUserRequest defines the payload for creating a user.
type CreateUserRequest struct {
	Name     string  `json:"name" validate:"required,min=2,max=150"`
	Username string  `json:"username" validate:"required,min=3,max=50,alphanum"`
	Email    *string `json:"email" validate:"omitempty,email,max=255"`
	Password string  `json:"password" validate:"required,min=8,max=72"`
}

// UpdateUserRequest defines the payload for updating a user profile.
type UpdateUserRequest struct {
	Name     string  `json:"name" validate:"required,min=2,max=150"`
	Username string  `json:"username" validate:"required,min=3,max=50,alphanum"`
	Email    *string `json:"email" validate:"omitempty,email,max=255"`
}

// UpdateUserStatusRequest defines the payload for toggling user status.
type UpdateUserStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=ACTIVE INACTIVE"`
}

// ResetPasswordRequest defines the payload for resetting a user's password.
type ResetPasswordRequest struct {
	NewPassword string `json:"new_password" validate:"required,min=8,max=72"`
}

// UserResponse represents the standard user API response.
type UserResponse struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Username    string     `json:"username"`
	Email       *string    `json:"email"`
	Status      string     `json:"status"`
	LastLoginAt *time.Time `json:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// UserLookupResponse represents a minimal safe user projection for UI dropdowns.
type UserLookupResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func toUserResponse(u *domain.User) UserResponse {
	return UserResponse{
		ID:          u.ID,
		Name:        u.Name,
		Username:    u.Username,
		Email:       u.Email,
		Status:      string(u.Status),
		LastLoginAt: u.LastLoginAt,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
	}
}

func toUserResponses(users []*domain.User) []UserResponse {
	res := make([]UserResponse, len(users))
	for i, u := range users {
		res[i] = toUserResponse(u)
	}
	return res
}

func toUserLookupResponses(items []*domain.UserLookup) []UserLookupResponse {
	res := make([]UserLookupResponse, len(items))
	for i, item := range items {
		res[i] = UserLookupResponse{
			ID:   item.ID,
			Name: item.Name,
		}
	}
	return res
}
