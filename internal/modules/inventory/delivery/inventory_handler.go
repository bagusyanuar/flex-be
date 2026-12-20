package delivery

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/shopspring/decimal"

	"github.com/bagusyanuar/flex-be/internal/middleware"
	"github.com/bagusyanuar/flex-be/internal/modules/inventory/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/inventory/usecase"
	"github.com/bagusyanuar/flex-be/pkg/contextutil"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// InventoryHandler handles HTTP requests for the inventory module.
type InventoryHandler struct {
	stockUC  *usecase.StockUsecase
	adjUC    *usecase.StockAdjustmentUsecase
	opnameUC *usecase.StockOpnameUsecase
}

// NewInventoryHandler registers inventory routes on the provided API router group.
func NewInventoryHandler(
	api fiber.Router,
	stockUC *usecase.StockUsecase,
	adjUC *usecase.StockAdjustmentUsecase,
	opnameUC *usecase.StockOpnameUsecase,
	jwtManager *jwt.Manager,
	permChecker middleware.PermissionChecker,
) *InventoryHandler {
	h := &InventoryHandler{
		stockUC:  stockUC,
		adjUC:    adjUC,
		opnameUC: opnameUC,
	}

	requirePerm := func(code string) fiber.Handler {
		if permChecker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(permChecker, code)
	}

	group := api.Group("/inventory", middleware.Auth(jwtManager))

	// Stocks
	group.Get("/stocks", requirePerm("inventory.view"), h.ListStocks)
	group.Get("/stocks/:material_id", requirePerm("inventory.view"), h.GetStockByMaterialID)

	// Stock Ledgers
	group.Get("/ledgers", requirePerm("inventory.view"), h.ListLedgers)

	// Stock Adjustments
	group.Get("/adjustments", requirePerm("inventory.view"), h.ListAdjustments)
	group.Post("/adjustments", requirePerm("inventory.adjust"), h.CreateAdjustment)
	group.Get("/adjustments/:id", requirePerm("inventory.view"), h.GetAdjustmentByID)
	group.Post("/adjustments/:id/approve", requirePerm("inventory.approve"), h.ApproveAdjustment)
	group.Post("/adjustments/:id/reject", requirePerm("inventory.approve"), h.RejectAdjustment)

	// Stock Opnames
	group.Get("/opnames", requirePerm("inventory.view"), h.ListOpnames)
	group.Post("/opnames", requirePerm("inventory.opname"), h.CreateOpname)
	group.Get("/opnames/:id", requirePerm("inventory.view"), h.GetOpnameByID)
	group.Put("/opnames/:id", requirePerm("inventory.opname"), h.UpdateOpname)
	group.Post("/opnames/:id/submit", requirePerm("inventory.opname"), h.SubmitOpname)
	group.Post("/opnames/:id/approve", requirePerm("inventory.approve"), h.ApproveOpname)
	group.Post("/opnames/:id/reject", requirePerm("inventory.approve"), h.RejectOpname)

	return h
}

func (h *InventoryHandler) ListStocks(c fiber.Ctx) error {
	params := response.ParsePagination(c)

	var categoryID, brandID *string
	if raw := strings.TrimSpace(c.Query("category_id")); raw != "" {
		categoryID = &raw
	}
	if raw := strings.TrimSpace(c.Query("brand_id")); raw != "" {
		brandID = &raw
	}

	filter := domain.StockFilter{
		Search:       strings.TrimSpace(c.Query("search")),
		LowStockOnly: strings.EqualFold(c.Query("low_stock_only"), "true"),
		CategoryID:   categoryID,
		BrandID:      brandID,
	}

	items, total, err := h.stockUC.ListStocks(c.Context(), filter, params)
	if err != nil {
		return mapInventoryError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toStockBalanceResponses(items), meta)
}

func (h *InventoryHandler) GetStockByMaterialID(c fiber.Ctx) error {
	materialID := c.Params("material_id")
	item, err := h.stockUC.GetStockByMaterialID(c.Context(), materialID)
	if err != nil {
		return mapInventoryError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "", toStockBalanceDetailResponse(item))
}

