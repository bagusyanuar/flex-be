package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/rbac/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/rbac/infrastructure"
	userdomain "github.com/bagusyanuar/flex-be/internal/modules/user/domain"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// CreateRoleInput carries data to create a custom role.
type CreateRoleInput struct {
	Code          string
	Name          string
	Description   *string
	PermissionIDs []string
}

// UpdateRoleInput carries mutable fields for a role.
type UpdateRoleInput struct {
	Code        string
	Name        string
	Description *string
	Status      domain.RoleStatus
}

// RBACUsecase implements dynamic Spatie-style RBAC business rules.
type RBACUsecase struct {
	roleRepo     domain.RoleRepository
	permRepo     domain.PermissionRepository
	userRoleRepo domain.UserRoleRepository
	userRepo     userdomain.UserRepository
	cache        *infrastructure.PermissionCache
	log          *zap.Logger
}

// NewRBACUsecase constructs an RBACUsecase.
func NewRBACUsecase(
	roleRepo domain.RoleRepository,
	permRepo domain.PermissionRepository,
	userRoleRepo domain.UserRoleRepository,
	userRepo userdomain.UserRepository,
	cache *infrastructure.PermissionCache,
	log *zap.Logger,
) *RBACUsecase {
	if cache == nil {
		cache = infrastructure.NewPermissionCache()
	}
	return &RBACUsecase{
		roleRepo:     roleRepo,
		permRepo:     permRepo,
		userRoleRepo: userRoleRepo,
		userRepo:     userRepo,
		cache:        cache,
		log:          log,
	}
}

// ListPermissionsGrouped returns all registered permissions grouped by module for UI checklists.
func (uc *RBACUsecase) ListPermissionsGrouped(ctx context.Context) ([]domain.PermissionGroup, error) {
	perms, err := uc.permRepo.ListAll(ctx)
	if err != nil {
		uc.log.Error("failed to list permissions", zap.Error(err))
		return nil, fmt.Errorf("list permissions: %w", err)
	}

	groupIndex := make(map[string]int)
	groups := make([]domain.PermissionGroup, 0)
	for _, p := range perms {
		idx, exists := groupIndex[p.Module]
		if !exists {
			idx = len(groups)
			groupIndex[p.Module] = idx
			groups = append(groups, domain.PermissionGroup{
				Module:      p.Module,
				Permissions: []*domain.Permission{},
			})
		}
		groups[idx].Permissions = append(groups[idx].Permissions, p)
	}
	return groups, nil
}

// ListRoles returns a paginated list of roles.
func (uc *RBACUsecase) ListRoles(ctx context.Context, filter domain.RoleFilter, params response.PaginationParams) ([]*domain.Role, int64, error) {
	if filter.Status != nil && !filter.Status.IsValid() {
		return nil, 0, domain.ErrInvalidRoleStatus
	}
	roles, total, err := uc.roleRepo.List(ctx, filter, params)
	if err != nil {
		uc.log.Error("failed to list roles", zap.Error(err))
		return nil, 0, fmt.Errorf("list roles: %w", err)
	}
	return roles, total, nil
}

// GetRoleLookup returns active roles for UI dropdowns.
func (uc *RBACUsecase) GetRoleLookup(ctx context.Context, filter domain.RoleLookupFilter, params response.PaginationParams) ([]*domain.RoleLookup, int64, error) {
	items, total, err := uc.roleRepo.GetLookup(ctx, filter, params)
	if err != nil {
		uc.log.Error("failed to lookup roles", zap.Error(err))
		return nil, 0, fmt.Errorf("lookup roles: %w", err)
	}
	return items, total, nil
}

// GetRoleByID returns a role and its assigned permission IDs.
func (uc *RBACUsecase) GetRoleByID(ctx context.Context, id string) (*domain.Role, []string, error) {
	role, err := uc.roleRepo.GetByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	permIDs, err := uc.roleRepo.GetPermissionIDsByRoleID(ctx, id)
	if err != nil {
		uc.log.Error("failed to get role permissions", zap.String("role_id", id), zap.Error(err))
		return nil, nil, fmt.Errorf("get role permissions: %w", err)
	}
	return role, permIDs, nil
}

