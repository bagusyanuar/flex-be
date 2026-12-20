package delivery

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/shopspring/decimal"

	"github.com/bagusyanuar/flex-be/internal/middleware"
	invdomain "github.com/bagusyanuar/flex-be/internal/modules/inventory/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/purchase/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/purchase/usecase"
	"github.com/bagusyanuar/flex-be/pkg/contextutil"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// PurchaseHandler handles HTTP requests for the purchase module.
type PurchaseHandler struct {
	uc          *usecase.PurchaseUsecase
	permChecker middleware.PermissionChecker
}

// NewPurchaseHandler registers purchase routes on the provided API router group.
func NewPurchaseHandler(
	api fiber.Router,
	uc *usecase.PurchaseUsecase,
	jwtManager *jwt.Manager,
	permChecker middleware.PermissionChecker,
) *PurchaseHandler {
	h := &PurchaseHandler{uc: uc, permChecker: permChecker}

	requirePerm := func(code string) fiber.Handler {
		if permChecker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(permChecker, code)
	}

	group := api.Group("/purchases", middleware.Auth(jwtManager))
	group.Get("", requirePerm("purchase.view"), h.List)
	group.Get("/:id", requirePerm("purchase.view"), h.GetByID)
	group.Post("", requirePerm("purchase.create"), h.Create)
	group.Put("/:id", requirePerm("purchase.create"), h.Update)
	group.Delete("/:id", requirePerm("purchase.create"), h.Delete)
	group.Post("/:id/confirm", requirePerm("purchase.confirm"), h.Confirm)
	group.Post("/:id/cancel", requirePerm("purchase.cancel"), h.Cancel)
	group.Post("/:id/payments", requirePerm("purchase.pay"), h.RecordPayment)

	return h
}

func (h *PurchaseHandler) List(c fiber.Ctx) error {
	params := response.ParsePagination(c)

	var supplierID *string
	if raw := strings.TrimSpace(c.Query("supplier_id")); raw != "" {
		supplierID = &raw
	}
	var statusPtr *domain.PurchaseStatus
	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		s := domain.PurchaseStatus(strings.ToUpper(raw))
		statusPtr = &s
	}
	var payStatusPtr *domain.PaymentStatus
	if raw := strings.TrimSpace(c.Query("payment_status")); raw != "" {
		ps := domain.PaymentStatus(strings.ToUpper(raw))
		payStatusPtr = &ps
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

	filter := domain.PurchaseFilter{
		Search:        strings.TrimSpace(c.Query("search")),
		SupplierID:    supplierID,
		Status:        statusPtr,
		PaymentStatus: payStatusPtr,
		DateFrom:      dateFrom,
		DateTo:        dateTo,
	}

	items, total, err := h.uc.List(c.Context(), filter, params)
	if err != nil {
		return mapPurchaseError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toPurchaseSummaryResponses(items), meta)
}

func (h *PurchaseHandler) GetByID(c fiber.Ctx) error {
	id := c.Params("id")
	item, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return mapPurchaseError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "", toPurchaseDetailResponse(item))
}

func (h *PurchaseHandler) Create(c fiber.Ctx) error {
	var req CreatePurchaseRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "user is unauthenticated")
	}

	if req.AutoConfirm && h.permChecker != nil {
		allowed, err := h.permChecker.HasPermission(c.Context(), userID, "purchase.confirm")
		if err != nil || !allowed {
			return response.Fail(c, fiber.StatusForbidden, "FORBIDDEN", "missing purchase.confirm permission for auto_confirm")
		}
	}

	purchaseDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.PurchaseDate))
	if err != nil {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", map[string][]string{
			"purchase_date": {"purchase_date must use YYYY-MM-DD format"},
		})
	}
	dueDate, err := parseOptionalDate(req.DueDate)
	if err != nil {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", map[string][]string{
			"due_date": {"due_date must use YYYY-MM-DD format"},
		})
	}

	items, ok := parsePurchaseItems(c, req.Items)
	if !ok {
		return nil
	}

	res, err := h.uc.Create(c.Context(), userID, usecase.CreatePurchaseInput{
		SupplierID:            req.SupplierID,
		SupplierName:          req.SupplierName,
		SupplierInvoiceNumber: req.SupplierInvoiceNumber,
		PurchaseDate:          purchaseDate,
		DueDate:               dueDate,
		DiscountAmount:        req.DiscountAmount,
		Notes:                 req.Notes,
		AutoConfirm:           req.AutoConfirm,
		Items:                 items,
	})
	if err != nil {
		return mapPurchaseError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "purchase created successfully", toPurchaseDetailResponse(res))
}

