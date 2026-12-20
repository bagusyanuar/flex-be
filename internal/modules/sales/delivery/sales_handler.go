package delivery

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/shopspring/decimal"

	"github.com/bagusyanuar/flex-be/internal/middleware"
	invdomain "github.com/bagusyanuar/flex-be/internal/modules/inventory/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/sales/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/sales/usecase"
	"github.com/bagusyanuar/flex-be/pkg/contextutil"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// SalesHandler handles HTTP requests for the sales module.
type SalesHandler struct {
	uc          *usecase.SalesUsecase
	permChecker middleware.PermissionChecker
}

// NewSalesHandler registers sales routes on the provided API router group.
func NewSalesHandler(
	api fiber.Router,
	uc *usecase.SalesUsecase,
	jwtManager *jwt.Manager,
	permChecker middleware.PermissionChecker,
) *SalesHandler {
	h := &SalesHandler{uc: uc, permChecker: permChecker}

	requirePerm := func(code string) fiber.Handler {
		if permChecker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(permChecker, code)
	}

	group := api.Group("/sales", middleware.Auth(jwtManager))
	group.Get("", requirePerm("sales.view"), h.List)
	group.Get("/:id", requirePerm("sales.view"), h.GetByID)
	group.Post("", requirePerm("sales.create"), h.Create)
	group.Put("/:id", requirePerm("sales.create"), h.Update)
	group.Delete("/:id", requirePerm("sales.create"), h.Delete)
	group.Post("/:id/confirm", requirePerm("sales.confirm"), h.Confirm)
	group.Post("/:id/cancel", requirePerm("sales.cancel"), h.Cancel)
	group.Post("/:id/payments", requirePerm("sales.pay"), h.RecordPayment)

	return h
}

func (h *SalesHandler) List(c fiber.Ctx) error {
	params := response.ParsePagination(c)

	var customerID *string
	if raw := strings.TrimSpace(c.Query("customer_id")); raw != "" {
		customerID = &raw
	}
	var statusPtr *domain.SalesStatus
	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		s := domain.SalesStatus(strings.ToUpper(raw))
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

	filter := domain.SalesFilter{
		Search:        strings.TrimSpace(c.Query("search")),
		CustomerID:    customerID,
		Status:        statusPtr,
		PaymentStatus: payStatusPtr,
		DateFrom:      dateFrom,
		DateTo:        dateTo,
	}

	items, total, err := h.uc.List(c.Context(), filter, params)
	if err != nil {
		return mapSalesError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toSalesSummaryResponses(items), meta)
}

func (h *SalesHandler) GetByID(c fiber.Ctx) error {
	id := c.Params("id")
	item, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return mapSalesError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "", toSalesDetailResponse(item))
}

func (h *SalesHandler) Create(c fiber.Ctx) error {
	var req CreateSalesRequest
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
		allowed, err := h.permChecker.HasPermission(c.Context(), userID, "sales.confirm")
		if err != nil || !allowed {
			return response.Fail(c, fiber.StatusForbidden, "FORBIDDEN", "missing sales.confirm permission for auto_confirm")
		}
	}

	salesDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.SalesDate))
	if err != nil {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", map[string][]string{
			"sales_date": {"sales_date must use YYYY-MM-DD format"},
		})
	}
	dueDate, err := parseOptionalDate(req.DueDate)
	if err != nil {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", map[string][]string{
			"due_date": {"due_date must use YYYY-MM-DD format"},
		})
	}

	items, ok := parseSalesItems(c, req.Items)
	if !ok {
		return nil
	}

	res, err := h.uc.Create(c.Context(), userID, usecase.CreateSalesInput{
		CustomerID:     req.CustomerID,
		CustomerName:   req.CustomerName,
		SalesDate:      salesDate,
		DueDate:        dueDate,
		DiscountAmount: req.DiscountAmount,
		Notes:          req.Notes,
		AutoConfirm:    req.AutoConfirm,
		Items:          items,
	})
	if err != nil {
		return mapSalesError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "sale created successfully", toSalesDetailResponse(res))
}

