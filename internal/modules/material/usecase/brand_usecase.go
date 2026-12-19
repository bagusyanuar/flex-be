package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/material/domain"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// CreateBrandInput defines input data for creating a brand.
type CreateBrandInput struct {
	Code        string
	Name        string
	Description *string
}

// UpdateBrandInput defines input data for updating a brand.
type UpdateBrandInput struct {
	Code        string
	Name        string
	Description *string
}

// BrandUsecase handles application business logic for material brands.
type BrandUsecase struct {
	repo         domain.BrandRepository
	usageChecker domain.BrandUsageChecker
	log          *zap.Logger
}

// NewBrandUsecase constructs a BrandUsecase.
func NewBrandUsecase(repo domain.BrandRepository, log *zap.Logger) *BrandUsecase {
	return &BrandUsecase{
		repo: repo,
		log:  log,
	}
}

// SetUsageChecker attaches an optional usage checker (e.g., from product repository).
func (uc *BrandUsecase) SetUsageChecker(checker domain.BrandUsageChecker) {
	uc.usageChecker = checker
}

// List returns paginated brands matching the filter.
func (uc *BrandUsecase) List(ctx context.Context, filter domain.BrandFilter, params response.PaginationParams) ([]*domain.Brand, int64, error) {
	if filter.Status != nil && !filter.Status.IsValid() {
		return nil, 0, domain.ErrInvalidStatus
	}
	return uc.repo.List(ctx, filter, params)
}

// GetLookup returns paginated active brands for UI dropdowns/comboboxes.
func (uc *BrandUsecase) GetLookup(ctx context.Context, filter domain.BrandLookupFilter, params response.PaginationParams) ([]*domain.BrandLookup, int64, error) {
	return uc.repo.GetLookup(ctx, filter, params)
}

// GetByID retrieves a brand by ID.
func (uc *BrandUsecase) GetByID(ctx context.Context, id string) (*domain.Brand, error) {
	return uc.repo.GetByID(ctx, id)
}

// Create creates a new brand after enforcing code uniqueness.
func (uc *BrandUsecase) Create(ctx context.Context, input CreateBrandInput) (*domain.Brand, error) {
	normalizedCode := domain.NormalizeCode(input.Code)
	existing, err := uc.repo.GetByCode(ctx, normalizedCode)
	if err != nil && !errors.Is(err, domain.ErrBrandNotFound) {
		uc.log.Error("failed to check brand code uniqueness", zap.Error(err))
		return nil, err
	}
	if existing != nil {
		return nil, domain.ErrBrandCodeAlreadyExists
	}

	b := domain.NewBrand(normalizedCode, input.Name, input.Description)
	if err := uc.repo.Create(ctx, b); err != nil {
		uc.log.Error("failed to create brand", zap.Error(err))
		return nil, err
	}

	uc.log.Info("brand created", zap.String("brand_id", b.ID), zap.String("code", b.Code))
	return b, nil
}

// Update updates a brand's code, name, and description.
func (uc *BrandUsecase) Update(ctx context.Context, id string, input UpdateBrandInput) (*domain.Brand, error) {
	b, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	normalizedCode := domain.NormalizeCode(input.Code)
	if normalizedCode != b.Code {
		existing, err := uc.repo.GetByCode(ctx, normalizedCode)
		if err != nil && !errors.Is(err, domain.ErrBrandNotFound) {
			uc.log.Error("failed to check brand code uniqueness", zap.Error(err))
			return nil, err
		}
		if existing != nil && existing.ID != b.ID {
			return nil, domain.ErrBrandCodeAlreadyExists
		}
	}

	b.Code = normalizedCode
	b.Name = strings.TrimSpace(input.Name)
	b.Description = trimOptionalStr(input.Description)
	b.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, b); err != nil {
		uc.log.Error("failed to update brand", zap.String("brand_id", id), zap.Error(err))
		return nil, err
	}

	uc.log.Info("brand updated", zap.String("brand_id", b.ID))
	return b, nil
}

// UpdateStatus activates or deactivates a brand.
func (uc *BrandUsecase) UpdateStatus(ctx context.Context, id string, status domain.Status) (*domain.Brand, error) {
	if !status.IsValid() {
		return nil, domain.ErrInvalidStatus
	}

	b, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	b.Status = status
	b.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, b); err != nil {
		uc.log.Error("failed to update brand status", zap.String("brand_id", id), zap.Error(err))
		return nil, err
	}

	uc.log.Info("brand status updated", zap.String("brand_id", b.ID), zap.String("status", string(b.Status)))
	return b, nil
}

// Delete soft-deletes a brand if it is not currently in use by active products.
func (uc *BrandUsecase) Delete(ctx context.Context, id string) error {
	if _, err := uc.repo.GetByID(ctx, id); err != nil {
		return err
	}

	if uc.usageChecker != nil {
		inUse, err := uc.usageChecker.IsBrandInUse(ctx, id)
		if err != nil {
			uc.log.Error("failed to check brand usage", zap.String("brand_id", id), zap.Error(err))
			return err
		}
		if inUse {
			return domain.ErrBrandInUse
		}
	}

	if err := uc.repo.Delete(ctx, id); err != nil {
		uc.log.Error("failed to delete brand", zap.String("brand_id", id), zap.Error(err))
		return err
	}

	uc.log.Info("brand deleted", zap.String("brand_id", id))
	return nil
}
