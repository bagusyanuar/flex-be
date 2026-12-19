package domain

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/bagusyanuar/flex-be/pkg/response"
)

const AdministratorRoleCode = "ADMINISTRATOR"

// RoleStatus represents the active state of a role.
type RoleStatus string

const (
	RoleStatusActive   RoleStatus = "ACTIVE"
	RoleStatusInactive RoleStatus = "INACTIVE"
)

// IsValid checks whether the status is a valid enum value.
func (s RoleStatus) IsValid() bool {
	return s == RoleStatusActive || s == RoleStatusInactive
}

// Role represents a dynamic RBAC role.
type Role struct {
	ID          string
	Code        string
	Name        string
	Description *string
	IsSystem    bool
	Status      RoleStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

// NewRole creates a new active non-system role with normalized uppercase code.
func NewRole(code, name string, description *string) *Role {
	now := time.Now()
	return &Role{
		ID:          uuid.NewString(),
		Code:        NormalizeRoleCode(code),
		Name:        strings.TrimSpace(name),
		Description: description,
		IsSystem:    false,
		Status:      RoleStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// NormalizeRoleCode trims whitespace and uppercases a role code.
func NormalizeRoleCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

// RoleLookup represents a lightweight role projection for UI dropdowns.
type RoleLookup struct {
	ID   string
	Code string
	Name string
}

// RoleSummary represents a minimal role summary attached to a user.
type RoleSummary struct {
	ID   string
	Code string
	Name string
}

// RoleFilter defines filter criteria for listing roles.
type RoleFilter struct {
	Search string
	Status *RoleStatus
}

// RoleLookupFilter defines filter criteria for role lookup queries.
type RoleLookupFilter struct {
	Search string
}

// RoleRepository defines persistence operations for roles and role-permission mappings.
type RoleRepository interface {
	GetByID(ctx context.Context, id string) (*Role, error)
	GetByIDs(ctx context.Context, ids []string) ([]*Role, error)
	GetByCode(ctx context.Context, code string) (*Role, error)
	List(ctx context.Context, filter RoleFilter, params response.PaginationParams) ([]*Role, int64, error)
	GetLookup(ctx context.Context, filter RoleLookupFilter, params response.PaginationParams) ([]*RoleLookup, int64, error)
	Create(ctx context.Context, role *Role) error
	Update(ctx context.Context, role *Role) error
	Delete(ctx context.Context, id string) error

	GetPermissionIDsByRoleID(ctx context.Context, roleID string) ([]string, error)
	SyncPermissions(ctx context.Context, roleID string, permissionIDs []string) error
}

// UserRoleRepository defines persistence operations for multi-role assignment per user.
type UserRoleRepository interface {
	GetActiveRolesByUserID(ctx context.Context, userID string) ([]RoleSummary, error)
	GetActivePermissionCodesByUserID(ctx context.Context, userID string) ([]string, error)
	SyncUserRoles(ctx context.Context, userID string, roleIDs []string) error
}