func (h *SalesHandler) Update(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateSalesRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	salesDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.SalesDate))
	if err != nil {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", map[string][]string{
			"sales_date": {"sales_date must use YYYY-MM-DD format"},
		})
	}
	dueDate, err := parseOptionalDate(req.DueDate)
	if err != nil {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", map[string][]string{
			"due_date": {"due_date must use YYYY-MM-DD format"},
		})
	}

	items, ok := parseSalesItems(c, req.Items)
	if !ok {
		return nil
	}

	res, err := h.uc.Update(c.Context(), id, usecase.UpdateSalesInput{
		CustomerID:     req.CustomerID,
		CustomerName:   req.CustomerName,
		SalesDate:      salesDate,
		DueDate:        dueDate,
		DiscountAmount: req.DiscountAmount,
		Notes:          req.Notes,
		Items:          items,
	})
	if err != nil {
		return mapSalesError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "sale updated successfully", toSalesDetailResponse(res))
}

func (h *SalesHandler) Delete(c fiber.Ctx) error {
	id := c.Params("id")
	if err := h.uc.Delete(c.Context(), id); err != nil {
		return mapSalesError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "sale draft deleted", nil)
}

func (h *SalesHandler) Confirm(c fiber.Ctx) error {
	id := c.Params("id")
	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "user is unauthenticated")
	}

	res, err := h.uc.Confirm(c.Context(), id, userID)
	if err != nil {
		return mapSalesError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "sale confirmed and stock deducted", toSalesDetailResponse(res))
}

func (h *SalesHandler) Cancel(c fiber.Ctx) error {
	id := c.Params("id")
	var req CancelSalesRequest
	_ = c.Bind().Body(&req)

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "user is unauthenticated")
	}

	res, err := h.uc.Cancel(c.Context(), id, userID, req.CancellationReason)
	if err != nil {
		return mapSalesError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "sale cancelled and stock restored", toSalesDetailResponse(res))
}

func (h *SalesHandler) RecordPayment(c fiber.Ctx) error {
	id := c.Params("id")
	var req RecordSalesPaymentRequest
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

	res, err := h.uc.RecordPayment(c.Context(), id, userID, usecase.RecordSalesPaymentInput{
		PaymentDate:     payDate,
		Amount:          req.Amount,
		PaymentMethod:   domain.PaymentMethod(req.PaymentMethod),
		ReferenceNumber: req.ReferenceNumber,
		Notes:           req.Notes,
	})
	if err != nil {
		return mapSalesError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "sales payment recorded", toSalesDetailResponse(res))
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

func parseSalesItems(c fiber.Ctx, reqItems []SalesItemRequest) ([]usecase.SalesItemInput, bool) {
	items := make([]usecase.SalesItemInput, len(reqItems))
	for i, item := range reqItems {
		qty, err := decimal.NewFromString(strings.TrimSpace(item.Qty))
		if err != nil {
			_ = response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", map[string][]string{
				"qty": {"qty must be a valid decimal string"},
			})
			return nil, false
		}
		items[i] = usecase.SalesItemInput{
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

func mapSalesError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrSalesNotFound),
		errors.Is(err, domain.ErrCustomerNotFound),
		errors.Is(err, domain.ErrMaterialNotFound),
		errors.Is(err, domain.ErrUoMNotFound),
		errors.Is(err, invdomain.ErrMaterialNotFound),
		errors.Is(err, invdomain.ErrUoMNotFound):
		return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrInvalidSalesState),
		errors.Is(err, domain.ErrCannotCancelWithPaid),
		errors.Is(err, invdomain.ErrInsufficientStock):
		return response.Fail(c, fiber.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, domain.ErrCustomerRequired),
		errors.Is(err, domain.ErrCustomerInactive),
		errors.Is(err, domain.ErrEmptySalesItems),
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
