package domain

import (
	"context"
	"time"
)

// Permission represents a granular backend-registered capability (<module>.<action>).
type Permission struct {
	ID          string
	Code        string
	Module      string
	Name        string
	Description *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// PermissionGroup groups permissions by module for UI checklist rendering.
type PermissionGroup struct {
	Module      string
	Permissions []*Permission
}

// UserAuthInfo represents the effective authorization state for an authenticated user.
type UserAuthInfo struct {
	IsAdministrator bool
	Roles           []RoleSummary
	Permissions     []string
}

// PermissionRepository defines read/validation operations for permissions.
type PermissionRepository interface {
	ListAll(ctx context.Context) ([]*Permission, error)
	GetByIDs(ctx context.Context, ids []string) ([]*Permission, error)
}
