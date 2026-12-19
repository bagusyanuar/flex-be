package delivery

import (
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/bagusyanuar/flex-be/internal/modules/material/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/material/usecase"
)

// MaterialSpecsDTO represents explicit technical specifications in request/response JSON.
type MaterialSpecsDTO struct {
	WidthCM       *string `json:"width_cm,omitempty"`
	LengthM       *string `json:"length_m,omitempty"`
	HeightCM      *string `json:"height_cm,omitempty"`
	ThicknessMM   *string `json:"thickness_mm,omitempty"`
	GSM           *int    `json:"gsm,omitempty"`
	Finish        *string `json:"finish,omitempty"`
	VolumeML      *int    `json:"volume_ml,omitempty"`
	WeightGR      *int    `json:"weight_gr,omitempty"`
	Color         *string `json:"color,omitempty"`
	InkType       *string `json:"ink_type,omitempty"`
	PrintheadType *string `json:"printhead_type,omitempty"`
}

func (s MaterialSpecsDTO) toDomain() (domain.MaterialSpecs, error) {
	w, err := parseOptionalDecimal(s.WidthCM)
	if err != nil {
		return domain.MaterialSpecs{}, err
	}
	l, err := parseOptionalDecimal(s.LengthM)
	if err != nil {
		return domain.MaterialSpecs{}, err
	}
	h, err := parseOptionalDecimal(s.HeightCM)
	if err != nil {
		return domain.MaterialSpecs{}, err
	}
	t, err := parseOptionalDecimal(s.ThicknessMM)
	if err != nil {
		return domain.MaterialSpecs{}, err
	}

	return domain.MaterialSpecs{
		WidthCM:       w,
		LengthM:       l,
		HeightCM:      h,
		ThicknessMM:   t,
		GSM:           s.GSM,
		Finish:        s.Finish,
		VolumeML:      s.VolumeML,
		WeightGR:      s.WeightGR,
		Color:         s.Color,
		InkType:       s.InkType,
		PrintheadType: s.PrintheadType,
	}, nil
}

func toSpecsDTO(s domain.MaterialSpecs) MaterialSpecsDTO {
	return MaterialSpecsDTO{
		WidthCM:       formatOptionalDecimal(s.WidthCM),
		LengthM:       formatOptionalDecimal(s.LengthM),
		HeightCM:      formatOptionalDecimal(s.HeightCM),
		ThicknessMM:   formatOptionalDecimal(s.ThicknessMM),
		GSM:           s.GSM,
		Finish:        s.Finish,
		VolumeML:      s.VolumeML,
		WeightGR:      s.WeightGR,
		Color:         s.Color,
		InkType:       s.InkType,
		PrintheadType: s.PrintheadType,
	}
}

// ConversionItemDTO defines input for a single UoM conversion rule.
type ConversionItemDTO struct {
	UoMID             string `json:"uom_id" validate:"required,uuid4"`
	ConversionFactor  string `json:"conversion_factor" validate:"required"`
	SellPrice         *int64 `json:"sell_price" validate:"omitempty,gte=0"`
	IsDefaultPurchase bool   `json:"is_default_purchase"`
	IsDefaultSales    bool   `json:"is_default_sales"`
}

// CreateMaterialRequest defines the payload for creating a material SKU variant.
type CreateMaterialRequest struct {
	ProductID     string              `json:"product_id" validate:"required,uuid4"`
	SKU           string              `json:"sku" validate:"required,min=1,max=80"`
	VariantName   string              `json:"variant_name" validate:"required,min=1,max=200"`
	BaseUoMID     string              `json:"base_uom_id" validate:"required,uuid4"`
	BaseSellPrice int64               `json:"base_sell_price" validate:"gte=0"`
	MinStock      string              `json:"min_stock" validate:"omitempty"`
	Specs         MaterialSpecsDTO    `json:"specs"`
	Conversions   []ConversionItemDTO `json:"conversions" validate:"omitempty,dive"`
}

