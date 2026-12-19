package delivery

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/flex-be/internal/middleware"
	"github.com/bagusyanuar/flex-be/internal/modules/supplier/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/supplier/usecase"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// SupplierHandler handles HTTP requests for the supplier module.
type SupplierHandler struct {
	uc *usecase.SupplierUsecase
}

// NewSupplierHandler registers supplier routes on the provided API router group.
func NewSupplierHandler(api fiber.Router, uc *usecase.SupplierUsecase, jwtManager *jwt.Manager, permChecker middleware.PermissionChecker) *SupplierHandler {
	h := &SupplierHandler{uc: uc}

	requirePerm := func(code string) fiber.Handler {
		if permChecker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(permChecker, code)
	}

	group := api.Group("/suppliers", middleware.Auth(jwtManager))
	group.Get("", requirePerm("supplier.view"), h.List)
	group.Get("/lookup", h.GetLookup) // Registered BEFORE /:id; open to all authenticated users
	group.Get("/:id", requirePerm("supplier.view"), h.GetByID)
	group.Post("", requirePerm("supplier.create"), h.Create)
	group.Put("/:id", requirePerm("supplier.update"), h.Update)
	group.Patch("/:id/status", requirePerm("supplier.update"), h.UpdateStatus)
	group.Delete("/:id", requirePerm("supplier.delete"), h.Delete)

	return h
}

func (h *SupplierHandler) List(c fiber.Ctx) error {
	params := response.ParsePagination(c)

	var statusPtr *domain.Status
	if rawStatus := strings.TrimSpace(c.Query("status")); rawStatus != "" {
		s := domain.Status(strings.ToUpper(rawStatus))
		statusPtr = &s
	}

	filter := domain.SupplierFilter{
		Search: strings.TrimSpace(c.Query("search")),
		Status: statusPtr,
	}

	items, total, err := h.uc.List(c.Context(), filter, params)
	if err != nil {
		return mapSupplierError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toSupplierResponses(items), meta)
}

func (h *SupplierHandler) GetLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := domain.SupplierLookupFilter{
		Search: strings.TrimSpace(c.Query("search")),
	}

	items, total, err := h.uc.GetLookup(c.Context(), filter, params)
	if err != nil {
		return mapSupplierError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toSupplierLookupResponses(items), meta)
}

func (h *SupplierHandler) GetByID(c fiber.Ctx) error {
	id := c.Params("id")
	s, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return mapSupplierError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "", toSupplierResponse(s))
}

func (h *SupplierHandler) Create(c fiber.Ctx) error {
	var req CreateSupplierRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	s, err := h.uc.Create(c.Context(), usecase.CreateSupplierInput{
		Name:    req.Name,
		Phone:   req.Phone,
		Address: req.Address,
	})
	if err != nil {
		return mapSupplierError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "supplier created successfully", toSupplierResponse(s))
}

func (h *SupplierHandler) Update(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateSupplierRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	s, err := h.uc.Update(c.Context(), id, usecase.UpdateSupplierInput{
		Name:    req.Name,
		Phone:   req.Phone,
		Address: req.Address,
	})
	if err != nil {
		return mapSupplierError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "supplier updated successfully", toSupplierResponse(s))
}

func (h *SupplierHandler) UpdateStatus(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateSupplierStatusRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	s, err := h.uc.UpdateStatus(c.Context(), id, domain.Status(req.Status))
	if err != nil {
		return mapSupplierError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "supplier status updated successfully", toSupplierResponse(s))
}

func (h *SupplierHandler) Delete(c fiber.Ctx) error {
	id := c.Params("id")
	if err := h.uc.Delete(c.Context(), id); err != nil {
		return mapSupplierError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "supplier deleted successfully", nil)
}

func mapSupplierError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrSupplierNotFound):
		return response.Fail(c, fiber.StatusNotFound, "SUPPLIER_NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrInvalidSupplierStatus):
		return response.Fail(c, fiber.StatusUnprocessableEntity, "INVALID_SUPPLIER_STATUS", err.Error())
	case errors.Is(err, domain.ErrSupplierInUse):
		return response.Fail(c, fiber.StatusConflict, "SUPPLIER_IN_USE", err.Error())
	default:
		return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
	}
}
