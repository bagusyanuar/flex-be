package delivery

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/flex-be/internal/middleware"
	"github.com/bagusyanuar/flex-be/internal/modules/user/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/user/usecase"
	"github.com/bagusyanuar/flex-be/pkg/contextutil"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// UserHandler handles HTTP requests for the user module.
type UserHandler struct {
	uc *usecase.UserUsecase
}

// NewUserHandler registers user routes on the provided API router group.
func NewUserHandler(api fiber.Router, uc *usecase.UserUsecase, jwtManager *jwt.Manager, permChecker middleware.PermissionChecker) *UserHandler {
	h := &UserHandler{uc: uc}

	requirePerm := func(code string) fiber.Handler {
		if permChecker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(permChecker, code)
	}

	group := api.Group("/users", middleware.Auth(jwtManager))
	group.Get("", requirePerm("user.view"), h.List)
	group.Get("/lookup", h.GetLookup) // Registered BEFORE /:id; open to all authenticated users
	group.Get("/:id", requirePerm("user.view"), h.GetByID)
	group.Post("", requirePerm("user.create"), h.Create)
	group.Put("/:id", requirePerm("user.update"), h.Update)
	group.Patch("/:id/status", requirePerm("user.update"), h.UpdateStatus)
	group.Patch("/:id/reset-password", requirePerm("user.reset_password"), h.ResetPassword)
	group.Delete("/:id", requirePerm("user.delete"), h.Delete)

	return h
}

func (h *UserHandler) List(c fiber.Ctx) error {
	params := response.ParsePagination(c)

	var statusPtr *domain.Status
	if rawStatus := strings.TrimSpace(c.Query("status")); rawStatus != "" {
		s := domain.Status(strings.ToUpper(rawStatus))
		statusPtr = &s
	}

	filter := domain.UserFilter{
		Search: strings.TrimSpace(c.Query("search")),
		Status: statusPtr,
	}

	users, total, err := h.uc.List(c.Context(), filter, params)
	if err != nil {
		return mapUserError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toUserResponses(users), meta)
}

func (h *UserHandler) GetLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := domain.UserLookupFilter{
		Search: strings.TrimSpace(c.Query("search")),
	}

	items, total, err := h.uc.GetLookup(c.Context(), filter, params)
	if err != nil {
		return mapUserError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toUserLookupResponses(items), meta)
}

func (h *UserHandler) GetByID(c fiber.Ctx) error {
	id := c.Params("id")
	u, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return mapUserError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "", toUserResponse(u))
}

func (h *UserHandler) Create(c fiber.Ctx) error {
	var req CreateUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	u, err := h.uc.Create(c.Context(), usecase.CreateUserInput{
		Name:     req.Name,
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return mapUserError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "user created successfully", toUserResponse(u))
}

func (h *UserHandler) Update(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	u, err := h.uc.Update(c.Context(), id, usecase.UpdateUserInput{
		Name:     req.Name,
		Username: req.Username,
		Email:    req.Email,
	})
	if err != nil {
		return mapUserError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "user updated successfully", toUserResponse(u))
}

func (h *UserHandler) UpdateStatus(c fiber.Ctx) error {
	targetID := c.Params("id")
	actorID, _ := contextutil.GetUserID(c)

	var req UpdateUserStatusRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	u, err := h.uc.UpdateStatus(c.Context(), actorID, targetID, domain.Status(req.Status))
	if err != nil {
		return mapUserError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "user status updated successfully", toUserResponse(u))
}

func (h *UserHandler) ResetPassword(c fiber.Ctx) error {
	targetID := c.Params("id")

	var req ResetPasswordRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	if err := h.uc.ResetPassword(c.Context(), targetID, req.NewPassword); err != nil {
		return mapUserError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "user password reset successfully", nil)
}

func (h *UserHandler) Delete(c fiber.Ctx) error {
	targetID := c.Params("id")
	actorID, _ := contextutil.GetUserID(c)

	if err := h.uc.Delete(c.Context(), actorID, targetID); err != nil {
		return mapUserError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "user deleted successfully", nil)
}

func mapUserError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrUserNotFound):
		return response.Fail(c, fiber.StatusNotFound, "USER_NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrUsernameAlreadyExists):
		return response.Fail(c, fiber.StatusConflict, "USERNAME_ALREADY_EXISTS", err.Error())
	case errors.Is(err, domain.ErrInvalidUserStatus):
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_USER_STATUS", err.Error())
	case errors.Is(err, domain.ErrCannotDeactivateSelf):
		return response.Fail(c, fiber.StatusBadRequest, "CANNOT_DEACTIVATE_SELF", err.Error())
	case errors.Is(err, domain.ErrCannotDeleteSelf):
		return response.Fail(c, fiber.StatusBadRequest, "CANNOT_DELETE_SELF", err.Error())
	default:
		return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "internal server error")
	}
}
