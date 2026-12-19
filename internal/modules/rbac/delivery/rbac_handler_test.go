package delivery_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/rbac/delivery"
	"github.com/bagusyanuar/flex-be/internal/modules/rbac/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/rbac/infrastructure"
	"github.com/bagusyanuar/flex-be/internal/modules/rbac/usecase"
	userdomain "github.com/bagusyanuar/flex-be/internal/modules/user/domain"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type stubRoleRepo struct {
	roles map[string]*domain.Role
	perms map[string][]string
}

func (s *stubRoleRepo) GetByID(_ context.Context, id string) (*domain.Role, error) {
	r, ok := s.roles[id]
	if !ok {
		return nil, domain.ErrRoleNotFound
	}
	return r, nil
}
func (s *stubRoleRepo) GetByIDs(_ context.Context, ids []string) ([]*domain.Role, error) {
	var res []*domain.Role
	for _, id := range ids {
		if r, ok := s.roles[id]; ok {
			res = append(res, r)
		}
	}
	return res, nil
}
func (s *stubRoleRepo) GetByCode(_ context.Context, code string) (*domain.Role, error) {
	for _, r := range s.roles {
		if r.Code == code {
			return r, nil
		}
	}
	return nil, domain.ErrRoleNotFound
}
func (s *stubRoleRepo) List(_ context.Context, _ domain.RoleFilter, _ response.PaginationParams) ([]*domain.Role, int64, error) {
	var res []*domain.Role
	for _, r := range s.roles {
		res = append(res, r)
	}
	return res, int64(len(res)), nil
}
func (s *stubRoleRepo) GetLookup(_ context.Context, _ domain.RoleLookupFilter, _ response.PaginationParams) ([]*domain.RoleLookup, int64, error) {
	return []*domain.RoleLookup{{ID: "r-1", Code: "WAREHOUSE", Name: "Warehouse"}}, 1, nil
}
func (s *stubRoleRepo) Create(_ context.Context, role *domain.Role) error {
	s.roles[role.ID] = role
	return nil
}
func (s *stubRoleRepo) Update(_ context.Context, role *domain.Role) error {
	s.roles[role.ID] = role
	return nil
}
func (s *stubRoleRepo) Delete(_ context.Context, id string) error {
	delete(s.roles, id)
	return nil
}
func (s *stubRoleRepo) GetPermissionIDsByRoleID(_ context.Context, roleID string) ([]string, error) {
	return s.perms[roleID], nil
}
func (s *stubRoleRepo) SyncPermissions(_ context.Context, roleID string, permissionIDs []string) error {
	s.perms[roleID] = permissionIDs
	return nil
}

type stubPermRepo struct {
	items map[string]*domain.Permission
}

func (s *stubPermRepo) ListAll(_ context.Context) ([]*domain.Permission, error) {
	var res []*domain.Permission
	for _, p := range s.items {
		res = append(res, p)
	}
	return res, nil
}
func (s *stubPermRepo) GetByIDs(_ context.Context, ids []string) ([]*domain.Permission, error) {
	var res []*domain.Permission
	for _, id := range ids {
		if p, ok := s.items[id]; ok {
			res = append(res, p)
		}
	}
	return res, nil
}

type stubUserRoleRepo struct {
	roles map[string][]domain.RoleSummary
	perms map[string][]string
}

func (s *stubUserRoleRepo) GetActiveRolesByUserID(_ context.Context, userID string) ([]domain.RoleSummary, error) {
	return s.roles[userID], nil
}
func (s *stubUserRoleRepo) GetActivePermissionCodesByUserID(_ context.Context, userID string) ([]string, error) {
	return s.perms[userID], nil
}
func (s *stubUserRoleRepo) SyncUserRoles(_ context.Context, _ string, _ []string) error {
	return nil
}

type stubUserRepo struct {
	users map[string]*userdomain.User
}

func (s *stubUserRepo) GetByID(_ context.Context, id string) (*userdomain.User, error) {
	u, ok := s.users[id]
	if !ok {
		return nil, userdomain.ErrUserNotFound
	}
	return u, nil
}
func (s *stubUserRepo) GetByIDs(_ context.Context, _ []string) ([]*userdomain.User, error) {
	return nil, nil
}
func (s *stubUserRepo) GetByUsername(_ context.Context, _ string) (*userdomain.User, error) {
	return nil, userdomain.ErrUserNotFound
}
func (s *stubUserRepo) List(_ context.Context, _ userdomain.UserFilter, _ response.PaginationParams) ([]*userdomain.User, int64, error) {
	return nil, 0, nil
}
func (s *stubUserRepo) GetLookup(_ context.Context, _ userdomain.UserLookupFilter, _ response.PaginationParams) ([]*userdomain.UserLookup, int64, error) {
	return nil, 0, nil
}
func (s *stubUserRepo) Create(_ context.Context, _ *userdomain.User) error { return nil }
func (s *stubUserRepo) Update(_ context.Context, _ *userdomain.User) error { return nil }
func (s *stubUserRepo) UpdateLastLogin(_ context.Context, _ string, _ time.Time) error {
	return nil
}
func (s *stubUserRepo) Delete(_ context.Context, _ string) error { return nil }

func TestRBACHandler_PermissionGuardAndChecklist(t *testing.T) {
	priv, pub, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	jwtMgr := jwt.NewRSAManager(priv, pub, "flex-test", "flex-test")

	permID := uuid.NewString()
	roleRepo := &stubRoleRepo{roles: make(map[string]*domain.Role), perms: make(map[string][]string)}
	permRepo := &stubPermRepo{items: map[string]*domain.Permission{
		permID: {ID: permID, Code: "rbac.view", Module: "rbac", Name: "Lihat Role"},
	}}
	userRoleRepo := &stubUserRoleRepo{
		roles: map[string][]domain.RoleSummary{
			"admin-user": {{ID: "r-admin", Code: domain.AdministratorRoleCode, Name: "Administrator"}},
			"plain-user": {},
		},
		perms: map[string][]string{},
	}
	uc := usecase.NewRBACUsecase(roleRepo, permRepo, userRoleRepo, &stubUserRepo{users: map[string]*userdomain.User{}}, infrastructure.NewPermissionCache(), zap.NewNop())

	app := fiber.New()
	api := app.Group("/api/v1")
	delivery.NewRBACHandler(api, uc, jwtMgr)

	plainToken, err := jwtMgr.GenerateToken(jwt.TokenPayload{UserID: "plain-user", Duration: time.Minute})
	require.NoError(t, err)
	adminToken, err := jwtMgr.GenerateToken(jwt.TokenPayload{UserID: "admin-user", Duration: time.Minute})
	require.NoError(t, err)

	// Plain user forbidden on /permissions, allowed on /roles/lookup
	req := httptest.NewRequest(http.MethodGet, "/api/v1/permissions", nil)
	req.Header.Set("Authorization", "Bearer "+plainToken)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/roles/lookup", nil)
	req.Header.Set("Authorization", "Bearer "+plainToken)
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Admin creates role & syncs permissions
	createBody, _ := json.Marshal(delivery.CreateRoleRequest{
		Code:          "warehouse_spv",
		Name:          "Kepala Gudang",
		PermissionIDs: []string{permID},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/roles", bytes.NewReader(createBody))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}
