package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/uom/domain"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// CreateUoMInput defines input data for creating a UoM.
type CreateUoMInput struct {
	Code         string
	Name         string
	Description  *string
	AllowDecimal bool
}

// UpdateUoMInput defines input data for updating a UoM.
type UpdateUoMInput struct {
	Code         string
	Name         string
	Description  *string
	AllowDecimal bool
}

// UoMUsecase handles application business logic for UoM management.
type UoMUsecase struct {
	repo         domain.UoMRepository
	usageChecker domain.UoMUsageChecker
	log          *zap.Logger
}

// NewUoMUsecase constructs a UoMUsecase.
func NewUoMUsecase(repo domain.UoMRepository, log *zap.Logger) *UoMUsecase {
	return &UoMUsecase{
		repo: repo,
		log:  log,
	}
}

// SetUsageChecker attaches an optional cross-module usage checker (e.g., from material module).
func (uc *UoMUsecase) SetUsageChecker(checker domain.UoMUsageChecker) {
	uc.usageChecker = checker
}

// List returns paginated UoMs matching the filter.
func (uc *UoMUsecase) List(ctx context.Context, filter domain.UoMFilter, params response.PaginationParams) ([]*domain.UoM, int64, error) {
	if filter.Status != nil && !filter.Status.IsValid() {
		return nil, 0, domain.ErrInvalidUoMStatus
	}
	return uc.repo.List(ctx, filter, params)
}

// GetLookup returns paginated active UoMs for UI dropdowns/comboboxes.
func (uc *UoMUsecase) GetLookup(ctx context.Context, filter domain.UoMLookupFilter, params response.PaginationParams) ([]*domain.UoMLookup, int64, error) {
	return uc.repo.GetLookup(ctx, filter, params)
}

// GetByID retrieves a UoM by ID.
func (uc *UoMUsecase) GetByID(ctx context.Context, id string) (*domain.UoM, error) {
	return uc.repo.GetByID(ctx, id)
}

// Create creates a new UoM after enforcing code uniqueness.
func (uc *UoMUsecase) Create(ctx context.Context, input CreateUoMInput) (*domain.UoM, error) {
	normalizedCode := domain.NormalizeCode(input.Code)
	existing, err := uc.repo.GetByCode(ctx, normalizedCode)
	if err != nil && !errors.Is(err, domain.ErrUoMNotFound) {
		uc.log.Error("failed to check uom code uniqueness", zap.Error(err))
		return nil, err
	}
	if existing != nil {
		return nil, domain.ErrUoMCodeAlreadyExists
	}

	desc := trimOptional(input.Description)
	u := domain.NewUoM(normalizedCode, input.Name, desc, input.AllowDecimal)

	if err := uc.repo.Create(ctx, u); err != nil {
		uc.log.Error("failed to create uom", zap.Error(err))
		return nil, err
	}

	uc.log.Info("uom created", zap.String("uom_id", u.ID), zap.String("code", u.Code))
	return u, nil
}

// Update updates a UoM's code, name, description, and allow_decimal flag.
func (uc *UoMUsecase) Update(ctx context.Context, id string, input UpdateUoMInput) (*domain.UoM, error) {
	u, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	normalizedCode := domain.NormalizeCode(input.Code)
	if normalizedCode != u.Code {
		existing, err := uc.repo.GetByCode(ctx, normalizedCode)
		if err != nil && !errors.Is(err, domain.ErrUoMNotFound) {
			uc.log.Error("failed to check uom code uniqueness", zap.Error(err))
			return nil, err
		}
		if existing != nil && existing.ID != u.ID {
			return nil, domain.ErrUoMCodeAlreadyExists
		}
	}

	u.Code = normalizedCode
	u.Name = strings.TrimSpace(input.Name)
	u.Description = trimOptional(input.Description)
	u.AllowDecimal = input.AllowDecimal
	u.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, u); err != nil {
		uc.log.Error("failed to update uom", zap.String("uom_id", id), zap.Error(err))
		return nil, err
	}

	uc.log.Info("uom updated", zap.String("uom_id", u.ID))
	return u, nil
}

// UpdateStatus activates or deactivates a UoM.
func (uc *UoMUsecase) UpdateStatus(ctx context.Context, id string, status domain.Status) (*domain.UoM, error) {
	if !status.IsValid() {
		return nil, domain.ErrInvalidUoMStatus
	}

	u, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	u.Status = status
	u.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, u); err != nil {
		uc.log.Error("failed to update uom status", zap.String("uom_id", id), zap.Error(err))
		return nil, err
	}

	uc.log.Info("uom status updated", zap.String("uom_id", u.ID), zap.String("status", string(u.Status)))
	return u, nil
}

// Delete soft-deletes a UoM if it is not currently in use by active materials.
func (uc *UoMUsecase) Delete(ctx context.Context, id string) error {
	if _, err := uc.repo.GetByID(ctx, id); err != nil {
		return err
	}

	if uc.usageChecker != nil {
		inUse, err := uc.usageChecker.IsUoMInUse(ctx, id)
		if err != nil {
			uc.log.Error("failed to check uom usage", zap.String("uom_id", id), zap.Error(err))
			return err
		}
		if inUse {
			return domain.ErrUoMInUse
		}
	}

	if err := uc.repo.Delete(ctx, id); err != nil {
		uc.log.Error("failed to delete uom", zap.String("uom_id", id), zap.Error(err))
		return err
	}

	uc.log.Info("uom deleted", zap.String("uom_id", id))
	return nil
}

func trimOptional(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
