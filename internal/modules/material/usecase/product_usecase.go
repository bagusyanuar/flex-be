package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/material/domain"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

// CreateProductInput defines input data for creating a parent product (with optional initial variants).
type CreateProductInput struct {
	Code         *string
	Name         string
	CategoryID   string
	BrandID      *string
	MaterialType domain.MaterialType
	Description  *string
	Variants     []CreateMaterialVariantInput
}

// CreateMaterialVariantInput defines variant input nested under CreateProductInput.
type CreateMaterialVariantInput struct {
	SKU           string
	VariantName   string
	BaseUoMID     string
	BaseSellPrice int64
	MinStock      string
	Specs         domain.MaterialSpecs
	Conversions   []ConversionInput
}

// UpdateProductInput defines input data for updating a parent product.
type UpdateProductInput struct {
	Code         *string
	Name         string
	CategoryID   string
	BrandID      *string
	MaterialType domain.MaterialType
	Description  *string
}

// ProductDetail represents a product enriched with its category, brand, and material variants.
type ProductDetail struct {
	Product  *domain.Product
	Category *domain.Category
	Brand    *domain.Brand
	Variants []*MaterialDetail
}

// ProductUsecase handles application business logic for Layer 1 parent products.
type ProductUsecase struct {
	productRepo  domain.ProductRepository
	categoryRepo domain.CategoryRepository
	brandRepo    domain.BrandRepository
	materialRepo domain.MaterialRepository
	materialUC   *MaterialUsecase
	txManager    trx.Manager
	log          *zap.Logger
}

// NewProductUsecase constructs a ProductUsecase.
func NewProductUsecase(
	productRepo domain.ProductRepository,
	categoryRepo domain.CategoryRepository,
	brandRepo domain.BrandRepository,
	materialRepo domain.MaterialRepository,
	materialUC *MaterialUsecase,
	txManager trx.Manager,
	log *zap.Logger,
) *ProductUsecase {
	return &ProductUsecase{
		productRepo:  productRepo,
		categoryRepo: categoryRepo,
		brandRepo:    brandRepo,
		materialRepo: materialRepo,
		materialUC:   materialUC,
		txManager:    txManager,
		log:          log,
	}
}

// List returns paginated parent products enriched with category and brand summaries.
func (uc *ProductUsecase) List(ctx context.Context, filter domain.ProductFilter, params response.PaginationParams) ([]*ProductDetail, int64, error) {
	if filter.Status != nil && !filter.Status.IsValid() {
		return nil, 0, domain.ErrInvalidStatus
	}
	if filter.MaterialType != nil && !filter.MaterialType.IsValid() {
		return nil, 0, domain.ErrInvalidMaterialType
	}

	products, total, err := uc.productRepo.List(ctx, filter, params)
	if err != nil {
		return nil, 0, err
	}

	catMap, brandMap, err := uc.fetchProductRelations(ctx, products)
	if err != nil {
		return nil, 0, err
	}

	details := make([]*ProductDetail, len(products))
	for i, p := range products {
		var brand *domain.Brand
		if p.BrandID != nil {
			brand = brandMap[*p.BrandID]
		}
		details[i] = &ProductDetail{
			Product:  p,
			Category: catMap[p.CategoryID],
			Brand:    brand,
		}
	}
	return details, total, nil
}

// GetLookup returns paginated active parent products for UI dropdowns.
func (uc *ProductUsecase) GetLookup(ctx context.Context, filter domain.ProductLookupFilter, params response.PaginationParams) ([]*domain.ProductLookup, int64, error) {
	if filter.MaterialType != nil && !filter.MaterialType.IsValid() {
		return nil, 0, domain.ErrInvalidMaterialType
	}
	return uc.productRepo.GetLookup(ctx, filter, params)
}

