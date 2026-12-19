package delivery

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/flex-be/internal/middleware"
	"github.com/bagusyanuar/flex-be/internal/modules/rbac/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/rbac/usecase"
	userdomain "github.com/bagusyanuar/flex-be/internal/modules/user/domain"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// RBACHandler handles HTTP requests for roles, permissions, and user role assignment.
type RBACHandler struct {
	uc *usecase.RBACUsecase
}

// NewRBACHandler registers RBAC routes on the provided API router group.
func NewRBACHandler(api fiber.Router, uc *usecase.RBACUsecase, jwtManager *jwt.Manager) *RBACHandler {
	h := &RBACHandler{uc: uc}

	authMW := middleware.Auth(jwtManager)

	permGroup := api.Group("/permissions", authMW)
	permGroup.Get("", middleware.RequirePermission(uc, "rbac.view"), h.ListPermissions)

	roleGroup := api.Group("/roles", authMW)
	roleGroup.Get("", middleware.RequirePermission(uc, "rbac.view"), h.ListRoles)
	roleGroup.Get("/lookup", h.GetRoleLookup) // Registered BEFORE /:id
	roleGroup.Get("/:id", middleware.RequirePermission(uc, "rbac.view"), h.GetRoleByID)
	roleGroup.Post("", middleware.RequirePermission(uc, "rbac.create"), h.CreateRole)
	roleGroup.Put("/:id", middleware.RequirePermission(uc, "rbac.update"), h.UpdateRole)
	roleGroup.Put("/:id/permissions", middleware.RequirePermission(uc, "rbac.update"), h.SyncRolePermissions)
	roleGroup.Delete("/:id", middleware.RequirePermission(uc, "rbac.delete"), h.DeleteRole)

	api.Put("/users/:id/roles", authMW, middleware.RequirePermission(uc, "user.update"), h.AssignUserRoles)

	return h
}

func (h *RBACHandler) ListPermissions(c fiber.Ctx) error {
	groups, err := h.uc.ListPermissionsGrouped(c.Context())
	if err != nil {
		return mapRBACError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "", toPermissionGroupResponses(groups))
}

func (h *RBACHandler) ListRoles(c fiber.Ctx) error {
	params := response.ParsePagination(c)

	var statusPtr *domain.RoleStatus
	if rawStatus := strings.TrimSpace(c.Query("status")); rawStatus != "" {
		s := domain.RoleStatus(strings.ToUpper(rawStatus))
		statusPtr = &s
	}

	filter := domain.RoleFilter{
		Search: strings.TrimSpace(c.Query("search")),
		Status: statusPtr,
	}

	roles, total, err := h.uc.ListRoles(c.Context(), filter, params)
	if err != nil {
		return mapRBACError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toRoleResponses(roles), meta)
}

func (h *RBACHandler) GetRoleLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := domain.RoleLookupFilter{
		Search: strings.TrimSpace(c.Query("search")),
	}

	items, total, err := h.uc.GetRoleLookup(c.Context(), filter, params)
	if err != nil {
		return mapRBACError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toRoleLookupResponses(items), meta)
}

func (h *RBACHandler) GetRoleByID(c fiber.Ctx) error {
	id := c.Params("id")
	role, permIDs, err := h.uc.GetRoleByID(c.Context(), id)
	if err != nil {
		return mapRBACError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "", RoleDetailResponse{
		RoleResponse:  toRoleResponse(role),
		PermissionIDs: permIDs,
	})
}

func (h *RBACHandler) CreateRole(c fiber.Ctx) error {
	var req CreateRoleRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	role, permIDs, err := h.uc.CreateRole(c.Context(), usecase.CreateRoleInput{
		Code:          req.Code,
		Name:          req.Name,
		Description:   req.Description,
		PermissionIDs: req.PermissionIDs,
	})
	if err != nil {
		return mapRBACError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "role created successfully", RoleDetailResponse{
		RoleResponse:  toRoleResponse(role),
		PermissionIDs: permIDs,
	})
}

func (h *RBACHandler) UpdateRole(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateRoleRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	role, err := h.uc.UpdateRole(c.Context(), id, usecase.UpdateRoleInput{
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
		Status:      domain.RoleStatus(req.Status),
	})
	if err != nil {
		return mapRBACError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "role updated successfully", toRoleResponse(role))
}

func (h *RBACHandler) SyncRolePermissions(c fiber.Ctx) error {
	id := c.Params("id")
	var req SyncRolePermissionsRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	permIDs, err := h.uc.SyncRolePermissions(c.Context(), id, req.PermissionIDs)
	if err != nil {
		return mapRBACError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "role permissions updated successfully", fiber.Map{
		"role_id":        id,
		"permission_ids": permIDs,
	})
}

func (h *RBACHandler) DeleteRole(c fiber.Ctx) error {
	id := c.Params("id")
	if err := h.uc.DeleteRole(c.Context(), id); err != nil {
		return mapRBACError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "role deleted successfully", nil)
}

func (h *RBACHandler) AssignUserRoles(c fiber.Ctx) error {
	userID := c.Params("id")
	var req AssignUserRolesRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	roles, err := h.uc.AssignUserRoles(c.Context(), userID, req.RoleIDs)
	if err != nil {
		return mapRBACError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "user roles updated successfully", fiber.Map{
		"user_id": userID,
		"roles":   toRoleSummaryResponses(roles),
	})
}

func mapRBACError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrRoleNotFound):
		return response.Fail(c, fiber.StatusNotFound, "ROLE_NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrRoleCodeAlreadyExists):
		return response.Fail(c, fiber.StatusConflict, "ROLE_CODE_ALREADY_EXISTS", err.Error())
	case errors.Is(err, domain.ErrCannotDeleteSystemRole):
		return response.Fail(c, fiber.StatusBadRequest, "CANNOT_DELETE_SYSTEM_ROLE", err.Error())
	case errors.Is(err, domain.ErrCannotModifySystemRoleCode):
		return response.Fail(c, fiber.StatusBadRequest, "CANNOT_MODIFY_SYSTEM_ROLE_CODE", err.Error())
	case errors.Is(err, domain.ErrInvalidRoleStatus):
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ROLE_STATUS", err.Error())
	case errors.Is(err, domain.ErrPermissionNotFound):
		return response.Fail(c, fiber.StatusBadRequest, "PERMISSION_NOT_FOUND", err.Error())
	case errors.Is(err, userdomain.ErrUserNotFound):
		return response.Fail(c, fiber.StatusNotFound, "USER_NOT_FOUND", err.Error())
	default:
		return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "internal server error")
	}
}
