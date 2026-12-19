package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/rbac/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/rbac/infrastructure"
	"github.com/bagusyanuar/flex-be/internal/modules/rbac/usecase"
	userdomain "github.com/bagusyanuar/flex-be/internal/modules/user/domain"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type mockRoleRepo struct {
	roles map[string]*domain.Role
	perms map[string][]string
}

func newMockRoleRepo() *mockRoleRepo {
	return &mockRoleRepo{
		roles: make(map[string]*domain.Role),
		perms: make(map[string][]string),
	}
}

func (m *mockRoleRepo) GetByID(_ context.Context, id string) (*domain.Role, error) {
	r, ok := m.roles[id]
	if !ok {
		return nil, domain.ErrRoleNotFound
	}
	cp := *r
	return &cp, nil
}
func (m *mockRoleRepo) GetByIDs(_ context.Context, ids []string) ([]*domain.Role, error) {
	var res []*domain.Role
	for _, id := range ids {
		if r, ok := m.roles[id]; ok {
			cp := *r
			res = append(res, &cp)
		}
	}
	return res, nil
}
func (m *mockRoleRepo) GetByCode(_ context.Context, code string) (*domain.Role, error) {
	norm := domain.NormalizeRoleCode(code)
	for _, r := range m.roles {
		if r.Code == norm {
			cp := *r
			return &cp, nil
		}
	}
	return nil, domain.ErrRoleNotFound
}
func (m *mockRoleRepo) List(_ context.Context, _ domain.RoleFilter, _ response.PaginationParams) ([]*domain.Role, int64, error) {
	var res []*domain.Role
	for _, r := range m.roles {
		res = append(res, r)
	}
	return res, int64(len(res)), nil
}
func (m *mockRoleRepo) GetLookup(_ context.Context, _ domain.RoleLookupFilter, _ response.PaginationParams) ([]*domain.RoleLookup, int64, error) {
	return nil, 0, nil
}
func (m *mockRoleRepo) Create(_ context.Context, role *domain.Role) error {
	cp := *role
	m.roles[role.ID] = &cp
	return nil
}
func (m *mockRoleRepo) Update(_ context.Context, role *domain.Role) error {
	cp := *role
	m.roles[role.ID] = &cp
	return nil
}
func (m *mockRoleRepo) Delete(_ context.Context, id string) error {
	delete(m.roles, id)
	return nil
}
func (m *mockRoleRepo) GetPermissionIDsByRoleID(_ context.Context, roleID string) ([]string, error) {
	return m.perms[roleID], nil
}
func (m *mockRoleRepo) SyncPermissions(_ context.Context, roleID string, permissionIDs []string) error {
	m.perms[roleID] = append([]string(nil), permissionIDs...)
	return nil
}

type mockPermRepo struct {
	items map[string]*domain.Permission
}

func (m *mockPermRepo) ListAll(_ context.Context) ([]*domain.Permission, error) {
	res := make([]*domain.Permission, 0, len(m.items))
	for _, p := range m.items {
		res = append(res, p)
	}
	return res, nil
}
func (m *mockPermRepo) GetByIDs(_ context.Context, ids []string) ([]*domain.Permission, error) {
	var res []*domain.Permission
	for _, id := range ids {
		if p, ok := m.items[id]; ok {
			res = append(res, p)
		}
	}
	return res, nil
}

type mockUserRoleRepo struct {
	roleRepo *mockRoleRepo
	permRepo *mockPermRepo
	assigned map[string][]string
}

func (m *mockUserRoleRepo) GetActiveRolesByUserID(_ context.Context, userID string) ([]domain.RoleSummary, error) {
	var res []domain.RoleSummary
	for _, rid := range m.assigned[userID] {
		if r, ok := m.roleRepo.roles[rid]; ok && r.Status == domain.RoleStatusActive {
			res = append(res, domain.RoleSummary{ID: r.ID, Code: r.Code, Name: r.Name})
		}
	}
	return res, nil
}
func (m *mockUserRoleRepo) GetActivePermissionCodesByUserID(_ context.Context, userID string) ([]string, error) {
	seen := make(map[string]struct{})
	var codes []string
	for _, rid := range m.assigned[userID] {
		r, ok := m.roleRepo.roles[rid]
		if !ok || r.Status != domain.RoleStatusActive {
			continue
		}
		for _, pid := range m.roleRepo.perms[rid] {
			if p, ok := m.permRepo.items[pid]; ok {
				if _, exists := seen[p.Code]; !exists {
					seen[p.Code] = struct{}{}
					codes = append(codes, p.Code)
				}
			}
		}
	}
	return codes, nil
}
func (m *mockUserRoleRepo) SyncUserRoles(_ context.Context, userID string, roleIDs []string) error {
	m.assigned[userID] = append([]string(nil), roleIDs...)
	return nil
}