// GetByID retrieves a parent product along with its category, brand, and material variants.
func (uc *ProductUsecase) GetByID(ctx context.Context, id string) (*ProductDetail, error) {
	p, err := uc.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	cat, err := uc.categoryRepo.GetByID(ctx, p.CategoryID)
	if err != nil && !errors.Is(err, domain.ErrCategoryNotFound) {
		return nil, err
	}

	var brand *domain.Brand
	if p.BrandID != nil {
		b, bErr := uc.brandRepo.GetByID(ctx, *p.BrandID)
		if bErr != nil && !errors.Is(bErr, domain.ErrBrandNotFound) {
			return nil, bErr
		}
		brand = b
	}

	variants, err := uc.materialUC.GetByProductID(ctx, p.ID)
	if err != nil {
		return nil, err
	}

	return &ProductDetail{
		Product:  p,
		Category: cat,
		Brand:    brand,
		Variants: variants,
	}, nil
}

// Create creates a parent product and optionally 1+ initial material variants atomically.
func (uc *ProductUsecase) Create(ctx context.Context, input CreateProductInput) (*ProductDetail, error) {
	if !input.MaterialType.IsValid() {
		return nil, domain.ErrInvalidMaterialType
	}

	if err := uc.validateCategoryAndBrand(ctx, input.CategoryID, input.BrandID); err != nil {
		return nil, err
	}

	if code := trimOptionalStr(input.Code); code != nil {
		normCode := domain.NormalizeCode(*code)
		existing, err := uc.productRepo.GetByCode(ctx, normCode)
		if err != nil && !errors.Is(err, domain.ErrProductNotFound) {
			return nil, err
		}
		if existing != nil {
			return nil, domain.ErrProductCodeAlreadyExists
		}
	}

	p := domain.NewProduct(input.Code, input.Name, input.CategoryID, input.BrandID, input.MaterialType, input.Description)

	err := uc.runInTx(ctx, func(txCtx context.Context) error {
		if err := uc.productRepo.Create(txCtx, p); err != nil {
			return err
		}

		for _, v := range input.Variants {
			if _, err := uc.materialUC.Create(txCtx, CreateMaterialInput{
				ProductID:     p.ID,
				SKU:           v.SKU,
				VariantName:   v.VariantName,
				BaseUoMID:     v.BaseUoMID,
				BaseSellPrice: v.BaseSellPrice,
				MinStock:      v.MinStock,
				Specs:         v.Specs,
				Conversions:   v.Conversions,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		uc.log.Error("failed to create product", zap.Error(err))
		return nil, err
	}

	uc.log.Info("product created", zap.String("product_id", p.ID), zap.Int("variants_count", len(input.Variants)))
	return uc.GetByID(ctx, p.ID)
}

// Update updates a parent product's metadata.
func (uc *ProductUsecase) Update(ctx context.Context, id string, input UpdateProductInput) (*ProductDetail, error) {
	if !input.MaterialType.IsValid() {
		return nil, domain.ErrInvalidMaterialType
	}

	p, err := uc.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := uc.validateCategoryAndBrand(ctx, input.CategoryID, input.BrandID); err != nil {
		return nil, err
	}

	var normCode *string
	if trimmed := trimOptionalStr(input.Code); trimmed != nil {
		c := domain.NormalizeCode(*trimmed)
		normCode = &c
		if p.Code == nil || *p.Code != c {
			existing, err := uc.productRepo.GetByCode(ctx, c)
			if err != nil && !errors.Is(err, domain.ErrProductNotFound) {
				return nil, err
			}
			if existing != nil && existing.ID != p.ID {
				return nil, domain.ErrProductCodeAlreadyExists
			}
		}
	}

	if input.MaterialType != p.MaterialType && uc.materialUC.txChecker != nil {
		variants, err := uc.materialRepo.GetByProductID(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		for _, v := range variants {
			hasTx, err := uc.materialUC.txChecker.HasMaterialTransactions(ctx, v.ID)
			if err != nil {
				return nil, err
			}
			if hasTx {
				return nil, domain.ErrProductTypeLocked
			}
		}
	}

	p.Code = normCode
	p.Name = strings.TrimSpace(input.Name)
	p.CategoryID = strings.TrimSpace(input.CategoryID)
	p.BrandID = trimOptionalStr(input.BrandID)
	p.MaterialType = input.MaterialType
	p.Description = trimOptionalStr(input.Description)
	p.UpdatedAt = time.Now()

	if err := uc.productRepo.Update(ctx, p); err != nil {
		uc.log.Error("failed to update product", zap.String("product_id", id), zap.Error(err))
		return nil, err
	}

	uc.log.Info("product updated", zap.String("product_id", p.ID))
	return uc.GetByID(ctx, p.ID)
}

// UpdateStatus activates or deactivates a parent product.
func (uc *ProductUsecase) UpdateStatus(ctx context.Context, id string, status domain.Status) (*ProductDetail, error) {
	if !status.IsValid() {
		return nil, domain.ErrInvalidStatus
	}

	p, err := uc.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	p.Status = status
	p.UpdatedAt = time.Now()

	if err := uc.productRepo.Update(ctx, p); err != nil {
		return nil, err
	}

	uc.log.Info("product status updated", zap.String("product_id", p.ID), zap.String("status", string(p.Status)))
	return uc.GetByID(ctx, p.ID)
}

// Delete soft-deletes a parent product if it has no active material variants.
func (uc *ProductUsecase) Delete(ctx context.Context, id string) error {
	if _, err := uc.productRepo.GetByID(ctx, id); err != nil {
		return err
	}

	hasVariants, err := uc.materialRepo.HasByProductID(ctx, id)
	if err != nil {
		return err
	}
	if hasVariants {
		return domain.ErrProductInUse
	}

	if err := uc.productRepo.Delete(ctx, id); err != nil {
		return err
	}

	uc.log.Info("product deleted", zap.String("product_id", id))
	return nil
}

func (uc *ProductUsecase) validateCategoryAndBrand(ctx context.Context, categoryID string, brandID *string) error {
	if _, err := uc.categoryRepo.GetByID(ctx, strings.TrimSpace(categoryID)); err != nil {
		return err
	}
	if bid := trimOptionalStr(brandID); bid != nil {
		if _, err := uc.brandRepo.GetByID(ctx, *bid); err != nil {
			return err
		}
	}
	return nil
}

func (uc *ProductUsecase) fetchProductRelations(ctx context.Context, products []*domain.Product) (map[string]*domain.Category, map[string]*domain.Brand, error) {
	catIDs := make([]string, 0, len(products))
	brandIDs := make([]string, 0, len(products))
	catSeen := make(map[string]bool)
	brandSeen := make(map[string]bool)

	for _, p := range products {
		if !catSeen[p.CategoryID] {
			catSeen[p.CategoryID] = true
			catIDs = append(catIDs, p.CategoryID)
		}
		if p.BrandID != nil && !brandSeen[*p.BrandID] {
			brandSeen[*p.BrandID] = true
			brandIDs = append(brandIDs, *p.BrandID)
		}
	}

	cats, err := uc.categoryRepo.GetByIDs(ctx, catIDs)
	if err != nil {
		return nil, nil, err
	}
	catMap := make(map[string]*domain.Category, len(cats))
	for _, c := range cats {
		catMap[c.ID] = c
	}

	brands, err := uc.brandRepo.GetByIDs(ctx, brandIDs)
	if err != nil {
		return nil, nil, err
	}
	brandMap := make(map[string]*domain.Brand, len(brands))
	for _, b := range brands {
		brandMap[b.ID] = b
	}

	return catMap, brandMap, nil
}

func (uc *ProductUsecase) runInTx(ctx context.Context, fn func(txCtx context.Context) error) error {
	if uc.txManager == nil {
		return fn(ctx)
	}
	return uc.txManager.Execute(ctx, fn)
}