// CreateRole creates a new custom role and optionally assigns permissions.
func (uc *RBACUsecase) CreateRole(ctx context.Context, input CreateRoleInput) (*domain.Role, []string, error) {
	code := domain.NormalizeRoleCode(input.Code)
	existing, err := uc.roleRepo.GetByCode(ctx, code)
	if err != nil && !errors.Is(err, domain.ErrRoleNotFound) {
		uc.log.Error("failed to check role code", zap.String("code", code), zap.Error(err))
		return nil, nil, fmt.Errorf("check role code: %w", err)
	}
	if existing != nil {
		return nil, nil, domain.ErrRoleCodeAlreadyExists
	}

	permIDs := uniqueStrings(input.PermissionIDs)
	if len(permIDs) > 0 {
		if err := uc.validatePermissionIDs(ctx, permIDs); err != nil {
			return nil, nil, err
		}
	}

	role := domain.NewRole(code, input.Name, input.Description)
	if err := uc.roleRepo.Create(ctx, role); err != nil {
		uc.log.Error("failed to create role", zap.String("code", code), zap.Error(err))
		return nil, nil, fmt.Errorf("create role: %w", err)
	}

	if len(permIDs) > 0 {
		if err := uc.roleRepo.SyncPermissions(ctx, role.ID, permIDs); err != nil {
			uc.log.Error("failed to sync permissions on create role", zap.String("role_id", role.ID), zap.Error(err))
			return nil, nil, fmt.Errorf("sync role permissions: %w", err)
		}
	}

	return role, permIDs, nil
}

// UpdateRole updates a role's metadata and status.
func (uc *RBACUsecase) UpdateRole(ctx context.Context, id string, input UpdateRoleInput) (*domain.Role, error) {
	if !input.Status.IsValid() {
		return nil, domain.ErrInvalidRoleStatus
	}

	role, err := uc.roleRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	normalizedCode := domain.NormalizeRoleCode(input.Code)
	if role.IsSystem && normalizedCode != role.Code {
		return nil, domain.ErrCannotModifySystemRoleCode
	}
	if role.IsSystem && input.Status != domain.RoleStatusActive {
		return nil, domain.ErrCannotDeleteSystemRole
	}

	if normalizedCode != role.Code {
		existing, err := uc.roleRepo.GetByCode(ctx, normalizedCode)
		if err != nil && !errors.Is(err, domain.ErrRoleNotFound) {
			uc.log.Error("failed to check role code on update", zap.String("code", normalizedCode), zap.Error(err))
			return nil, fmt.Errorf("check role code: %w", err)
		}
		if existing != nil && existing.ID != role.ID {
			return nil, domain.ErrRoleCodeAlreadyExists
		}
	}

	role.Code = normalizedCode
	role.Name = strings.TrimSpace(input.Name)
	role.Description = input.Description
	role.Status = input.Status
	role.UpdatedAt = time.Now()

	if err := uc.roleRepo.Update(ctx, role); err != nil {
		uc.log.Error("failed to update role", zap.String("role_id", id), zap.Error(err))
		return nil, fmt.Errorf("update role: %w", err)
	}

	uc.cache.InvalidateAll()
	return role, nil
}

// SyncRolePermissions replaces the checklist of permissions assigned to a role.
func (uc *RBACUsecase) SyncRolePermissions(ctx context.Context, roleID string, permissionIDs []string) ([]string, error) {
	if _, err := uc.roleRepo.GetByID(ctx, roleID); err != nil {
		return nil, err
	}

	uniqueIDs := uniqueStrings(permissionIDs)
	if len(uniqueIDs) > 0 {
		if err := uc.validatePermissionIDs(ctx, uniqueIDs); err != nil {
			return nil, err
		}
	}

	if err := uc.roleRepo.SyncPermissions(ctx, roleID, uniqueIDs); err != nil {
		uc.log.Error("failed to sync role permissions", zap.String("role_id", roleID), zap.Error(err))
		return nil, fmt.Errorf("sync role permissions: %w", err)
	}

	uc.cache.InvalidateAll()
	return uniqueIDs, nil
}

// DeleteRole soft-deletes a non-system role.
func (uc *RBACUsecase) DeleteRole(ctx context.Context, id string) error {
	role, err := uc.roleRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if role.IsSystem {
		return domain.ErrCannotDeleteSystemRole
	}

	if err := uc.roleRepo.Delete(ctx, id); err != nil {
		uc.log.Error("failed to delete role", zap.String("role_id", id), zap.Error(err))
		return fmt.Errorf("delete role: %w", err)
	}

	uc.cache.InvalidateAll()
	return nil
}