func (h *InventoryHandler) ListLedgers(c fiber.Ctx) error {
	params := response.ParsePagination(c)

	var materialID *string
	if raw := strings.TrimSpace(c.Query("material_id")); raw != "" {
		materialID = &raw
	}

	var movementType *domain.MovementType
	if raw := strings.TrimSpace(c.Query("movement_type")); raw != "" {
		mt := domain.MovementType(strings.ToUpper(raw))
		movementType = &mt
	}

	var referenceType *domain.ReferenceType
	if raw := strings.TrimSpace(c.Query("reference_type")); raw != "" {
		rt := domain.ReferenceType(strings.ToUpper(raw))
		referenceType = &rt
	}

	var dateFrom, dateTo *time.Time
	if raw := strings.TrimSpace(c.Query("date_from")); raw != "" {
		t, err := time.Parse("2006-01-02", raw)
		if err != nil {
			return response.Fail(c, fiber.StatusBadRequest, "INVALID_DATE", "date_from must use YYYY-MM-DD format")
		}
		dateFrom = &t
	}
	if raw := strings.TrimSpace(c.Query("date_to")); raw != "" {
		t, err := time.Parse("2006-01-02", raw)
		if err != nil {
			return response.Fail(c, fiber.StatusBadRequest, "INVALID_DATE", "date_to must use YYYY-MM-DD format")
		}
		endOfDay := t.Add(24*time.Hour - time.Nanosecond)
		dateTo = &endOfDay
	}

	filter := domain.StockLedgerFilter{
		MaterialID:    materialID,
		MovementType:  movementType,
		ReferenceType: referenceType,
		DateFrom:      dateFrom,
		DateTo:        dateTo,
	}

	items, total, err := h.stockUC.ListLedgers(c.Context(), filter, params)
	if err != nil {
		return mapInventoryError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toStockLedgerResponses(items), meta)
}

func (h *InventoryHandler) ListAdjustments(c fiber.Ctx) error {
	params := response.ParsePagination(c)

	var materialID *string
	if raw := strings.TrimSpace(c.Query("material_id")); raw != "" {
		materialID = &raw
	}
	var statusPtr *domain.AdjustmentStatus
	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		s := domain.AdjustmentStatus(strings.ToUpper(raw))
		statusPtr = &s
	}
	var dirPtr *domain.AdjustmentDirection
	if raw := strings.TrimSpace(c.Query("direction")); raw != "" {
		d := domain.AdjustmentDirection(strings.ToUpper(raw))
		dirPtr = &d
	}

	filter := domain.StockAdjustmentFilter{
		Search:     strings.TrimSpace(c.Query("search")),
		MaterialID: materialID,
		Status:     statusPtr,
		Direction:  dirPtr,
	}

	items, total, err := h.adjUC.List(c.Context(), filter, params)
	if err != nil {
		return mapInventoryError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toStockAdjustmentResponses(items), meta)
}

func (h *InventoryHandler) GetAdjustmentByID(c fiber.Ctx) error {
	id := c.Params("id")
	item, err := h.adjUC.GetByID(c.Context(), id)
	if err != nil {
		return mapInventoryError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "", toStockAdjustmentResponse(item))
}

func (h *InventoryHandler) CreateAdjustment(c fiber.Ctx) error {
	var req CreateStockAdjustmentRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	qty, err := decimal.NewFromString(strings.TrimSpace(req.QtyInput))
	if err != nil {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", map[string][]string{
			"qty_input": {"qty_input must be a valid decimal string"},
		})
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "user is unauthenticated")
	}

	item, err := h.adjUC.Create(c.Context(), userID, usecase.CreateStockAdjustmentInput{
		MaterialID: req.MaterialID,
		Direction:  domain.AdjustmentDirection(req.Direction),
		UoMID:      req.UoMID,
		QtyInput:   qty,
		Reason:     domain.AdjustmentReason(req.Reason),
		Notes:      req.Notes,
	})
	if err != nil {
		return mapInventoryError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "stock adjustment draft created", toStockAdjustmentResponse(item))
}

func (h *InventoryHandler) ApproveAdjustment(c fiber.Ctx) error {
	id := c.Params("id")
	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "user is unauthenticated")
	}

	item, err := h.adjUC.Approve(c.Context(), id, userID)
	if err != nil {
		return mapInventoryError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "stock adjustment approved", toStockAdjustmentResponse(item))
}

func (h *InventoryHandler) RejectAdjustment(c fiber.Ctx) error {
	id := c.Params("id")
	var req RejectRequest
	_ = c.Bind().Body(&req)

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "user is unauthenticated")
	}

	item, err := h.adjUC.Reject(c.Context(), id, userID, req.RejectionReason)
	if err != nil {
		return mapInventoryError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "stock adjustment rejected", toStockAdjustmentResponse(item))
}