// UpdateMaterialRequest defines the payload for updating a material SKU variant.
type UpdateMaterialRequest struct {
	SKU           string           `json:"sku" validate:"required,min=1,max=80"`
	VariantName   string           `json:"variant_name" validate:"required,min=1,max=200"`
	BaseUoMID     string           `json:"base_uom_id" validate:"required,uuid4"`
	BaseSellPrice int64            `json:"base_sell_price" validate:"gte=0"`
	MinStock      string           `json:"min_stock" validate:"omitempty"`
	Specs         MaterialSpecsDTO `json:"specs"`
}

// ReplaceConversionsRequest defines the payload for replacing a material's UoM conversions.
type ReplaceConversionsRequest struct {
	Conversions []ConversionItemDTO `json:"conversions" validate:"dive"`
}

// UpdateMaterialStatusRequest defines the payload for toggling material status.
type UpdateMaterialStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=ACTIVE INACTIVE"`
}

// UoMSummaryResponse represents minimal UoM metadata inside material responses.
type UoMSummaryResponse struct {
	ID           string `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	AllowDecimal bool   `json:"allow_decimal"`
}

// MaterialConversionResponse represents a single UoM conversion in API responses.
type MaterialConversionResponse struct {
	ID                string              `json:"id"`
	UoMID             string              `json:"uom_id"`
	UoM               *UoMSummaryResponse `json:"uom,omitempty"`
	ConversionFactor  string              `json:"conversion_factor"`
	SellPrice         *int64              `json:"sell_price,omitempty"`
	IsDefaultPurchase bool                `json:"is_default_purchase"`
	IsDefaultSales    bool                `json:"is_default_sales"`
}

// MaterialResponse represents the standard material SKU variant API response.
type MaterialResponse struct {
	ID            string                       `json:"id"`
	ProductID     string                       `json:"product_id"`
	ProductName   string                       `json:"product_name,omitempty"`
	MaterialType  string                       `json:"material_type,omitempty"`
	SKU           string                       `json:"sku"`
	VariantName   string                       `json:"variant_name"`
	BaseUoMID     string                       `json:"base_uom_id"`
	BaseUoM       *UoMSummaryResponse          `json:"base_uom,omitempty"`
	BaseSellPrice int64                        `json:"base_sell_price"`
	Currency      string                       `json:"currency"`
	MinStock      string                       `json:"min_stock"`
	Specs         MaterialSpecsDTO             `json:"specs"`
	Conversions   []MaterialConversionResponse `json:"conversions"`
	Status        string                       `json:"status"`
	CreatedAt     time.Time                    `json:"created_at"`
	UpdatedAt     time.Time                    `json:"updated_at"`
}

// MaterialLookupResponse represents a lightweight, safe material SKU projection for transaction comboboxes.
type MaterialLookupResponse struct {
	ID            string                       `json:"id"`
	SKU           string                       `json:"sku"`
	ProductName   string                       `json:"product_name"`
	VariantName   string                       `json:"variant_name"`
	DisplayName   string                       `json:"display_name"`
	MaterialType  string                       `json:"material_type"`
	BaseUoM       *UoMSummaryResponse          `json:"base_uom,omitempty"`
	BaseSellPrice int64                        `json:"base_sell_price"`
	Currency      string                       `json:"currency"`
	Conversions   []MaterialConversionResponse `json:"conversions"`
}

func toConversionInputs(items []ConversionItemDTO) []usecase.ConversionInput {
	res := make([]usecase.ConversionInput, len(items))
	for i, item := range items {
		res[i] = usecase.ConversionInput{
			UoMID:             item.UoMID,
			ConversionFactor:  item.ConversionFactor,
			SellPrice:         item.SellPrice,
			IsDefaultPurchase: item.IsDefaultPurchase,
			IsDefaultSales:    item.IsDefaultSales,
		}
	}
	return res
}

func toMaterialResponse(d *usecase.MaterialDetail) MaterialResponse {
	res := MaterialResponse{
		ID:            d.Material.ID,
		ProductID:     d.Material.ProductID,
		SKU:           d.Material.SKU,
		VariantName:   d.Material.VariantName,
		BaseUoMID:     d.Material.BaseUoMID,
		BaseSellPrice: d.Material.BaseSellPrice.Amount(),
		Currency:      d.Material.BaseSellPrice.Currency(),
		MinStock:      d.Material.MinStock.String(),
		Specs:         toSpecsDTO(d.Material.Specs),
		Conversions:   toConversionResponses(d.Conversions),
		Status:        string(d.Material.Status),
		CreatedAt:     d.Material.CreatedAt,
		UpdatedAt:     d.Material.UpdatedAt,
	}
	if d.Product != nil {
		res.ProductName = d.Product.Name
		res.MaterialType = string(d.Product.MaterialType)
	}
	if d.BaseUoM != nil {
		res.BaseUoM = &UoMSummaryResponse{
			ID:           d.BaseUoM.ID,
			Code:         d.BaseUoM.Code,
			Name:         d.BaseUoM.Name,
			AllowDecimal: d.BaseUoM.AllowDecimal,
		}
	}
	return res
}

func toMaterialResponses(items []*usecase.MaterialDetail) []MaterialResponse {
	res := make([]MaterialResponse, len(items))
	for i, d := range items {
		res[i] = toMaterialResponse(d)
	}
	return res
}

func toMaterialLookupResponses(items []*usecase.MaterialDetail) []MaterialLookupResponse {
	res := make([]MaterialLookupResponse, len(items))
	for i, d := range items {
		var prodName, matType string
		if d.Product != nil {
			prodName = d.Product.Name
			matType = string(d.Product.MaterialType)
		}
		displayName := d.Material.VariantName
		if prodName != "" {
			displayName = prodName + " - " + d.Material.VariantName
		}

		var baseUoM *UoMSummaryResponse
		if d.BaseUoM != nil {
			baseUoM = &UoMSummaryResponse{
				ID:           d.BaseUoM.ID,
				Code:         d.BaseUoM.Code,
				Name:         d.BaseUoM.Name,
				AllowDecimal: d.BaseUoM.AllowDecimal,
			}
		}

		res[i] = MaterialLookupResponse{
			ID:            d.Material.ID,
			SKU:           d.Material.SKU,
			ProductName:   prodName,
			VariantName:   d.Material.VariantName,
			DisplayName:   displayName,
			MaterialType:  matType,
			BaseUoM:       baseUoM,
			BaseSellPrice: d.Material.BaseSellPrice.Amount(),
			Currency:      d.Material.BaseSellPrice.Currency(),
			Conversions:   toConversionResponses(d.Conversions),
		}
	}
	return res
}

func toConversionResponses(items []*usecase.MaterialConversionDetail) []MaterialConversionResponse {
	res := make([]MaterialConversionResponse, len(items))
	for i, item := range items {
		var sp *int64
		if item.Conversion.SellPrice != nil {
			amt := item.Conversion.SellPrice.Amount()
			sp = &amt
		}
		var uomSummary *UoMSummaryResponse
		if item.UoM != nil {
			uomSummary = &UoMSummaryResponse{
				ID:           item.UoM.ID,
				Code:         item.UoM.Code,
				Name:         item.UoM.Name,
				AllowDecimal: item.UoM.AllowDecimal,
			}
		}
		res[i] = MaterialConversionResponse{
			ID:                item.Conversion.ID,
			UoMID:             item.Conversion.UoMID,
			UoM:               uomSummary,
			ConversionFactor:  item.Conversion.ConversionFactor.String(),
			SellPrice:         sp,
			IsDefaultPurchase: item.Conversion.IsDefaultPurchase,
			IsDefaultSales:    item.Conversion.IsDefaultSales,
		}
	}
	return res
}

func parseOptionalDecimal(raw *string) (*decimal.Decimal, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	val, err := decimal.NewFromString(trimmed)
	if err != nil {
		return nil, domain.ErrInvalidSpecValue
	}
	return &val, nil
}

func formatOptionalDecimal(d *decimal.Decimal) *string {
	if d == nil {
		return nil
	}
	s := d.String()
	return &s
}
