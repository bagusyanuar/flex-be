package delivery

import (
	"time"

	"github.com/bagusyanuar/flex-be/internal/modules/purchase/usecase"
)

// PurchaseItemRequest represents a single purchase line item in HTTP requests.
type PurchaseItemRequest struct {
	MaterialID     string  `json:"material_id" validate:"required,uuid4"`
	UoMID          string  `json:"uom_id" validate:"required,uuid4"`
	Qty            string  `json:"qty" validate:"required"`
	UnitPrice      int64   `json:"unit_price" validate:"gte=0"`
	DiscountAmount int64   `json:"discount_amount" validate:"gte=0"`
	Notes          *string `json:"notes"`
}

// CreatePurchaseRequest represents the request body for creating a purchase.
type CreatePurchaseRequest struct {
	SupplierID            *string               `json:"supplier_id" validate:"omitempty,uuid4"`
	SupplierName          *string               `json:"supplier_name" validate:"omitempty,max=150"`
	SupplierInvoiceNumber *string               `json:"supplier_invoice_number" validate:"omitempty,max=100"`
	PurchaseDate          string                `json:"purchase_date" validate:"required"`
	DueDate               *string               `json:"due_date"`
	DiscountAmount        int64                 `json:"discount_amount" validate:"gte=0"`
	Notes                 *string               `json:"notes"`
	AutoConfirm           bool                  `json:"auto_confirm"`
	Items                 []PurchaseItemRequest `json:"items" validate:"required,min=1,dive"`
}

// UpdatePurchaseRequest represents the request body for updating a DRAFT purchase.
type UpdatePurchaseRequest struct {
	SupplierID            *string               `json:"supplier_id" validate:"omitempty,uuid4"`
	SupplierName          *string               `json:"supplier_name" validate:"omitempty,max=150"`
	SupplierInvoiceNumber *string               `json:"supplier_invoice_number" validate:"omitempty,max=100"`
	PurchaseDate          string                `json:"purchase_date" validate:"required"`
	DueDate               *string               `json:"due_date"`
	DiscountAmount        int64                 `json:"discount_amount" validate:"gte=0"`
	Notes                 *string               `json:"notes"`
	Items                 []PurchaseItemRequest `json:"items" validate:"required,min=1,dive"`
}

// CancelPurchaseRequest represents an optional cancellation reason payload.
type CancelPurchaseRequest struct {
	CancellationReason *string `json:"cancellation_reason"`
}

// RecordPurchasePaymentRequest represents a supplier debt payment payload.
type RecordPurchasePaymentRequest struct {
	PaymentDate     string  `json:"payment_date" validate:"required"`
	Amount          int64   `json:"amount" validate:"required,gt=0"`
	PaymentMethod   string  `json:"payment_method" validate:"required,oneof=CASH TRANSFER GIRO OTHER"`
	ReferenceNumber *string `json:"reference_number" validate:"omitempty,max=100"`
	Notes           *string `json:"notes"`
}

// PurchaseSummaryResponse represents a purchase summary in HTTP responses.
type PurchaseSummaryResponse struct {
	ID                    string     `json:"id"`
	PurchaseNumber        string     `json:"purchase_number"`
	SupplierID            *string    `json:"supplier_id"`
	SupplierName          string     `json:"supplier_name"`
	SupplierInvoiceNumber *string    `json:"supplier_invoice_number"`
	PurchaseDate          string     `json:"purchase_date"`
	DueDate               *string    `json:"due_date"`
	SubtotalAmount        int64      `json:"subtotal_amount"`
	DiscountAmount        int64      `json:"discount_amount"`
	TotalAmount           int64      `json:"total_amount"`
	PaidAmount            int64      `json:"paid_amount"`
	RemainingAmount       int64      `json:"remaining_amount"`
	Currency              string     `json:"currency"`
	Status                string     `json:"status"`
	PaymentStatus         string     `json:"payment_status"`
	Notes                 *string    `json:"notes"`
	CreatedBy             string     `json:"created_by"`
	ConfirmedBy           *string    `json:"confirmed_by"`
	ConfirmedAt           *time.Time `json:"confirmed_at"`
	CancelledBy           *string    `json:"cancelled_by"`
	CancelledAt           *time.Time `json:"cancelled_at"`
	CancellationReason    *string    `json:"cancellation_reason"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

// PurchaseItemResponse represents a purchase line item in HTTP responses.
type PurchaseItemResponse struct {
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

// PurchasePaymentResponse represents a payment history record in HTTP responses.
type PurchasePaymentResponse struct {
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

// PurchaseDetailResponse extends PurchaseSummaryResponse with items and payment history.
type PurchaseDetailResponse struct {
	PurchaseSummaryResponse
	Items    []PurchaseItemResponse    `json:"items"`
	Payments []PurchasePaymentResponse `json:"payments"`
}

func toPurchaseSummaryResponse(v usecase.PurchaseSummaryView) PurchaseSummaryResponse {
	var dueDate *string
	if v.DueDate != nil {
		d := v.DueDate.Format("2006-01-02")
		dueDate = &d
	}
	return PurchaseSummaryResponse{
		ID:                    v.ID,
		PurchaseNumber:        v.PurchaseNumber,
		SupplierID:            v.SupplierID,
		SupplierName:          v.SupplierName,
		SupplierInvoiceNumber: v.SupplierInvoiceNumber,
		PurchaseDate:          v.PurchaseDate.Format("2006-01-02"),
		DueDate:               dueDate,
		SubtotalAmount:        v.SubtotalAmount.Amount(),
		DiscountAmount:        v.DiscountAmount.Amount(),
		TotalAmount:           v.TotalAmount.Amount(),
		PaidAmount:            v.PaidAmount.Amount(),
		RemainingAmount:       v.RemainingAmount.Amount(),
		Currency:              v.TotalAmount.Currency(),
		Status:                string(v.Status),
		PaymentStatus:         string(v.PaymentStatus),
		Notes:                 v.Notes,
		CreatedBy:             v.CreatedBy,
		ConfirmedBy:           v.ConfirmedBy,
		ConfirmedAt:           v.ConfirmedAt,
		CancelledBy:           v.CancelledBy,
		CancelledAt:           v.CancelledAt,
		CancellationReason:    v.CancellationReason,
		CreatedAt:             v.CreatedAt,
		UpdatedAt:             v.UpdatedAt,
	}
}

func toPurchaseSummaryResponses(views []usecase.PurchaseSummaryView) []PurchaseSummaryResponse {
	out := make([]PurchaseSummaryResponse, len(views))
	for i, v := range views {
		out[i] = toPurchaseSummaryResponse(v)
	}
	return out
}

func toPurchaseDetailResponse(v *usecase.PurchaseDetailView) PurchaseDetailResponse {
	items := make([]PurchaseItemResponse, len(v.Items))
	for i, item := range v.Items {
		items[i] = PurchaseItemResponse{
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

	payments := make([]PurchasePaymentResponse, len(v.Payments))
	for i, pay := range v.Payments {
		payments[i] = PurchasePaymentResponse{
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

	return PurchaseDetailResponse{
		PurchaseSummaryResponse: toPurchaseSummaryResponse(v.PurchaseSummaryView),
		Items:                   items,
		Payments:                payments,
	}
}
