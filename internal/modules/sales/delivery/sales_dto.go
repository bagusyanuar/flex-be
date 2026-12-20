package delivery

import (
	"time"

	"github.com/bagusyanuar/flex-be/internal/modules/sales/usecase"
)

// SalesItemRequest represents a single sale line item in HTTP requests.
type SalesItemRequest struct {
	MaterialID     string  `json:"material_id" validate:"required,uuid4"`
	UoMID          string  `json:"uom_id" validate:"required,uuid4"`
	Qty            string  `json:"qty" validate:"required"`
	UnitPrice      int64   `json:"unit_price" validate:"gte=0"`
	DiscountAmount int64   `json:"discount_amount" validate:"gte=0"`
	Notes          *string `json:"notes"`
}

// CreateSalesRequest represents the request body for creating a sale.
type CreateSalesRequest struct {
	CustomerID     *string            `json:"customer_id" validate:"omitempty,uuid4"`
	CustomerName   *string            `json:"customer_name" validate:"omitempty,max=150"`
	SalesDate      string             `json:"sales_date" validate:"required"`
	DueDate        *string            `json:"due_date"`
	DiscountAmount int64              `json:"discount_amount" validate:"gte=0"`
	Notes          *string            `json:"notes"`
	AutoConfirm    bool               `json:"auto_confirm"`
	Items          []SalesItemRequest `json:"items" validate:"required,min=1,dive"`
}

// UpdateSalesRequest represents the request body for updating a DRAFT sale.
type UpdateSalesRequest struct {
	CustomerID     *string            `json:"customer_id" validate:"omitempty,uuid4"`
	CustomerName   *string            `json:"customer_name" validate:"omitempty,max=150"`
	SalesDate      string             `json:"sales_date" validate:"required"`
	DueDate        *string            `json:"due_date"`
	DiscountAmount int64              `json:"discount_amount" validate:"gte=0"`
	Notes          *string            `json:"notes"`
	Items          []SalesItemRequest `json:"items" validate:"required,min=1,dive"`
}

// CancelSalesRequest represents an optional cancellation reason payload.
type CancelSalesRequest struct {
	CancellationReason *string `json:"cancellation_reason"`
}

// RecordSalesPaymentRequest represents a customer receivable payment payload.
type RecordSalesPaymentRequest struct {
	PaymentDate     string  `json:"payment_date" validate:"required"`
	Amount          int64   `json:"amount" validate:"required,gt=0"`
	PaymentMethod   string  `json:"payment_method" validate:"required,oneof=CASH TRANSFER GIRO OTHER"`
	ReferenceNumber *string `json:"reference_number" validate:"omitempty,max=100"`
	Notes           *string `json:"notes"`
}