// AssignUserRoles replaces the set of roles assigned to a user (multi-role).
func (uc *RBACUsecase) AssignUserRoles(ctx context.Context, userID string, roleIDs []string) ([]domain.RoleSummary, error) {
	if _, err := uc.userRepo.GetByID(ctx, userID); err != nil {
		return nil, err
	}

	uniqueIDs := uniqueStrings(roleIDs)
	if len(uniqueIDs) > 0 {
		found, err := uc.roleRepo.GetByIDs(ctx, uniqueIDs)
		if err != nil {
			uc.log.Error("failed to validate role IDs", zap.Error(err))
			return nil, fmt.Errorf("validate roles: %w", err)
		}
		if len(found) != len(uniqueIDs) {
			return nil, domain.ErrRoleNotFound
		}
	}

	if err := uc.userRoleRepo.SyncUserRoles(ctx, userID, uniqueIDs); err != nil {
		uc.log.Error("failed to assign user roles", zap.String("user_id", userID), zap.Error(err))
		return nil, fmt.Errorf("assign user roles: %w", err)
	}

	uc.cache.InvalidateUser(userID)
	return uc.userRoleRepo.GetActiveRolesByUserID(ctx, userID)
}

// GetUserAuthInfo returns cached or freshly loaded roles & effective permissions for a user.
func (uc *RBACUsecase) GetUserAuthInfo(ctx context.Context, userID string) (domain.UserAuthInfo, error) {
	if entry, ok := uc.cache.Get(userID); ok {
		return domain.UserAuthInfo{
			IsAdministrator: entry.IsAdministrator,
			Roles:           entry.Roles,
			Permissions:     entry.Permissions,
		}, nil
	}

	roles, err := uc.userRoleRepo.GetActiveRolesByUserID(ctx, userID)
	if err != nil {
		return domain.UserAuthInfo{}, fmt.Errorf("get active user roles: %w", err)
	}

	isAdmin := false
	for _, r := range roles {
		if r.Code == domain.AdministratorRoleCode {
			isAdmin = true
			break
		}
	}

	var perms []string
	if isAdmin {
		allPerms, err := uc.permRepo.ListAll(ctx)
		if err != nil {
			return domain.UserAuthInfo{}, fmt.Errorf("list all permissions for admin: %w", err)
		}
		perms = make([]string, len(allPerms))
		for i, p := range allPerms {
			perms[i] = p.Code
		}
	} else {
		perms, err = uc.userRoleRepo.GetActivePermissionCodesByUserID(ctx, userID)
		if err != nil {
			return domain.UserAuthInfo{}, fmt.Errorf("get active user permissions: %w", err)
		}
	}

	info := domain.UserAuthInfo{
		IsAdministrator: isAdmin,
		Roles:           roles,
		Permissions:     perms,
	}
	uc.cache.Set(userID, info)
	return info, nil
}

// HasPermission implements middleware.PermissionChecker.
func (uc *RBACUsecase) HasPermission(ctx context.Context, userID, permissionCode string) (bool, error) {
	if entry, ok := uc.cache.Get(userID); ok {
		if entry.IsAdministrator {
			return true, nil
		}
		_, allowed := entry.PermissionSet[permissionCode]
		return allowed, nil
	}

	info, err := uc.GetUserAuthInfo(ctx, userID)
	if err != nil {
		return false, err
	}
	if info.IsAdministrator {
		return true, nil
	}
	for _, p := range info.Permissions {
		if p == permissionCode {
			return true, nil
		}
	}
	return false, nil
}

func (uc *RBACUsecase) validatePermissionIDs(ctx context.Context, ids []string) error {
	perms, err := uc.permRepo.GetByIDs(ctx, ids)
	if err != nil {
		uc.log.Error("failed to validate permission IDs", zap.Error(err))
		return fmt.Errorf("validate permissions: %w", err)
	}
	if len(perms) != len(ids) {
		return domain.ErrPermissionNotFound
	}
	return nil
}

func uniqueStrings(items []string) []string {
	if len(items) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(items))
	res := make([]string, 0, len(items))
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; !ok {
			seen[trimmed] = struct{}{}
			res = append(res, trimmed)
		}
	}
	return res
}
