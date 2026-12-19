package delivery

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/flex-be/internal/middleware"
	"github.com/bagusyanuar/flex-be/internal/modules/customer/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/customer/usecase"
	"github.com/bagusyanuar/flex-be/pkg/jwt"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// CustomerHandler handles HTTP requests for the customer module.
type CustomerHandler struct {
	uc *usecase.CustomerUsecase
}

// NewCustomerHandler registers customer routes on the provided API router group.
func NewCustomerHandler(api fiber.Router, uc *usecase.CustomerUsecase, jwtManager *jwt.Manager, permChecker middleware.PermissionChecker) *CustomerHandler {
	h := &CustomerHandler{uc: uc}

	requirePerm := func(code string) fiber.Handler {
		if permChecker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(permChecker, code)
	}

	group := api.Group("/customers", middleware.Auth(jwtManager))
	group.Get("", requirePerm("customer.view"), h.List)
	group.Get("/lookup", h.GetLookup) // Registered BEFORE /:id; open to all authenticated users
	group.Get("/:id", requirePerm("customer.view"), h.GetByID)
	group.Post("", requirePerm("customer.create"), h.Create)
	group.Put("/:id", requirePerm("customer.update"), h.Update)
	group.Patch("/:id/status", requirePerm("customer.update"), h.UpdateStatus)
	group.Delete("/:id", requirePerm("customer.delete"), h.Delete)

	return h
}

func (h *CustomerHandler) List(c fiber.Ctx) error {
	params := response.ParsePagination(c)

	var statusPtr *domain.Status
	if rawStatus := strings.TrimSpace(c.Query("status")); rawStatus != "" {
		s := domain.Status(strings.ToUpper(rawStatus))
		statusPtr = &s
	}

	filter := domain.CustomerFilter{
		Search: strings.TrimSpace(c.Query("search")),
		Status: statusPtr,
	}

	items, total, err := h.uc.List(c.Context(), filter, params)
	if err != nil {
		return mapCustomerError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toCustomerResponses(items), meta)
}

func (h *CustomerHandler) GetLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := domain.CustomerLookupFilter{
		Search: strings.TrimSpace(c.Query("search")),
	}

	items, total, err := h.uc.GetLookup(c.Context(), filter, params)
	if err != nil {
		return mapCustomerError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "", toCustomerLookupResponses(items), meta)
}

func (h *CustomerHandler) GetByID(c fiber.Ctx) error {
	id := c.Params("id")
	cust, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return mapCustomerError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "", toCustomerResponse(cust))
}

func (h *CustomerHandler) Create(c fiber.Ctx) error {
	var req CreateCustomerRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	cust, err := h.uc.Create(c.Context(), usecase.CreateCustomerInput{
		Name:    req.Name,
		Phone:   req.Phone,
		Address: req.Address,
	})
	if err != nil {
		return mapCustomerError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "customer created successfully", toCustomerResponse(cust))
}

func (h *CustomerHandler) Update(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateCustomerRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	cust, err := h.uc.Update(c.Context(), id, usecase.UpdateCustomerInput{
		Name:    req.Name,
		Phone:   req.Phone,
		Address: req.Address,
	})
	if err != nil {
		return mapCustomerError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "customer updated successfully", toCustomerResponse(cust))
}

func (h *CustomerHandler) UpdateStatus(c fiber.Ctx) error {
	id := c.Params("id")
	var req UpdateCustomerStatusRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	cust, err := h.uc.UpdateStatus(c.Context(), id, domain.Status(req.Status))
	if err != nil {
		return mapCustomerError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "customer status updated successfully", toCustomerResponse(cust))
}

func (h *CustomerHandler) Delete(c fiber.Ctx) error {
	id := c.Params("id")
	if err := h.uc.Delete(c.Context(), id); err != nil {
		return mapCustomerError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "customer deleted successfully", nil)
}

func mapCustomerError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrCustomerNotFound):
		return response.Fail(c, fiber.StatusNotFound, "CUSTOMER_NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrInvalidCustomerStatus):
		return response.Fail(c, fiber.StatusUnprocessableEntity, "INVALID_CUSTOMER_STATUS", err.Error())
	case errors.Is(err, domain.ErrCustomerInUse):
		return response.Fail(c, fiber.StatusConflict, "CUSTOMER_IN_USE", err.Error())
	default:
		return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
	}
}
