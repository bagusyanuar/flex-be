package delivery

import (
	"time"

	"github.com/bagusyanuar/flex-be/internal/modules/inventory/usecase"
)

// StockBalanceResponse represents a stock balance item in HTTP responses.
type StockBalanceResponse struct {
	MaterialID  string    `json:"material_id"`
	SKU         string    `json:"sku"`
	ProductName string    `json:"product_name"`
	VariantName string    `json:"variant_name"`
	BaseUoMID   string    `json:"base_uom_id"`
	BaseUoMCode string    `json:"base_uom_code"`
	QtyOnHand   string    `json:"qty_on_hand"`
	MinStock    string    `json:"min_stock"`
	IsLowStock  bool      `json:"is_low_stock"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// UoMConversionResponse represents an alternative UoM conversion in stock detail responses.
type UoMConversionResponse struct {
	UoMID            string `json:"uom_id"`
	UoMCode          string `json:"uom_code"`
	ConversionFactor string `json:"conversion_factor"`
}

// StockBalanceDetailResponse extends StockBalanceResponse with available UoM conversions.
type StockBalanceDetailResponse struct {
	StockBalanceResponse
	UoMConversions []UoMConversionResponse `json:"uom_conversions"`
}

// StockLedgerResponse represents an immutable stock ledger entry in HTTP responses.
type StockLedgerResponse struct {
	ID               string    `json:"id"`
	MaterialID       string    `json:"material_id"`
	SKU              string    `json:"sku"`
	VariantName      string    `json:"variant_name"`
	MovementType     string    `json:"movement_type"`
	ReferenceType    string    `json:"reference_type"`
	ReferenceID      string    `json:"reference_id"`
	ReferenceNumber  string    `json:"reference_number"`
	UoMID            string    `json:"uom_id"`
	UoMCode          string    `json:"uom_code"`
	QtyInput         string    `json:"qty_input"`
	ConversionFactor string    `json:"conversion_factor"`
	BaseUoMID        string    `json:"base_uom_id"`
	BaseUoMCode      string    `json:"base_uom_code"`
	QtyChange        string    `json:"qty_change"`
	BalanceBefore    string    `json:"balance_before"`
	BalanceAfter     string    `json:"balance_after"`
	Notes            *string   `json:"notes"`
	CreatedBy        string    `json:"created_by"`
	CreatedAt        time.Time `json:"created_at"`
}

// CreateStockAdjustmentRequest represents the request body for creating a draft stock adjustment.
type CreateStockAdjustmentRequest struct {
	MaterialID string  `json:"material_id" validate:"required,uuid4"`
	Direction  string  `json:"direction" validate:"required,oneof=IN OUT"`
	UoMID      string  `json:"uom_id" validate:"required,uuid4"`
	QtyInput   string  `json:"qty_input" validate:"required"`
	Reason     string  `json:"reason" validate:"required,oneof=DAMAGED EXPIRED LOST FOUND OTHER"`
	Notes      *string `json:"notes"`
}

// StockAdjustmentResponse represents a stock adjustment in HTTP responses.
type StockAdjustmentResponse struct {
	ID               string     `json:"id"`
	AdjustmentNumber string     `json:"adjustment_number"`
	MaterialID       string     `json:"material_id"`
	SKU              string     `json:"sku"`
	VariantName      string     `json:"variant_name"`
	Direction        string     `json:"direction"`
	UoMID            string     `json:"uom_id"`
	UoMCode          string     `json:"uom_code"`
	QtyInput         string     `json:"qty_input"`
	Reason           string     `json:"reason"`
	Notes            *string    `json:"notes"`
	Status           string     `json:"status"`
	CreatedBy        string     `json:"created_by"`
	ApprovedBy       *string    `json:"approved_by"`
	ApprovedAt       *time.Time `json:"approved_at"`
	RejectionReason  *string    `json:"rejection_reason"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// CreateStockOpnameRequest represents the request body for creating a draft stock opname session.
type CreateStockOpnameRequest struct {
	OpnameDate  string   `json:"opname_date" validate:"required"`
	Notes       *string  `json:"notes"`
	MaterialIDs []string `json:"material_ids" validate:"required,min=1,dive,uuid4"`
}

// UpdateStockOpnameItemRequest represents a physical count line item update.
type UpdateStockOpnameItemRequest struct {
	MaterialID  string  `json:"material_id" validate:"required,uuid4"`
	PhysicalQty string  `json:"physical_qty" validate:"required"`
	Notes       *string `json:"notes"`
}

// UpdateStockOpnameRequest represents the request body for updating a draft stock opname.
type UpdateStockOpnameRequest struct {
	Notes *string                        `json:"notes"`
	Items []UpdateStockOpnameItemRequest `json:"items" validate:"required,min=1,dive"`
}

// StockOpnameSummaryResponse represents a stock opname session summary in HTTP responses.
type StockOpnameSummaryResponse struct {
	ID              string     `json:"id"`
	OpnameNumber    string     `json:"opname_number"`
	OpnameDate      string     `json:"opname_date"`
	Notes           *string    `json:"notes"`
	Status          string     `json:"status"`
	ItemCount       int64      `json:"item_count"`
	CreatedBy       string     `json:"created_by"`
	SubmittedBy     *string    `json:"submitted_by"`
	SubmittedAt     *time.Time `json:"submitted_at"`
	ApprovedBy      *string    `json:"approved_by"`
	ApprovedAt      *time.Time `json:"approved_at"`
	RejectionReason *string    `json:"rejection_reason"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// StockOpnameItemResponse represents a stock opname line item in HTTP responses.
type StockOpnameItemResponse struct {
	ID          string  `json:"id"`
	MaterialID  string  `json:"material_id"`
	SKU         string  `json:"sku"`
	VariantName string  `json:"variant_name"`
	BaseUoMCode string  `json:"base_uom_code"`
	SystemQty   string  `json:"system_qty"`
	PhysicalQty string  `json:"physical_qty"`
	DiffQty     string  `json:"diff_qty"`
	Notes       *string `json:"notes"`
}

// StockOpnameDetailResponse extends StockOpnameSummaryResponse with line items.
type StockOpnameDetailResponse struct {
	StockOpnameSummaryResponse
	Items []StockOpnameItemResponse `json:"items"`
}

// RejectRequest represents an optional rejection reason payload.
type RejectRequest struct {
	RejectionReason *string `json:"rejection_reason"`
}

func toStockBalanceResponse(v usecase.StockBalanceView) StockBalanceResponse {
	return StockBalanceResponse{
		MaterialID:  v.MaterialID,
		SKU:         v.SKU,
		ProductName: v.ProductName,
		VariantName: v.VariantName,
		BaseUoMID:   v.BaseUoMID,
		BaseUoMCode: v.BaseUoMCode,
		QtyOnHand:   v.QtyOnHand.StringFixed(4),
		MinStock:    v.MinStock.StringFixed(4),
		IsLowStock:  v.IsLowStock,
		UpdatedAt:   v.UpdatedAt,
	}
}

func toStockBalanceResponses(views []usecase.StockBalanceView) []StockBalanceResponse {
	out := make([]StockBalanceResponse, len(views))
	for i, v := range views {
		out[i] = toStockBalanceResponse(v)
	}
	return out
}

func toStockBalanceDetailResponse(v *usecase.StockBalanceDetailView) StockBalanceDetailResponse {
	convs := make([]UoMConversionResponse, len(v.UoMConversions))
	for i, c := range v.UoMConversions {
		convs[i] = UoMConversionResponse{
			UoMID:            c.UoMID,
			UoMCode:          c.UoMCode,
			ConversionFactor: c.ConversionFactor.StringFixed(4),
		}
	}
	return StockBalanceDetailResponse{
		StockBalanceResponse: toStockBalanceResponse(v.StockBalanceView),
		UoMConversions:       convs,
	}
}

func toStockLedgerResponses(views []usecase.StockLedgerView) []StockLedgerResponse {
	out := make([]StockLedgerResponse, len(views))
	for i, v := range views {
		out[i] = StockLedgerResponse{
			ID:               v.ID,
			MaterialID:       v.MaterialID,
			SKU:              v.SKU,
			VariantName:      v.VariantName,
			MovementType:     string(v.MovementType),
			ReferenceType:    string(v.ReferenceType),
			ReferenceID:      v.ReferenceID,
			ReferenceNumber:  v.ReferenceNumber,
			UoMID:            v.UoMID,
			UoMCode:          v.UoMCode,
			QtyInput:         v.QtyInput.StringFixed(4),
			ConversionFactor: v.ConversionFactor.StringFixed(4),
			BaseUoMID:        v.BaseUoMID,
			BaseUoMCode:      v.BaseUoMCode,
			QtyChange:        v.QtyChange.StringFixed(4),
			BalanceBefore:    v.BalanceBefore.StringFixed(4),
			BalanceAfter:     v.BalanceAfter.StringFixed(4),
			Notes:            v.Notes,
			CreatedBy:        v.CreatedBy,
			CreatedAt:        v.CreatedAt,
		}
	}
	return out
}

func toStockAdjustmentResponse(v *usecase.StockAdjustmentView) StockAdjustmentResponse {
	return StockAdjustmentResponse{
		ID:               v.ID,
		AdjustmentNumber: v.AdjustmentNumber,
		MaterialID:       v.MaterialID,
		SKU:              v.SKU,
		VariantName:      v.VariantName,
		Direction:        string(v.Direction),
		UoMID:            v.UoMID,
		UoMCode:          v.UoMCode,
		QtyInput:         v.QtyInput.StringFixed(4),
		Reason:           string(v.Reason),
		Notes:            v.Notes,
		Status:           string(v.Status),
		CreatedBy:        v.CreatedBy,
		ApprovedBy:       v.ApprovedBy,
		ApprovedAt:       v.ApprovedAt,
		RejectionReason:  v.RejectionReason,
		CreatedAt:        v.CreatedAt,
		UpdatedAt:        v.UpdatedAt,
	}
}

func toStockAdjustmentResponses(views []usecase.StockAdjustmentView) []StockAdjustmentResponse {
	out := make([]StockAdjustmentResponse, len(views))
	for i := range views {
		out[i] = toStockAdjustmentResponse(&views[i])
	}
	return out
}

func toStockOpnameSummaryResponse(v usecase.StockOpnameSummaryView) StockOpnameSummaryResponse {
	return StockOpnameSummaryResponse{
		ID:              v.ID,
		OpnameNumber:    v.OpnameNumber,
		OpnameDate:      v.OpnameDate.Format("2006-01-02"),
		Notes:           v.Notes,
		Status:          string(v.Status),
		ItemCount:       v.ItemCount,
		CreatedBy:       v.CreatedBy,
		SubmittedBy:     v.SubmittedBy,
		SubmittedAt:     v.SubmittedAt,
		ApprovedBy:      v.ApprovedBy,
		ApprovedAt:      v.ApprovedAt,
		RejectionReason: v.RejectionReason,
		CreatedAt:       v.CreatedAt,
		UpdatedAt:       v.UpdatedAt,
	}
}

func toStockOpnameSummaryResponses(views []usecase.StockOpnameSummaryView) []StockOpnameSummaryResponse {
	out := make([]StockOpnameSummaryResponse, len(views))
	for i, v := range views {
		out[i] = toStockOpnameSummaryResponse(v)
	}
	return out
}

func toStockOpnameDetailResponse(v *usecase.StockOpnameDetailView) StockOpnameDetailResponse {
	items := make([]StockOpnameItemResponse, len(v.Items))
	for i, item := range v.Items {
		items[i] = StockOpnameItemResponse{
			ID:          item.ID,
			MaterialID:  item.MaterialID,
			SKU:         item.SKU,
			VariantName: item.VariantName,
			BaseUoMCode: item.BaseUoMCode,
			SystemQty:   item.SystemQty.StringFixed(4),
			PhysicalQty: item.PhysicalQty.StringFixed(4),
			DiffQty:     item.DiffQty.StringFixed(4),
			Notes:       item.Notes,
		}
	}
	return StockOpnameDetailResponse{
		StockOpnameSummaryResponse: toStockOpnameSummaryResponse(v.StockOpnameSummaryView),
		Items:                      items,
	}
}