type mockRBACUserRepo struct {
	users map[string]*userdomain.User
}

func (m *mockRBACUserRepo) GetByID(_ context.Context, id string) (*userdomain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, userdomain.ErrUserNotFound
	}
	return u, nil
}
func (m *mockRBACUserRepo) GetByIDs(_ context.Context, _ []string) ([]*userdomain.User, error) {
	return nil, nil
}
func (m *mockRBACUserRepo) GetByUsername(_ context.Context, _ string) (*userdomain.User, error) {
	return nil, userdomain.ErrUserNotFound
}
func (m *mockRBACUserRepo) List(_ context.Context, _ userdomain.UserFilter, _ response.PaginationParams) ([]*userdomain.User, int64, error) {
	return nil, 0, nil
}
func (m *mockRBACUserRepo) GetLookup(_ context.Context, _ userdomain.UserLookupFilter, _ response.PaginationParams) ([]*userdomain.UserLookup, int64, error) {
	return nil, 0, nil
}
func (m *mockRBACUserRepo) Create(_ context.Context, _ *userdomain.User) error { return nil }
func (m *mockRBACUserRepo) Update(_ context.Context, _ *userdomain.User) error { return nil }
func (m *mockRBACUserRepo) UpdateLastLogin(_ context.Context, _ string, _ time.Time) error {
	return nil
}
func (m *mockRBACUserRepo) Delete(_ context.Context, _ string) error { return nil }

func TestRBACUsecase_MultiRoleAndAdministratorBypass(t *testing.T) {
	roleRepo := newMockRoleRepo()
	permRepo := &mockPermRepo{items: map[string]*domain.Permission{
		"p-1": {ID: "p-1", Code: "purchase.view", Module: "purchase", Name: "Lihat PO"},
		"p-2": {ID: "p-2", Code: "purchase.cancel", Module: "purchase", Name: "Batalkan Pembelian"},
	}}
	userRoleRepo := &mockUserRoleRepo{
		roleRepo: roleRepo,
		permRepo: permRepo,
		assigned: make(map[string][]string),
	}
	u := userdomain.NewUser("Staff", "staff", nil, "hash")
	adminUser := userdomain.NewUser("Super", "super", nil, "hash")
	userRepo := &mockRBACUserRepo{users: map[string]*userdomain.User{
		u.ID:         u,
		adminUser.ID: adminUser,
	}}

	adminRole := &domain.Role{
		ID:       "r-admin",
		Code:     domain.AdministratorRoleCode,
		Name:     "Administrator",
		IsSystem: true,
		Status:   domain.RoleStatusActive,
	}
	roleRepo.roles[adminRole.ID] = adminRole

	uc := usecase.NewRBACUsecase(roleRepo, permRepo, userRoleRepo, userRepo, infrastructure.NewPermissionCache(), zap.NewNop())
	ctx := context.Background()

	// Create custom role with purchase.view
	r1, _, err := uc.CreateRole(ctx, usecase.CreateRoleInput{
		Code:          "purchasing",
		Name:          "Purchasing",
		PermissionIDs: []string{"p-1"},
	})
	require.NoError(t, err)
	assert.Equal(t, "PURCHASING", r1.Code)

	// Create 2nd custom role with purchase.cancel
	r2, _, err := uc.CreateRole(ctx, usecase.CreateRoleInput{
		Code:          "supervisor",
		Name:          "Supervisor",
		PermissionIDs: []string{"p-2"},
	})
	require.NoError(t, err)

	// Multi-role assignment
	_, err = uc.AssignUserRoles(ctx, u.ID, []string{r1.ID, r2.ID})
	require.NoError(t, err)

	okView, err := uc.HasPermission(ctx, u.ID, "purchase.view")
	require.NoError(t, err)
	assert.True(t, okView)

	okCancel, err := uc.HasPermission(ctx, u.ID, "purchase.cancel")
	require.NoError(t, err)
	assert.True(t, okCancel)

	// Sync checklist on r2 to remove purchase.cancel -> cache invalidated
	_, err = uc.SyncRolePermissions(ctx, r2.ID, []string{})
	require.NoError(t, err)

	okCancelAfter, err := uc.HasPermission(ctx, u.ID, "purchase.cancel")
	require.NoError(t, err)
	assert.False(t, okCancelAfter)

	// ADMINISTRATOR bypasses all permissions and cannot be deleted
	_, err = uc.AssignUserRoles(ctx, adminUser.ID, []string{adminRole.ID})
	require.NoError(t, err)

	okAny, err := uc.HasPermission(ctx, adminUser.ID, "any.future.permission")
	require.NoError(t, err)
	assert.True(t, okAny)

	err = uc.DeleteRole(ctx, adminRole.ID)
	assert.ErrorIs(t, err, domain.ErrCannotDeleteSystemRole)
}