func (h *PurchaseHandler) Update(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdatePurchaseRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	purchaseDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.PurchaseDate))
	if err != nil {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", map[string][]string{
			"purchase_date": {"purchase_date must use YYYY-MM-DD format"},
		})
	}
	dueDate, err := parseOptionalDate(req.DueDate)
	if err != nil {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", map[string][]string{
			"due_date": {"due_date must use YYYY-MM-DD format"},
		})
	}

	items, ok := parsePurchaseItems(c, req.Items)
	if !ok {
		return nil
	}

	res, err := h.uc.Update(c.Context(), id, usecase.UpdatePurchaseInput{
		SupplierID:            req.SupplierID,
		SupplierName:          req.SupplierName,
		SupplierInvoiceNumber: req.SupplierInvoiceNumber,
		PurchaseDate:          purchaseDate,
		DueDate:               dueDate,
		DiscountAmount:        req.DiscountAmount,
		Notes:                 req.Notes,
		Items:                 items,
	})
	if err != nil {
		return mapPurchaseError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "purchase updated successfully", toPurchaseDetailResponse(res))
}

func (h *PurchaseHandler) Delete(c fiber.Ctx) error {
	id := c.Params("id")
	if err := h.uc.Delete(c.Context(), id); err != nil {
		return mapPurchaseError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "purchase draft deleted", nil)
}

func (h *PurchaseHandler) Confirm(c fiber.Ctx) error {
	id := c.Params("id")
	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "user is unauthenticated")
	}

	res, err := h.uc.Confirm(c.Context(), id, userID)
	if err != nil {
		return mapPurchaseError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "purchase confirmed and stock updated", toPurchaseDetailResponse(res))
}

func (h *PurchaseHandler) Cancel(c fiber.Ctx) error {
	id := c.Params("id")
	var req CancelPurchaseRequest
	_ = c.Bind().Body(&req)

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "user is unauthenticated")
	}

	res, err := h.uc.Cancel(c.Context(), id, userID, req.CancellationReason)
	if err != nil {
		return mapPurchaseError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "purchase cancelled and stock reversed", toPurchaseDetailResponse(res))
}

func (h *PurchaseHandler) RecordPayment(c fiber.Ctx) error {
	id := c.Params("id")
	var req RecordPurchasePaymentRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	payDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.PaymentDate))
	if err != nil {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", map[string][]string{
			"payment_date": {"payment_date must use YYYY-MM-DD format"},
		})
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "user is unauthenticated")
	}

	res, err := h.uc.RecordPayment(c.Context(), id, userID, usecase.RecordPurchasePaymentInput{
		PaymentDate:     payDate,
		Amount:          req.Amount,
		PaymentMethod:   domain.PaymentMethod(req.PaymentMethod),
		ReferenceNumber: req.ReferenceNumber,
		Notes:           req.Notes,
	})
	if err != nil {
		return mapPurchaseError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "purchase payment recorded", toPurchaseDetailResponse(res))
}

func parseOptionalDate(raw *string) (*time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", strings.TrimSpace(*raw))
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func parsePurchaseItems(c fiber.Ctx, reqItems []PurchaseItemRequest) ([]usecase.PurchaseItemInput, bool) {
	items := make([]usecase.PurchaseItemInput, len(reqItems))
	for i, item := range reqItems {
		qty, err := decimal.NewFromString(strings.TrimSpace(item.Qty))
		if err != nil {
			_ = response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", map[string][]string{
				"qty": {"qty must be a valid decimal string"},
			})
			return nil, false
		}
		items[i] = usecase.PurchaseItemInput{
			MaterialID:     item.MaterialID,
			UoMID:          item.UoMID,
			Qty:            qty,
			UnitPrice:      item.UnitPrice,
			DiscountAmount: item.DiscountAmount,
			Notes:          item.Notes,
		}
	}
	return items, true
}

func mapPurchaseError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrPurchaseNotFound),
		errors.Is(err, domain.ErrSupplierNotFound),
		errors.Is(err, domain.ErrMaterialNotFound),
		errors.Is(err, domain.ErrUoMNotFound),
		errors.Is(err, invdomain.ErrMaterialNotFound),
		errors.Is(err, invdomain.ErrUoMNotFound):
		return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrInvalidPurchaseState),
		errors.Is(err, domain.ErrCannotCancelWithPaid),
		errors.Is(err, domain.ErrInsufficientStockVoid),
		errors.Is(err, invdomain.ErrInsufficientStock):
		return response.Fail(c, fiber.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, domain.ErrSupplierRequired),
		errors.Is(err, domain.ErrSupplierInactive),
		errors.Is(err, domain.ErrEmptyPurchaseItems),
		errors.Is(err, domain.ErrInvalidQuantity),
		errors.Is(err, domain.ErrInvalidAmount),
		errors.Is(err, domain.ErrDiscountExceedsTotal),
		errors.Is(err, domain.ErrPaymentExceedsBalance),
		errors.Is(err, domain.ErrInvalidPaymentMethod),
		errors.Is(err, invdomain.ErrDecimalNotAllowed),
		errors.Is(err, invdomain.ErrInvalidUoMConversion):
		return response.Fail(c, fiber.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", err.Error())
	default:
		return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
	}
}
