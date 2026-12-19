package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/material/domain"
	uomdomain "github.com/bagusyanuar/flex-be/internal/modules/uom/domain"
	"github.com/bagusyanuar/flex-be/pkg/money"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

// ConversionInput defines input for a material UoM conversion rule.
type ConversionInput struct {
	UoMID             string
	ConversionFactor  string
	SellPrice         *int64
	IsDefaultPurchase bool
	IsDefaultSales    bool
}

// CreateMaterialInput defines input for creating a material SKU variant.
type CreateMaterialInput struct {
	ProductID     string
	SKU           string
	VariantName   string
	BaseUoMID     string
	BaseSellPrice int64
	MinStock      string
	Specs         domain.MaterialSpecs
	Conversions   []ConversionInput
}

// UpdateMaterialInput defines input for updating a material SKU variant.
type UpdateMaterialInput struct {
	SKU           string
	VariantName   string
	BaseUoMID     string
	BaseSellPrice int64
	MinStock      string
	Specs         domain.MaterialSpecs
}

// MaterialConversionDetail enriches a conversion rule with its UoM metadata.
type MaterialConversionDetail struct {
	Conversion *domain.MaterialUoMConversion
	UoM        *uomdomain.UoM
}

// MaterialDetail represents a material SKU enriched with its parent product, base UoM, and conversions.
type MaterialDetail struct {
	Material    *domain.Material
	Product     *domain.Product
	BaseUoM     *uomdomain.UoM
	Conversions []*MaterialConversionDetail
}

// MaterialUsecase handles application business logic for Layer 2 material SKUs and UoM conversions.
type MaterialUsecase struct {
	materialRepo   domain.MaterialRepository
	conversionRepo domain.MaterialConversionRepository
	productRepo    domain.ProductRepository
	uomRepo        uomdomain.UoMRepository
	txChecker      domain.MaterialTransactionChecker
	txManager      trx.Manager
	log            *zap.Logger
}

// NewMaterialUsecase constructs a MaterialUsecase.
func NewMaterialUsecase(
	materialRepo domain.MaterialRepository,
	conversionRepo domain.MaterialConversionRepository,
	productRepo domain.ProductRepository,
	uomRepo uomdomain.UoMRepository,
	txManager trx.Manager,
	log *zap.Logger,
) *MaterialUsecase {
	return &MaterialUsecase{
		materialRepo:   materialRepo,
		conversionRepo: conversionRepo,
		productRepo:    productRepo,
		uomRepo:        uomRepo,
		txManager:      txManager,
		log:            log,
	}
}

// SetTransactionChecker attaches an optional cross-module checker (inventory/purchase/sales).
func (uc *MaterialUsecase) SetTransactionChecker(checker domain.MaterialTransactionChecker) {
	uc.txChecker = checker
}

// List returns paginated material SKUs enriched with parent product, base UoM, and conversions.
func (uc *MaterialUsecase) List(ctx context.Context, filter domain.MaterialFilter, params response.PaginationParams) ([]*MaterialDetail, int64, error) {
	if filter.Status != nil && !filter.Status.IsValid() {
		return nil, 0, domain.ErrInvalidStatus
	}
	if filter.MaterialType != nil && !filter.MaterialType.IsValid() {
		return nil, 0, domain.ErrInvalidMaterialType
	}

	materials, total, err := uc.materialRepo.List(ctx, filter, params)
	if err != nil {
		return nil, 0, err
	}

	details, err := uc.enrichMaterials(ctx, materials)
	if err != nil {
		return nil, 0, err
	}
	return details, total, nil
}

// GetLookup returns paginated active material SKUs with base UoM and conversions for transaction comboboxes.
func (uc *MaterialUsecase) GetLookup(ctx context.Context, filter domain.MaterialLookupFilter, params response.PaginationParams) ([]*MaterialDetail, int64, error) {
	if filter.MaterialType != nil && !filter.MaterialType.IsValid() {
		return nil, 0, domain.ErrInvalidMaterialType
	}

	materials, total, err := uc.materialRepo.GetLookup(ctx, filter, params)
	if err != nil {
		return nil, 0, err
	}

	details, err := uc.enrichMaterials(ctx, materials)
	if err != nil {
		return nil, 0, err
	}
	return details, total, nil
}

// GetByID retrieves an enriched material SKU by ID.
func (uc *MaterialUsecase) GetByID(ctx context.Context, id string) (*MaterialDetail, error) {
	m, err := uc.materialRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	details, err := uc.enrichMaterials(ctx, []*domain.Material{m})
	if err != nil {
		return nil, err
	}
	return details[0], nil
}

