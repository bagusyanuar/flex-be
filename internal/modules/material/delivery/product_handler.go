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

// ProductHandler handles HTTP requests for Layer 1 parent products.
type ProductHandler struct {
	uc *usecase.ProductUsecase
}

// NewProductHandler registers product routes on the provided API router group.
func NewProductHandler(api fiber.Router, uc *usecase.ProductUsecase, jwtManager *jwt.Manager, permChecker middleware.PermissionChecker) *ProductHandler {
	h := &ProductHandler{uc: uc}

	requirePerm := func(code string) fiber.Handler {
		if permChecker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(permChecker, code)
	}

	group := api.Group("/products", middleware.Auth(jwtManager))
	group.Get("", requirePerm("material.view"), h.List)
	group.Get("/lookup", h.GetLookup) // Registered BEFORE /:id; open to all authenticated users
	group.Get("/:id", requirePerm("material.view"), h.GetByID)
	group.Post("", requirePerm("material.create"), h.Create)
	group.Put("/:id", requirePerm("material.update"), h.Update)
	group.Patch("/:id/status", requirePerm("material.update"), h.UpdateStatus)
	group.Delete("/:id", requirePerm("material.delete"), h.Delete)

	return h
}

func (h *ProductHandler) List(c fiber.Ctx) error {
	params := response.ParsePagination(c)

	var statusPtr *domain.Status
	if rawStatus := strings.TrimSpace(c.Query("status")); rawStatus != "" {
		s := domain.Status(strings.ToUpper(rawStatus))
		statusPtr = &s
	}

	var typePtr *domain.MaterialType
	if rawType := strings.TrimSpace(c.Query("material_type")); rawType != "" {
		t := domain.MaterialType(strings.ToUpper(rawType))
		typePtr = &t
	}

	var catIDPtr, brandIDPtr *string
	if v := strings.TrimSpace(c.Query("category_id")); v != "" {
		catIDPtr = &v
	}
	if v := strings.TrimSpace(c.Query("brand_id")); v != "" {
		brandIDPtr = &v
	}

	filter := domain.ProductFilter{
		Search:       strings.TrimSpace(c.Query("search")),
		CategoryID:   catIDPtr,
		BrandID:      brandIDPtr,
		MaterialType: typePtr,
		Status:       statusPtr,
	}

	items, total, err := h.uc.List(c.Context(), filter, params)
	if err != nil {
		return mapMaterialError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toProductResponses(items), meta)
}

func (h *ProductHandler) GetLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)

	var typePtr *domain.MaterialType
	if rawType := strings.TrimSpace(c.Query("material_type")); rawType != "" {
		t := domain.MaterialType(strings.ToUpper(rawType))
		typePtr = &t
	}

	filter := domain.ProductLookupFilter{
		Search:       strings.TrimSpace(c.Query("search")),
		MaterialType: typePtr,
	}

	items, total, err := h.uc.GetLookup(c.Context(), filter, params)
	if err != nil {
		return mapMaterialError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toProductLookupResponses(items), meta)
}

func (h *ProductHandler) GetByID(c fiber.Ctx) error {
	id := c.Params("id")
	d, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "", toProductResponse(d))
}

func (h *ProductHandler) Create(c fiber.Ctx) error {
	var req CreateProductRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	variants := make([]usecase.CreateMaterialVariantInput, len(req.Variants))
	for i, v := range req.Variants {
		specs, err := v.Specs.toDomain()
		if err != nil {
			return mapMaterialError(c, err)
		}
		variants[i] = usecase.CreateMaterialVariantInput{
			SKU:           v.SKU,
			VariantName:   v.VariantName,
			BaseUoMID:     v.BaseUoMID,
			BaseSellPrice: v.BaseSellPrice,
			MinStock:      v.MinStock,
			Specs:         specs,
			Conversions:   toConversionInputs(v.Conversions),
		}
	}

	d, err := h.uc.Create(c.Context(), usecase.CreateProductInput{
		Code:         req.Code,
		Name:         req.Name,
		CategoryID:   req.CategoryID,
		BrandID:      req.BrandID,
		MaterialType: domain.MaterialType(req.MaterialType),
		Description:  req.Description,
		Variants:     variants,
	})
	if err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "product created successfully", toProductResponse(d))
}

func (h *ProductHandler) Update(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateProductRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	d, err := h.uc.Update(c.Context(), id, usecase.UpdateProductInput{
		Code:         req.Code,
		Name:         req.Name,
		CategoryID:   req.CategoryID,
		BrandID:      req.BrandID,
		MaterialType: domain.MaterialType(req.MaterialType),
		Description:  req.Description,
	})
	if err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "product updated successfully", toProductResponse(d))
}

func (h *ProductHandler) UpdateStatus(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateProductStatusRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	d, err := h.uc.UpdateStatus(c.Context(), id, domain.Status(req.Status))
	if err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "product status updated successfully", toProductResponse(d))
}

func (h *ProductHandler) Delete(c fiber.Ctx) error {
	id := c.Params("id")
	if err := h.uc.Delete(c.Context(), id); err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "product deleted successfully", nil)
}
