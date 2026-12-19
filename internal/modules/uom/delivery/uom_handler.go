package delivery

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/flex-be/internal/middleware"
	"github.com/bagusyanuar/flex-be/internal/modules/uom/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/uom/usecase"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// UoMHandler handles HTTP requests for the uom module.
type UoMHandler struct {
	uc *usecase.UoMUsecase
}

// NewUoMHandler registers UoM routes on the provided API router group.
func NewUoMHandler(api fiber.Router, uc *usecase.UoMUsecase, jwtManager *jwt.Manager, permChecker middleware.PermissionChecker) *UoMHandler {
	h := &UoMHandler{uc: uc}

	requirePerm := func(code string) fiber.Handler {
		if permChecker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(permChecker, code)
	}

	group := api.Group("/uoms", middleware.Auth(jwtManager))
	group.Get("", requirePerm("uom.view"), h.List)
	group.Get("/lookup", h.GetLookup) // Registered BEFORE /:id; open to all authenticated users
	group.Get("/:id", requirePerm("uom.view"), h.GetByID)
	group.Post("", requirePerm("uom.create"), h.Create)
	group.Put("/:id", requirePerm("uom.update"), h.Update)
	group.Patch("/:id/status", requirePerm("uom.update"), h.UpdateStatus)
	group.Delete("/:id", requirePerm("uom.delete"), h.Delete)

	return h
}

func (h *UoMHandler) List(c fiber.Ctx) error {
	params := response.ParsePagination(c)

	var statusPtr *domain.Status
	if rawStatus := strings.TrimSpace(c.Query("status")); rawStatus != "" {
		s := domain.Status(strings.ToUpper(rawStatus))
		statusPtr = &s
	}

	filter := domain.UoMFilter{
		Search: strings.TrimSpace(c.Query("search")),
		Status: statusPtr,
	}

	uoms, total, err := h.uc.List(c.Context(), filter, params)
	if err != nil {
		return mapUoMError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toUoMResponses(uoms), meta)
}

func (h *UoMHandler) GetLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := domain.UoMLookupFilter{
		Search: strings.TrimSpace(c.Query("search")),
	}

	items, total, err := h.uc.GetLookup(c.Context(), filter, params)
	if err != nil {
		return mapUoMError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toUoMLookupResponses(items), meta)
}

func (h *UoMHandler) GetByID(c fiber.Ctx) error {
	id := c.Params("id")
	u, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return mapUoMError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "", toUoMResponse(u))
}

func (h *UoMHandler) Create(c fiber.Ctx) error {
	var req CreateUoMRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	u, err := h.uc.Create(c.Context(), usecase.CreateUoMInput{
		Code:         req.Code,
		Name:         req.Name,
		Description:  req.Description,
		AllowDecimal: req.AllowDecimal,
	})
	if err != nil {
		return mapUoMError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "uom created successfully", toUoMResponse(u))
}

func (h *UoMHandler) Update(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateUoMRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	u, err := h.uc.Update(c.Context(), id, usecase.UpdateUoMInput{
		Code:         req.Code,
		Name:         req.Name,
		Description:  req.Description,
		AllowDecimal: req.AllowDecimal,
	})
	if err != nil {
		return mapUoMError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "uom updated successfully", toUoMResponse(u))
}

func (h *UoMHandler) UpdateStatus(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateUoMStatusRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	u, err := h.uc.UpdateStatus(c.Context(), id, domain.Status(req.Status))
	if err != nil {
		return mapUoMError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "uom status updated successfully", toUoMResponse(u))
}

func (h *UoMHandler) Delete(c fiber.Ctx) error {
	id := c.Params("id")
	if err := h.uc.Delete(c.Context(), id); err != nil {
		return mapUoMError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "uom deleted successfully", nil)
}

func mapUoMError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrUoMNotFound):
		return response.Fail(c, fiber.StatusNotFound, "UOM_NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrUoMCodeAlreadyExists):
		return response.Fail(c, fiber.StatusConflict, "UOM_CODE_EXISTS", err.Error())
	case errors.Is(err, domain.ErrInvalidUoMStatus):
		return response.Fail(c, fiber.StatusUnprocessableEntity, "INVALID_UOM_STATUS", err.Error())
	case errors.Is(err, domain.ErrUoMInUse):
		return response.Fail(c, fiber.StatusConflict, "UOM_IN_USE", err.Error())
	default:
		return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
	}
}