// GetByProductID retrieves all enriched material variants for a parent product.
func (uc *MaterialUsecase) GetByProductID(ctx context.Context, productID string) ([]*MaterialDetail, error) {
	materials, err := uc.materialRepo.GetByProductID(ctx, productID)
	if err != nil {
		return nil, err
	}
	return uc.enrichMaterials(ctx, materials)
}

// Create creates a new material SKU variant and its optional UoM conversions.
func (uc *MaterialUsecase) Create(ctx context.Context, input CreateMaterialInput) (*MaterialDetail, error) {
	if _, err := uc.productRepo.GetByID(ctx, strings.TrimSpace(input.ProductID)); err != nil {
		return nil, err
	}

	if err := validateSpecs(input.Specs); err != nil {
		return nil, err
	}

	normalizedSKU := domain.NormalizeCode(input.SKU)
	existing, err := uc.materialRepo.GetBySKU(ctx, normalizedSKU)
	if err != nil && !errors.Is(err, domain.ErrMaterialNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, domain.ErrMaterialSKUAlreadyExists
	}

	baseUoM, err := uc.validateActiveUoM(ctx, input.BaseUoMID)
	if err != nil {
		return nil, err
	}

	minStock, err := parseNonNegativeQty(input.MinStock, baseUoM.AllowDecimal)
	if err != nil {
		return nil, err
	}

	sellPrice := money.IDR(input.BaseSellPrice)
	m := domain.NewMaterial(input.ProductID, normalizedSKU, input.VariantName, baseUoM.ID, sellPrice, minStock, input.Specs)

	conversions, err := uc.buildConversions(ctx, m.ID, baseUoM.ID, input.Conversions)
	if err != nil {
		return nil, err
	}

	err = uc.runInTx(ctx, func(txCtx context.Context) error {
		if err := uc.materialRepo.Create(txCtx, m); err != nil {
			return err
		}
		if len(conversions) > 0 {
			if err := uc.conversionRepo.ReplaceForMaterial(txCtx, m.ID, conversions); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		uc.log.Error("failed to create material", zap.Error(err))
		return nil, err
	}

	uc.log.Info("material created", zap.String("material_id", m.ID), zap.String("sku", m.SKU))
	return uc.GetByID(ctx, m.ID)
}

// Update updates a material SKU variant. Locks base_uom_id once material has stock or transactions.
func (uc *MaterialUsecase) Update(ctx context.Context, id string, input UpdateMaterialInput) (*MaterialDetail, error) {
	m, err := uc.materialRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := validateSpecs(input.Specs); err != nil {
		return nil, err
	}

	normalizedSKU := domain.NormalizeCode(input.SKU)
	if normalizedSKU != m.SKU {
		existing, err := uc.materialRepo.GetBySKU(ctx, normalizedSKU)
		if err != nil && !errors.Is(err, domain.ErrMaterialNotFound) {
			return nil, err
		}
		if existing != nil && existing.ID != m.ID {
			return nil, domain.ErrMaterialSKUAlreadyExists
		}
	}

	baseUoMID := strings.TrimSpace(input.BaseUoMID)
	if baseUoMID != m.BaseUoMID && uc.txChecker != nil {
		hasTx, err := uc.txChecker.HasMaterialTransactions(ctx, m.ID)
		if err != nil {
			return nil, err
		}
		if hasTx {
			return nil, domain.ErrBaseUoMLocked
		}
	}

	baseUoM, err := uc.validateActiveUoM(ctx, baseUoMID)
	if err != nil {
		return nil, err
	}

	minStock, err := parseNonNegativeQty(input.MinStock, baseUoM.AllowDecimal)
	if err != nil {
		return nil, err
	}

	m.SKU = normalizedSKU
	m.VariantName = strings.TrimSpace(input.VariantName)
	m.BaseUoMID = baseUoM.ID
	m.BaseSellPrice = money.IDR(input.BaseSellPrice)
	m.MinStock = minStock
	m.Specs = input.Specs
	m.UpdatedAt = time.Now()

	if err := uc.materialRepo.Update(ctx, m); err != nil {
		uc.log.Error("failed to update material", zap.String("material_id", id), zap.Error(err))
		return nil, err
	}

	uc.log.Info("material updated", zap.String("material_id", m.ID))
	return uc.GetByID(ctx, m.ID)
}

// ReplaceConversions replaces all UoM conversion rules for a material SKU atomically.
func (uc *MaterialUsecase) ReplaceConversions(ctx context.Context, materialID string, inputs []ConversionInput) (*MaterialDetail, error) {
	m, err := uc.materialRepo.GetByID(ctx, materialID)
	if err != nil {
		return nil, err
	}

	conversions, err := uc.buildConversions(ctx, m.ID, m.BaseUoMID, inputs)
	if err != nil {
		return nil, err
	}

	err = uc.runInTx(ctx, func(txCtx context.Context) error {
		return uc.conversionRepo.ReplaceForMaterial(txCtx, m.ID, conversions)
	})
	if err != nil {
		uc.log.Error("failed to replace material conversions", zap.String("material_id", materialID), zap.Error(err))
		return nil, err
	}

	uc.log.Info("material conversions replaced", zap.String("material_id", m.ID), zap.Int("count", len(conversions)))
	return uc.GetByID(ctx, m.ID)
}

// UpdateStatus activates or deactivates a material SKU.
func (uc *MaterialUsecase) UpdateStatus(ctx context.Context, id string, status domain.Status) (*MaterialDetail, error) {
	if !status.IsValid() {
		return nil, domain.ErrInvalidStatus
	}

	m, err := uc.materialRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	m.Status = status
	m.UpdatedAt = time.Now()

	if err := uc.materialRepo.Update(ctx, m); err != nil {
		return nil, err
	}

	uc.log.Info("material status updated", zap.String("material_id", m.ID), zap.String("status", string(m.Status)))
	return uc.GetByID(ctx, m.ID)
}

// Delete soft-deletes a material SKU if it has no stock or transaction history.
func (uc *MaterialUsecase) Delete(ctx context.Context, id string) error {
	if _, err := uc.materialRepo.GetByID(ctx, id); err != nil {
		return err
	}

	if uc.txChecker != nil {
		hasTx, err := uc.txChecker.HasMaterialTransactions(ctx, id)
		if err != nil {
			return err
		}
		if hasTx {
			return domain.ErrMaterialInUse
		}
	}

	if err := uc.materialRepo.Delete(ctx, id); err != nil {
		return err
	}

	uc.log.Info("material deleted", zap.String("material_id", id))
	return nil
}

func (uc *MaterialUsecase) validateActiveUoM(ctx context.Context, uomID string) (*uomdomain.UoM, error) {
	u, err := uc.uomRepo.GetByID(ctx, strings.TrimSpace(uomID))
	if err != nil {
		if errors.Is(err, uomdomain.ErrUoMNotFound) {
			return nil, domain.ErrUoMNotFound
		}
		return nil, err
	}
	if u.Status != uomdomain.StatusActive {
		return nil, domain.ErrUoMInactive
	}
	return u, nil
}

func (uc *MaterialUsecase) buildConversions(ctx context.Context, materialID, baseUoMID string, inputs []ConversionInput) ([]*domain.MaterialUoMConversion, error) {
	if len(inputs) == 0 {
		return []*domain.MaterialUoMConversion{}, nil
	}

	seenUoM := make(map[string]bool, len(inputs))
	uomIDs := make([]string, 0, len(inputs))
	defaultPurchaseCount := 0
	defaultSalesCount := 0

	for _, in := range inputs {
		uid := strings.TrimSpace(in.UoMID)
		if uid == baseUoMID {
			return nil, domain.ErrConversionSameAsBaseUoM
		}
		if seenUoM[uid] {
			return nil, domain.ErrDuplicateConversionUoM
		}
		seenUoM[uid] = true
		uomIDs = append(uomIDs, uid)

		if in.IsDefaultPurchase {
			defaultPurchaseCount++
			if defaultPurchaseCount > 1 {
				return nil, domain.ErrMultipleDefaultPurchase
			}
		}
		if in.IsDefaultSales {
			defaultSalesCount++
			if defaultSalesCount > 1 {
				return nil, domain.ErrMultipleDefaultSales
			}
		}
	}

	uoms, err := uc.uomRepo.GetByIDs(ctx, uomIDs)
	if err != nil {
		return nil, err
	}
	uomMap := make(map[string]*uomdomain.UoM, len(uoms))
	for _, u := range uoms {
		uomMap[u.ID] = u
	}

	conversions := make([]*domain.MaterialUoMConversion, 0, len(inputs))
	for _, in := range inputs {
		uid := strings.TrimSpace(in.UoMID)
		u, ok := uomMap[uid]
		if !ok {
			return nil, domain.ErrUoMNotFound
		}
		if u.Status != uomdomain.StatusActive {
			return nil, domain.ErrUoMInactive
		}

		factor, err := decimal.NewFromString(strings.TrimSpace(in.ConversionFactor))
		if err != nil || !factor.GreaterThan(decimal.Zero) {
			return nil, domain.ErrInvalidConversionFactor
		}
		if !u.AllowDecimal && !factor.IsInteger() {
			return nil, domain.ErrDecimalNotAllowed
		}

		var sellPrice *money.Money
		if in.SellPrice != nil {
			p := money.IDR(*in.SellPrice)
			sellPrice = &p
		}

		conversions = append(conversions, domain.NewMaterialUoMConversion(
			materialID,
			uid,
			factor,
			sellPrice,
			in.IsDefaultPurchase,
			in.IsDefaultSales,
		))
	}

	return conversions, nil
}

func (uc *MaterialUsecase) enrichMaterials(ctx context.Context, materials []*domain.Material) ([]*MaterialDetail, error) {
	if len(materials) == 0 {
		return []*MaterialDetail{}, nil
	}

	matIDs := make([]string, len(materials))
	prodIDs := make([]string, 0, len(materials))
	prodSeen := make(map[string]bool)
	uomIDs := make([]string, 0, len(materials))
	uomSeen := make(map[string]bool)

	for i, m := range materials {
		matIDs[i] = m.ID
		if !prodSeen[m.ProductID] {
			prodSeen[m.ProductID] = true
			prodIDs = append(prodIDs, m.ProductID)
		}
		if !uomSeen[m.BaseUoMID] {
			uomSeen[m.BaseUoMID] = true
			uomIDs = append(uomIDs, m.BaseUoMID)
		}
	}

	conversions, err := uc.conversionRepo.GetByMaterialIDs(ctx, matIDs)
	if err != nil {
		return nil, err
	}
	for _, c := range conversions {
		if !uomSeen[c.UoMID] {
			uomSeen[c.UoMID] = true
			uomIDs = append(uomIDs, c.UoMID)
		}
	}

	products, err := uc.productRepo.GetByIDs(ctx, prodIDs)
	if err != nil {
		return nil, err
	}
	prodMap := make(map[string]*domain.Product, len(products))
	for _, p := range products {
		prodMap[p.ID] = p
	}

	uoms, err := uc.uomRepo.GetByIDs(ctx, uomIDs)
	if err != nil {
		return nil, err
	}
	uomMap := make(map[string]*uomdomain.UoM, len(uoms))
	for _, u := range uoms {
		uomMap[u.ID] = u
	}

	convByMat := make(map[string][]*MaterialConversionDetail, len(materials))
	for _, c := range conversions {
		convByMat[c.MaterialID] = append(convByMat[c.MaterialID], &MaterialConversionDetail{
			Conversion: c,
			UoM:        uomMap[c.UoMID],
		})
	}

	details := make([]*MaterialDetail, len(materials))
	for i, m := range materials {
		convs := convByMat[m.ID]
		if convs == nil {
			convs = []*MaterialConversionDetail{}
		}
		details[i] = &MaterialDetail{
			Material:    m,
			Product:     prodMap[m.ProductID],
			BaseUoM:     uomMap[m.BaseUoMID],
			Conversions: convs,
		}
	}
	return details, nil
}

func parseNonNegativeQty(raw string, allowDecimal bool) (decimal.Decimal, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return decimal.Zero, nil
	}
	val, err := decimal.NewFromString(trimmed)
	if err != nil || val.IsNegative() {
		return decimal.Zero, domain.ErrInvalidSpecValue
	}
	if !allowDecimal && !val.IsInteger() {
		return decimal.Zero, domain.ErrDecimalNotAllowed
	}
	return val, nil
}

func validateSpecs(s domain.MaterialSpecs) error {
	for _, d := range []*decimal.Decimal{s.WidthCM, s.LengthM, s.HeightCM, s.ThicknessMM} {
		if d != nil && !d.GreaterThan(decimal.Zero) {
			return domain.ErrInvalidSpecValue
		}
	}
	for _, n := range []*int{s.GSM, s.VolumeML, s.WeightGR} {
		if n != nil && *n <= 0 {
			return domain.ErrInvalidSpecValue
		}
	}
	return nil
}

func (uc *MaterialUsecase) runInTx(ctx context.Context, fn func(txCtx context.Context) error) error {
	if uc.txManager == nil {
		return fn(ctx)
	}
	return uc.txManager.Execute(ctx, fn)
}
