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

// MaterialHandler handles HTTP requests for Layer 2 material SKU variants and UoM conversions.
type MaterialHandler struct {
	uc *usecase.MaterialUsecase
}

// NewMaterialHandler registers material routes on the provided API router group.
func NewMaterialHandler(api fiber.Router, uc *usecase.MaterialUsecase, jwtManager *jwt.Manager, permChecker middleware.PermissionChecker) *MaterialHandler {
	h := &MaterialHandler{uc: uc}

	requirePerm := func(code string) fiber.Handler {
		if permChecker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(permChecker, code)
	}

	group := api.Group("/materials", middleware.Auth(jwtManager))
	group.Get("", requirePerm("material.view"), h.List)
	group.Get("/lookup", h.GetLookup) // Registered BEFORE /:id; open to all authenticated users
	group.Get("/:id", requirePerm("material.view"), h.GetByID)
	group.Post("", requirePerm("material.create"), h.Create)
	group.Put("/:id", requirePerm("material.update"), h.Update)
	group.Put("/:id/conversions", requirePerm("material.update"), h.ReplaceConversions)
	group.Patch("/:id/status", requirePerm("material.update"), h.UpdateStatus)
	group.Delete("/:id", requirePerm("material.delete"), h.Delete)

	return h
}

func (h *MaterialHandler) List(c fiber.Ctx) error {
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

	var prodIDPtr, catIDPtr, brandIDPtr *string
	if v := strings.TrimSpace(c.Query("product_id")); v != "" {
		prodIDPtr = &v
	}
	if v := strings.TrimSpace(c.Query("category_id")); v != "" {
		catIDPtr = &v
	}
	if v := strings.TrimSpace(c.Query("brand_id")); v != "" {
		brandIDPtr = &v
	}

	filter := domain.MaterialFilter{
		Search:       strings.TrimSpace(c.Query("search")),
		ProductID:    prodIDPtr,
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
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toMaterialResponses(items), meta)
}

func (h *MaterialHandler) GetLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)

	var typePtr *domain.MaterialType
	if rawType := strings.TrimSpace(c.Query("material_type")); rawType != "" {
		t := domain.MaterialType(strings.ToUpper(rawType))
		typePtr = &t
	}

	filter := domain.MaterialLookupFilter{
		Search:       strings.TrimSpace(c.Query("search")),
		MaterialType: typePtr,
	}

	items, total, err := h.uc.GetLookup(c.Context(), filter, params)
	if err != nil {
		return mapMaterialError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toMaterialLookupResponses(items), meta)
}

func (h *MaterialHandler) GetByID(c fiber.Ctx) error {
	id := c.Params("id")
	d, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "", toMaterialResponse(d))
}

func (h *MaterialHandler) Create(c fiber.Ctx) error {
	var req CreateMaterialRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	specs, err := req.Specs.toDomain()
	if err != nil {
		return mapMaterialError(c, err)
	}

	d, err := h.uc.Create(c.Context(), usecase.CreateMaterialInput{
		ProductID:     req.ProductID,
		SKU:           req.SKU,
		VariantName:   req.VariantName,
		BaseUoMID:     req.BaseUoMID,
		BaseSellPrice: req.BaseSellPrice,
		MinStock:      req.MinStock,
		Specs:         specs,
		Conversions:   toConversionInputs(req.Conversions),
	})
	if err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "material created successfully", toMaterialResponse(d))
}

func (h *MaterialHandler) Update(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateMaterialRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	specs, err := req.Specs.toDomain()
	if err != nil {
		return mapMaterialError(c, err)
	}

	d, err := h.uc.Update(c.Context(), id, usecase.UpdateMaterialInput{
		SKU:           req.SKU,
		VariantName:   req.VariantName,
		BaseUoMID:     req.BaseUoMID,
		BaseSellPrice: req.BaseSellPrice,
		MinStock:      req.MinStock,
		Specs:         specs,
	})
	if err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "material updated successfully", toMaterialResponse(d))
}

func (h *MaterialHandler) ReplaceConversions(c fiber.Ctx) error {
	id := c.Params("id")
	var req ReplaceConversionsRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	d, err := h.uc.ReplaceConversions(c.Context(), id, toConversionInputs(req.Conversions))
	if err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "material conversions updated successfully", toMaterialResponse(d))
}

func (h *MaterialHandler) UpdateStatus(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateMaterialStatusRequest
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

	return response.Success(c, fiber.StatusOK, "material status updated successfully", toMaterialResponse(d))
}

func (h *MaterialHandler) Delete(c fiber.Ctx) error {
	id := c.Params("id")
	if err := h.uc.Delete(c.Context(), id); err != nil {
		return mapMaterialError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "material deleted successfully", nil)
}
