package domain

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/bagusyanuar/flex-be/pkg/response"
)

// Status represents the operational state of a user account.
type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
)

// IsValid checks whether the status is a supported enum value.
func (s Status) IsValid() bool {
	return s == StatusActive || s == StatusInactive
}

// User represents a Web Admin user entity.
type User struct {
	ID           string
	Name         string
	Username     string
	Email        *string
	PasswordHash string
	Status       Status
	LastLoginAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time
}

// NewUser creates a new active User entity with a generated UUID v4 and normalized username.
func NewUser(name, username string, email *string, passwordHash string) *User {
	now := time.Now()
	return &User{
		ID:           uuid.NewString(),
		Name:         strings.TrimSpace(name),
		Username:     NormalizeUsername(username),
		Email:        email,
		PasswordHash: passwordHash,
		Status:       StatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// NormalizeUsername trims whitespace and lowercases a username.
func NormalizeUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

// UserLookup represents a minimal user projection for UI dropdowns/comboboxes.
type UserLookup struct {
	ID   string
	Name string
}

// UserFilter defines filter criteria for listing users.
type UserFilter struct {
	Search string
	Status *Status
}

// UserLookupFilter defines filter criteria for user lookup queries.
type UserLookupFilter struct {
	Search string
}

// UserRepository defines persistence operations for the User entity.
type UserRepository interface {
	GetByID(ctx context.Context, id string) (*User, error)
	GetByIDs(ctx context.Context, ids []string) ([]*User, error)
	GetByUsername(ctx context.Context, username string) (*User, error)
	List(ctx context.Context, filter UserFilter, params response.PaginationParams) ([]*User, int64, error)
	GetLookup(ctx context.Context, filter UserLookupFilter, params response.PaginationParams) ([]*UserLookup, int64, error)
	Create(ctx context.Context, user *User) error
	Update(ctx context.Context, user *User) error
	UpdateLastLogin(ctx context.Context, id string, at time.Time) error
	Delete(ctx context.Context, id string) error
}

// SessionRevoker revokes active sessions/refresh tokens for a user.
type SessionRevoker interface {
	RevokeAllByUserID(ctx context.Context, userID string) error
}
