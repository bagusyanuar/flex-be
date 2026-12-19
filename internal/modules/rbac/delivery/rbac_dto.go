package delivery

import (
	"time"

	"github.com/bagusyanuar/flex-be/internal/modules/rbac/domain"
)

// CreateRoleRequest defines the payload for creating a new custom role.
type CreateRoleRequest struct {
	Code          string   `json:"code" validate:"required,min=2,max=50"`
	Name          string   `json:"name" validate:"required,min=2,max=100"`
	Description   *string  `json:"description" validate:"omitempty,max=500"`
	PermissionIDs []string `json:"permission_ids" validate:"omitempty,dive,uuid4"`
}

// UpdateRoleRequest defines the payload for updating a role.
type UpdateRoleRequest struct {
	Code        string  `json:"code" validate:"required,min=2,max=50"`
	Name        string  `json:"name" validate:"required,min=2,max=100"`
	Description *string `json:"description" validate:"omitempty,max=500"`
	Status      string  `json:"status" validate:"required,oneof=ACTIVE INACTIVE"`
}

// SyncRolePermissionsRequest defines the payload for saving a role's permission checklist.
type SyncRolePermissionsRequest struct {
	PermissionIDs []string `json:"permission_ids" validate:"present,dive,uuid4"`
}

// AssignUserRolesRequest defines the payload for assigning multiple roles to a user.
type AssignUserRolesRequest struct {
	RoleIDs []string `json:"role_ids" validate:"present,dive,uuid4"`
}

// PermissionResponse represents a single permission item.
type PermissionResponse struct {
	ID          string  `json:"id"`
	Code        string  `json:"code"`
	Module      string  `json:"module"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

// PermissionGroupResponse groups permissions by module for UI checklists.
type PermissionGroupResponse struct {
	Module      string               `json:"module"`
	Permissions []PermissionResponse `json:"permissions"`
}

// RoleResponse represents a role resource.
type RoleResponse struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	IsSystem    bool      `json:"is_system"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// RoleDetailResponse includes the role metadata and its checked permission IDs.
type RoleDetailResponse struct {
	RoleResponse
	PermissionIDs []string `json:"permission_ids"`
}

// RoleLookupResponse represents a minimal role item for UI dropdowns.
type RoleLookupResponse struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// RoleSummaryResponse represents a minimal role attached to a user.
type RoleSummaryResponse struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

func toRoleResponse(r *domain.Role) RoleResponse {
	return RoleResponse{
		ID:          r.ID,
		Code:        r.Code,
		Name:        r.Name,
		Description: r.Description,
		IsSystem:    r.IsSystem,
		Status:      string(r.Status),
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}
}

func toRoleResponses(roles []*domain.Role) []RoleResponse {
	res := make([]RoleResponse, len(roles))
	for i, r := range roles {
		res[i] = toRoleResponse(r)
	}
	return res
}

func toRoleLookupResponses(items []*domain.RoleLookup) []RoleLookupResponse {
	res := make([]RoleLookupResponse, len(items))
	for i, item := range items {
		res[i] = RoleLookupResponse{
			ID:   item.ID,
			Code: item.Code,
			Name: item.Name,
		}
	}
	return res
}

func toPermissionGroupResponses(groups []domain.PermissionGroup) []PermissionGroupResponse {
	res := make([]PermissionGroupResponse, len(groups))
	for i, g := range groups {
		perms := make([]PermissionResponse, len(g.Permissions))
		for j, p := range g.Permissions {
			perms[j] = PermissionResponse{
				ID:          p.ID,
				Code:        p.Code,
				Module:      p.Module,
				Name:        p.Name,
				Description: p.Description,
			}
		}
		res[i] = PermissionGroupResponse{
			Module:      g.Module,
			Permissions: perms,
		}
	}
	return res
}

func toRoleSummaryResponses(items []domain.RoleSummary) []RoleSummaryResponse {
	res := make([]RoleSummaryResponse, len(items))
	for i, r := range items {
		res[i] = RoleSummaryResponse{
			ID:   r.ID,
			Code: r.Code,
			Name: r.Name,
		}
	}
	return res
}
