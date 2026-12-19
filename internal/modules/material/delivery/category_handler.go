package delivery

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/flex-be/internal/middleware"
	"github.com/bagusyanuar/flex-be/internal/modules/material/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/material/usecase"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// CategoryHandler handles HTTP requests for material categories.
type CategoryHandler struct {
	uc *usecase.CategoryUsecase
}

// NewCategoryHandler registers category routes on the provided API router group.
func NewCategoryHandler(api fiber.Router, uc *usecase.CategoryUsecase, jwtManager *jwt.Manager, permChecker middleware.PermissionChecker) *CategoryHandler {
	h := &CategoryHandler{uc: uc}

	requirePerm := func(code string) fiber.Handler {
		if permChecker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(permChecker, code)
	}

	group := api.Group("/categories", middleware.Auth(jwtManager))
	group.Get("", requirePerm("material.view"), h.List)
	group.Get("/lookup", h.GetLookup) // Registered BEFORE /:id; open to all authenticated users
	group.Get("/:id", requirePerm("material.view"), h.GetByID)
	group.Post("", requirePerm("material.create"), h.Create)
	group.Put("/:id", requirePerm("material.update"), h.Update)
	group.Patch("/:id/status", requirePerm("material.update"), h.UpdateStatus)
	group.Delete("/:id", requirePerm("material.delete"), h.Delete)

	return h
}

func (h *CategoryHandler) List(c fiber.Ctx) error {
	params := response.ParsePagination(c)

	var statusPtr *domain.Status
	if rawStatus := strings.TrimSpace(c.Query("status")); rawStatus != "" {
		s := domain.Status(strings.ToUpper(rawStatus))
		statusPtr = &s
	}

	var parentIDPtr *string
	if rawParent := strings.TrimSpace(c.Query("parent_id")); rawParent != "" {
		parentIDPtr = &rawParent
	}

	filter := domain.CategoryFilter{
		Search:   strings.TrimSpace(c.Query("search")),
		ParentID: parentIDPtr,
		Status:   statusPtr,
	}

	items, total, err := h.uc.List(c.Context(), filter, params)
	if err != nil {
		return mapMaterialError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toCategoryResponses(items), meta)
}

func (h *CategoryHandler) GetLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)

	var parentIDPtr *string
	if rawParent := strings.TrimSpace(c.Query("parent_id")); rawParent != "" {
		parentIDPtr = &rawParent
	}

	filter := domain.CategoryLookupFilter{
		Search:   strings.TrimSpace(c.Query("search")),
		ParentID: parentIDPtr,
	}

	items, total, err := h.uc.GetLookup(c.Context(), filter, params)
	if err != nil {
		return mapMaterialError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toCategoryLookupResponses(items), meta)
}

func (h *CategoryHandler) GetByID(c fiber.Ctx) error {
	id := c.Params("id")
	cat, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "", toCategoryResponse(cat))
}

func (h *CategoryHandler) Create(c fiber.Ctx) error {
	var req CreateCategoryRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	cat, err := h.uc.Create(c.Context(), usecase.CreateCategoryInput{
		ParentID:    req.ParentID,
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "category created successfully", toCategoryResponse(cat))
}

func (h *CategoryHandler) Update(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateCategoryRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	cat, err := h.uc.Update(c.Context(), id, usecase.UpdateCategoryInput{
		ParentID:    req.ParentID,
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "category updated successfully", toCategoryResponse(cat))
}

func (h *CategoryHandler) UpdateStatus(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateCategoryStatusRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	cat, err := h.uc.UpdateStatus(c.Context(), id, domain.Status(req.Status))
	if err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "category status updated successfully", toCategoryResponse(cat))
}

func (h *CategoryHandler) Delete(c fiber.Ctx) error {
	id := c.Params("id")
	if err := h.uc.Delete(c.Context(), id); err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "category deleted successfully", nil)
}

func mapMaterialError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrCategoryNotFound),
		errors.Is(err, domain.ErrBrandNotFound),
		errors.Is(err, domain.ErrProductNotFound),
		errors.Is(err, domain.ErrMaterialNotFound),
		errors.Is(err, domain.ErrUoMNotFound):
		return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrCategoryParentNotFound):
		return response.Fail(c, fiber.StatusNotFound, "PARENT_CATEGORY_NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrCategoryCodeAlreadyExists),
		errors.Is(err, domain.ErrBrandCodeAlreadyExists),
		errors.Is(err, domain.ErrProductCodeAlreadyExists),
		errors.Is(err, domain.ErrMaterialSKUAlreadyExists):
		return response.Fail(c, fiber.StatusConflict, "CODE_EXISTS", err.Error())
	case errors.Is(err, domain.ErrCategoryInUse),
		errors.Is(err, domain.ErrBrandInUse),
		errors.Is(err, domain.ErrProductInUse),
		errors.Is(err, domain.ErrMaterialInUse),
		errors.Is(err, domain.ErrProductTypeLocked),
		errors.Is(err, domain.ErrBaseUoMLocked):
		return response.Fail(c, fiber.StatusConflict, "RESOURCE_IN_USE", err.Error())
	case errors.Is(err, domain.ErrCategoryCircularParent),
		errors.Is(err, domain.ErrInvalidStatus),
		errors.Is(err, domain.ErrInvalidMaterialType),
		errors.Is(err, domain.ErrUoMInactive),
		errors.Is(err, domain.ErrDecimalNotAllowed),
		errors.Is(err, domain.ErrInvalidConversionFactor),
		errors.Is(err, domain.ErrDuplicateConversionUoM),
		errors.Is(err, domain.ErrConversionSameAsBaseUoM),
		errors.Is(err, domain.ErrMultipleDefaultPurchase),
		errors.Is(err, domain.ErrMultipleDefaultSales),
		errors.Is(err, domain.ErrInvalidSpecValue):
		return response.Fail(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", err.Error())
	default:
		return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
	}
}