// SalesSummaryResponse represents a sale summary in HTTP responses.
type SalesSummaryResponse struct {
	ID                 string     `json:"id"`
	SalesNumber        string     `json:"sales_number"`
	CustomerID         *string    `json:"customer_id"`
	CustomerName       string     `json:"customer_name"`
	SalesDate          string     `json:"sales_date"`
	DueDate            *string    `json:"due_date"`
	SubtotalAmount     int64      `json:"subtotal_amount"`
	DiscountAmount     int64      `json:"discount_amount"`
	TotalAmount        int64      `json:"total_amount"`
	PaidAmount         int64      `json:"paid_amount"`
	RemainingAmount    int64      `json:"remaining_amount"`
	Currency           string     `json:"currency"`
	Status             string     `json:"status"`
	PaymentStatus      string     `json:"payment_status"`
	Notes              *string    `json:"notes"`
	CreatedBy          string     `json:"created_by"`
	ConfirmedBy        *string    `json:"confirmed_by"`
	ConfirmedAt        *time.Time `json:"confirmed_at"`
	CancelledBy        *string    `json:"cancelled_by"`
	CancelledAt        *time.Time `json:"cancelled_at"`
	CancellationReason *string    `json:"cancellation_reason"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// SalesItemResponse represents a sale line item in HTTP responses.
type SalesItemResponse struct {
	ID             string  `json:"id"`
	MaterialID     string  `json:"material_id"`
	SKU            string  `json:"sku"`
	VariantName    string  `json:"variant_name"`
	UoMID          string  `json:"uom_id"`
	UoMCode        string  `json:"uom_code"`
	Qty            string  `json:"qty"`
	UnitPrice      int64   `json:"unit_price"`
	DiscountAmount int64   `json:"discount_amount"`
	Subtotal       int64   `json:"subtotal"`
	Currency       string  `json:"currency"`
	Notes          *string `json:"notes"`
}

// SalesPaymentResponse represents a payment history record in HTTP responses.
type SalesPaymentResponse struct {
	ID              string    `json:"id"`
	PaymentNumber   string    `json:"payment_number"`
	PaymentDate     string    `json:"payment_date"`
	Amount          int64     `json:"amount"`
	Currency        string    `json:"currency"`
	PaymentMethod   string    `json:"payment_method"`
	ReferenceNumber *string   `json:"reference_number"`
	Notes           *string   `json:"notes"`
	CreatedBy       string    `json:"created_by"`
	CreatedAt       time.Time `json:"created_at"`
}

// SalesDetailResponse extends SalesSummaryResponse with items and payment history.
type SalesDetailResponse struct {
	SalesSummaryResponse
	Items    []SalesItemResponse    `json:"items"`
	Payments []SalesPaymentResponse `json:"payments"`
}

func toSalesSummaryResponse(v usecase.SalesSummaryView) SalesSummaryResponse {
	var dueDate *string
	if v.DueDate != nil {
		d := v.DueDate.Format("2006-01-02")
		dueDate = &d
	}
	return SalesSummaryResponse{
		ID:                 v.ID,
		SalesNumber:        v.SalesNumber,
		CustomerID:         v.CustomerID,
		CustomerName:       v.CustomerName,
		SalesDate:          v.SalesDate.Format("2006-01-02"),
		DueDate:            dueDate,
		SubtotalAmount:     v.SubtotalAmount.Amount(),
		DiscountAmount:     v.DiscountAmount.Amount(),
		TotalAmount:        v.TotalAmount.Amount(),
		PaidAmount:         v.PaidAmount.Amount(),
		RemainingAmount:    v.RemainingAmount.Amount(),
		Currency:           v.TotalAmount.Currency(),
		Status:             string(v.Status),
		PaymentStatus:      string(v.PaymentStatus),
		Notes:              v.Notes,
		CreatedBy:          v.CreatedBy,
		ConfirmedBy:        v.ConfirmedBy,
		ConfirmedAt:        v.ConfirmedAt,
		CancelledBy:        v.CancelledBy,
		CancelledAt:        v.CancelledAt,
		CancellationReason: v.CancellationReason,
		CreatedAt:          v.CreatedAt,
		UpdatedAt:          v.UpdatedAt,
	}
}

func toSalesSummaryResponses(views []usecase.SalesSummaryView) []SalesSummaryResponse {
	out := make([]SalesSummaryResponse, len(views))
	for i, v := range views {
		out[i] = toSalesSummaryResponse(v)
	}
	return out
}

func toSalesDetailResponse(v *usecase.SalesDetailView) SalesDetailResponse {
	items := make([]SalesItemResponse, len(v.Items))
	for i, item := range v.Items {
		items[i] = SalesItemResponse{
			ID:             item.ID,
			MaterialID:     item.MaterialID,
			SKU:            item.SKU,
			VariantName:    item.VariantName,
			UoMID:          item.UoMID,
			UoMCode:        item.UoMCode,
			Qty:            item.Qty.StringFixed(4),
			UnitPrice:      item.UnitPrice.Amount(),
			DiscountAmount: item.DiscountAmount.Amount(),
			Subtotal:       item.Subtotal.Amount(),
			Currency:       item.Subtotal.Currency(),
			Notes:          item.Notes,
		}
	}

	payments := make([]SalesPaymentResponse, len(v.Payments))
	for i, pay := range v.Payments {
		payments[i] = SalesPaymentResponse{
			ID:              pay.ID,
			PaymentNumber:   pay.PaymentNumber,
			PaymentDate:     pay.PaymentDate.Format("2006-01-02"),
			Amount:          pay.Amount.Amount(),
			Currency:        pay.Amount.Currency(),
			PaymentMethod:   string(pay.PaymentMethod),
			ReferenceNumber: pay.ReferenceNumber,
			Notes:           pay.Notes,
			CreatedBy:       pay.CreatedBy,
			CreatedAt:       pay.CreatedAt,
		}
	}

	return SalesDetailResponse{
		SalesSummaryResponse: toSalesSummaryResponse(v.SalesSummaryView),
		Items:                items,
		Payments:             payments,
	}
}
