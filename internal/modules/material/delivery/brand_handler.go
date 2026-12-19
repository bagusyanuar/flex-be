package delivery

import (
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/flex-be/internal/middleware"
	"github.com/bagusyanuar/flex-be/internal/modules/material/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/material/usecase"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// BrandHandler handles HTTP requests for material brands.
type BrandHandler struct {
	uc *usecase.BrandUsecase
}

// NewBrandHandler registers brand routes on the provided API router group.
func NewBrandHandler(api fiber.Router, uc *usecase.BrandUsecase, jwtManager *jwt.Manager, permChecker middleware.PermissionChecker) *BrandHandler {
	h := &BrandHandler{uc: uc}

	requirePerm := func(code string) fiber.Handler {
		if permChecker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(permChecker, code)
	}

	group := api.Group("/brands", middleware.Auth(jwtManager))
	group.Get("", requirePerm("material.view"), h.List)
	group.Get("/lookup", h.GetLookup) // Registered BEFORE /:id; open to all authenticated users
	group.Get("/:id", requirePerm("material.view"), h.GetByID)
	group.Post("", requirePerm("material.create"), h.Create)
	group.Put("/:id", requirePerm("material.update"), h.Update)
	group.Patch("/:id/status", requirePerm("material.update"), h.UpdateStatus)
	group.Delete("/:id", requirePerm("material.delete"), h.Delete)

	return h
}

func (h *BrandHandler) List(c fiber.Ctx) error {
	params := response.ParsePagination(c)

	var statusPtr *domain.Status
	if rawStatus := strings.TrimSpace(c.Query("status")); rawStatus != "" {
		s := domain.Status(strings.ToUpper(rawStatus))
		statusPtr = &s
	}

	filter := domain.BrandFilter{
		Search: strings.TrimSpace(c.Query("search")),
		Status: statusPtr,
	}

	items, total, err := h.uc.List(c.Context(), filter, params)
	if err != nil {
		return mapMaterialError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toBrandResponses(items), meta)
}

func (h *BrandHandler) GetLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := domain.BrandLookupFilter{
		Search: strings.TrimSpace(c.Query("search")),
	}

	items, total, err := h.uc.GetLookup(c.Context(), filter, params)
	if err != nil {
		return mapMaterialError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toBrandLookupResponses(items), meta)
}

func (h *BrandHandler) GetByID(c fiber.Ctx) error {
	id := c.Params("id")
	b, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "", toBrandResponse(b))
}

func (h *BrandHandler) Create(c fiber.Ctx) error {
	var req CreateBrandRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	b, err := h.uc.Create(c.Context(), usecase.CreateBrandInput{
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "brand created successfully", toBrandResponse(b))
}

func (h *BrandHandler) Update(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateBrandRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	b, err := h.uc.Update(c.Context(), id, usecase.UpdateBrandInput{
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "brand updated successfully", toBrandResponse(b))
}

func (h *BrandHandler) UpdateStatus(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateBrandStatusRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	b, err := h.uc.UpdateStatus(c.Context(), id, domain.Status(req.Status))
	if err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "brand status updated successfully", toBrandResponse(b))
}

func (h *BrandHandler) Delete(c fiber.Ctx) error {
	id := c.Params("id")
	if err := h.uc.Delete(c.Context(), id); err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "brand deleted successfully", nil)
}