func (h *InventoryHandler) ListOpnames(c fiber.Ctx) error {
	params := response.ParsePagination(c)

	var statusPtr *domain.OpnameStatus
	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		s := domain.OpnameStatus(strings.ToUpper(raw))
		statusPtr = &s
	}

	var dateFrom, dateTo *time.Time
	if raw := strings.TrimSpace(c.Query("date_from")); raw != "" {
		t, err := time.Parse("2006-01-02", raw)
		if err != nil {
			return response.Fail(c, fiber.StatusBadRequest, "INVALID_DATE", "date_from must use YYYY-MM-DD format")
		}
		dateFrom = &t
	}
	if raw := strings.TrimSpace(c.Query("date_to")); raw != "" {
		t, err := time.Parse("2006-01-02", raw)
		if err != nil {
			return response.Fail(c, fiber.StatusBadRequest, "INVALID_DATE", "date_to must use YYYY-MM-DD format")
		}
		dateTo = &t
	}

	filter := domain.StockOpnameFilter{
		Search:   strings.TrimSpace(c.Query("search")),
		Status:   statusPtr,
		DateFrom: dateFrom,
		DateTo:   dateTo,
	}

	items, total, err := h.opnameUC.List(c.Context(), filter, params)
	if err != nil {
		return mapInventoryError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toStockOpnameSummaryResponses(items), meta)
}

func (h *InventoryHandler) GetOpnameByID(c fiber.Ctx) error {
	id := c.Params("id")
	item, err := h.opnameUC.GetByID(c.Context(), id)
	if err != nil {
		return mapInventoryError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "", toStockOpnameDetailResponse(item))
}

func (h *InventoryHandler) CreateOpname(c fiber.Ctx) error {
	var req CreateStockOpnameRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	opnameDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.OpnameDate))
	if err != nil {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", map[string][]string{
			"opname_date": {"opname_date must use YYYY-MM-DD format"},
		})
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "user is unauthenticated")
	}

	item, err := h.opnameUC.Create(c.Context(), userID, usecase.CreateStockOpnameInput{
		OpnameDate:  opnameDate,
		Notes:       req.Notes,
		MaterialIDs: req.MaterialIDs,
	})
	if err != nil {
		return mapInventoryError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "stock opname draft created", toStockOpnameDetailResponse(item))
}

func (h *InventoryHandler) UpdateOpname(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateStockOpnameRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	items := make([]usecase.UpdateStockOpnameItemInput, len(req.Items))
	for i, in := range req.Items {
		qty, err := decimal.NewFromString(strings.TrimSpace(in.PhysicalQty))
		if err != nil {
			return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", map[string][]string{
				"physical_qty": {"physical_qty must be a valid decimal string"},
			})
		}
		items[i] = usecase.UpdateStockOpnameItemInput{
			MaterialID:  in.MaterialID,
			PhysicalQty: qty,
			Notes:       in.Notes,
		}
	}

	item, err := h.opnameUC.Update(c.Context(), id, usecase.UpdateStockOpnameInput{
		Notes: req.Notes,
		Items: items,
	})
	if err != nil {
		return mapInventoryError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "stock opname updated", toStockOpnameDetailResponse(item))
}

func (h *InventoryHandler) SubmitOpname(c fiber.Ctx) error {
	id := c.Params("id")
	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "user is unauthenticated")
	}

	item, err := h.opnameUC.Submit(c.Context(), id, userID)
	if err != nil {
		return mapInventoryError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "stock opname submitted", toStockOpnameDetailResponse(item))
}

func (h *InventoryHandler) ApproveOpname(c fiber.Ctx) error {
	id := c.Params("id")
	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "user is unauthenticated")
	}

	item, err := h.opnameUC.Approve(c.Context(), id, userID)
	if err != nil {
		return mapInventoryError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "stock opname approved", toStockOpnameDetailResponse(item))
}

func (h *InventoryHandler) RejectOpname(c fiber.Ctx) error {
	id := c.Params("id")
	var req RejectRequest
	_ = c.Bind().Body(&req)

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "user is unauthenticated")
	}

	item, err := h.opnameUC.Reject(c.Context(), id, userID, req.RejectionReason)
	if err != nil {
		return mapInventoryError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "stock opname rejected", toStockOpnameDetailResponse(item))
}

func mapInventoryError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrStockNotFound),
		errors.Is(err, domain.ErrMaterialNotFound),
		errors.Is(err, domain.ErrUoMNotFound),
		errors.Is(err, domain.ErrAdjustmentNotFound),
		errors.Is(err, domain.ErrOpnameNotFound):
		return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrInsufficientStock):
		return response.Fail(c, fiber.StatusConflict, "INSUFFICIENT_STOCK", err.Error())
	case errors.Is(err, domain.ErrInvalidAdjustmentState),
		errors.Is(err, domain.ErrInvalidOpnameState):
		return response.Fail(c, fiber.StatusConflict, "INVALID_STATE_TRANSITION", err.Error())
	case errors.Is(err, domain.ErrInvalidQuantity),
		errors.Is(err, domain.ErrDecimalNotAllowed),
		errors.Is(err, domain.ErrInvalidUoMConversion),
		errors.Is(err, domain.ErrInvalidMovementType),
		errors.Is(err, domain.ErrEmptyOpnameItems):
		return response.Fail(c, fiber.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", err.Error())
	default:
		return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
	}
}
