package infrastructure

import (
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/internal/modules/rbac/domain"
)

// RoleModel represents the GORM persistence model for roles.
type RoleModel struct {
	ID          string         `gorm:"column:id;type:uuid;primaryKey"`
	Code        string         `gorm:"column:code;type:varchar(50);not null"`
	Name        string         `gorm:"column:name;type:varchar(100);not null"`
	Description *string        `gorm:"column:description;type:text"`
	IsSystem    bool           `gorm:"column:is_system;not null;default:false"`
	Status      string         `gorm:"column:status;type:varchar(20);not null;default:ACTIVE"`
	CreatedAt   time.Time      `gorm:"column:created_at;type:timestamptz;not null"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;type:timestamptz;not null"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz;index"`
}

func (RoleModel) TableName() string {
	return "roles"
}

func (m *RoleModel) ToDomain() *domain.Role {
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}
	return &domain.Role{
		ID:          m.ID,
		Code:        m.Code,
		Name:        m.Name,
		Description: m.Description,
		IsSystem:    m.IsSystem,
		Status:      domain.RoleStatus(m.Status),
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
		DeletedAt:   deletedAt,
	}
}

func RoleFromDomain(r *domain.Role) *RoleModel {
	var deletedAt gorm.DeletedAt
	if r.DeletedAt != nil {
		deletedAt = gorm.DeletedAt{Time: *r.DeletedAt, Valid: true}
	}
	return &RoleModel{
		ID:          r.ID,
		Code:        r.Code,
		Name:        r.Name,
		Description: r.Description,
		IsSystem:    r.IsSystem,
		Status:      string(r.Status),
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
		DeletedAt:   deletedAt,
	}
}

// PermissionModel represents the GORM persistence model for permissions.
type PermissionModel struct {
	ID          string    `gorm:"column:id;type:uuid;primaryKey"`
	Code        string    `gorm:"column:code;type:varchar(100);not null;uniqueIndex"`
	Module      string    `gorm:"column:module;type:varchar(50);not null;index"`
	Name        string    `gorm:"column:name;type:varchar(150);not null"`
	Description *string   `gorm:"column:description;type:text"`
	CreatedAt   time.Time `gorm:"column:created_at;type:timestamptz;not null"`
	UpdatedAt   time.Time `gorm:"column:updated_at;type:timestamptz;not null"`
}

func (PermissionModel) TableName() string {
	return "permissions"
}

func (m *PermissionModel) ToDomain() *domain.Permission {
	return &domain.Permission{
		ID:          m.ID,
		Code:        m.Code,
		Module:      m.Module,
		Name:        m.Name,
		Description: m.Description,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

// RolePermissionModel represents the pivot table role_permissions.
type RolePermissionModel struct {
	RoleID       string    `gorm:"column:role_id;type:uuid;primaryKey"`
	PermissionID string    `gorm:"column:permission_id;type:uuid;primaryKey"`
	CreatedAt    time.Time `gorm:"column:created_at;type:timestamptz;not null"`
}

func (RolePermissionModel) TableName() string {
	return "role_permissions"
}

// UserRoleModel represents the pivot table user_roles.
type UserRoleModel struct {
	UserID    string    `gorm:"column:user_id;type:uuid;primaryKey"`
	RoleID    string    `gorm:"column:role_id;type:uuid;primaryKey"`
	CreatedAt time.Time `gorm:"column:created_at;type:timestamptz;not null"`
}

func (UserRoleModel) TableName() string {
	return "user_roles"
}
