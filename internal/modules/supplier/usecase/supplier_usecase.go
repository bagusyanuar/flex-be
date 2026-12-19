package usecase

import (
	"context"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/supplier/domain"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// CreateSupplierInput defines input data for creating a supplier.
type CreateSupplierInput struct {
	Name    string
	Phone   *string
	Address *string
}

// UpdateSupplierInput defines input data for updating a supplier.
type UpdateSupplierInput struct {
	Name    string
	Phone   *string
	Address *string
}

// SupplierUsecase handles application business logic for suppliers.
type SupplierUsecase struct {
	repo         domain.SupplierRepository
	usageChecker domain.SupplierUsageChecker
	log          *zap.Logger
}

// NewSupplierUsecase constructs a SupplierUsecase.
func NewSupplierUsecase(repo domain.SupplierRepository, log *zap.Logger) *SupplierUsecase {
	return &SupplierUsecase{
		repo: repo,
		log:  log,
	}
}

// SetUsageChecker attaches an optional cross-module usage checker (e.g., from purchase module).
func (uc *SupplierUsecase) SetUsageChecker(checker domain.SupplierUsageChecker) {
	uc.usageChecker = checker
}

// List returns paginated suppliers matching the filter.
func (uc *SupplierUsecase) List(ctx context.Context, filter domain.SupplierFilter, params response.PaginationParams) ([]*domain.Supplier, int64, error) {
	if filter.Status != nil && !filter.Status.IsValid() {
		return nil, 0, domain.ErrInvalidSupplierStatus
	}
	return uc.repo.List(ctx, filter, params)
}

// GetLookup returns paginated active suppliers for UI comboboxes.
func (uc *SupplierUsecase) GetLookup(ctx context.Context, filter domain.SupplierLookupFilter, params response.PaginationParams) ([]*domain.SupplierLookup, int64, error) {
	return uc.repo.GetLookup(ctx, filter, params)
}

// GetByID retrieves a supplier by ID.
func (uc *SupplierUsecase) GetByID(ctx context.Context, id string) (*domain.Supplier, error) {
	return uc.repo.GetByID(ctx, id)
}

// Create creates a new supplier.
func (uc *SupplierUsecase) Create(ctx context.Context, input CreateSupplierInput) (*domain.Supplier, error) {
	s := domain.NewSupplier(input.Name, input.Phone, input.Address)
	if err := uc.repo.Create(ctx, s); err != nil {
		uc.log.Error("failed to create supplier", zap.Error(err))
		return nil, err
	}

	uc.log.Info("supplier created", zap.String("supplier_id", s.ID))
	return s, nil
}

// Update updates a supplier's name, phone, and address.
func (uc *SupplierUsecase) Update(ctx context.Context, id string, input UpdateSupplierInput) (*domain.Supplier, error) {
	s, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	s.Name = strings.TrimSpace(input.Name)
	s.Phone = trimOptional(input.Phone)
	s.Address = trimOptional(input.Address)
	s.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, s); err != nil {
		uc.log.Error("failed to update supplier", zap.String("supplier_id", id), zap.Error(err))
		return nil, err
	}

	uc.log.Info("supplier updated", zap.String("supplier_id", s.ID))
	return s, nil
}

// UpdateStatus activates or deactivates a supplier.
func (uc *SupplierUsecase) UpdateStatus(ctx context.Context, id string, status domain.Status) (*domain.Supplier, error) {
	if !status.IsValid() {
		return nil, domain.ErrInvalidSupplierStatus
	}

	s, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	s.Status = status
	s.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, s); err != nil {
		uc.log.Error("failed to update supplier status", zap.String("supplier_id", id), zap.Error(err))
		return nil, err
	}

	uc.log.Info("supplier status updated", zap.String("supplier_id", s.ID), zap.String("status", string(s.Status)))
	return s, nil
}

// Delete soft-deletes a supplier if it is not referenced by purchase records.
func (uc *SupplierUsecase) Delete(ctx context.Context, id string) error {
	if _, err := uc.repo.GetByID(ctx, id); err != nil {
		return err
	}

	if uc.usageChecker != nil {
		inUse, err := uc.usageChecker.IsSupplierInUse(ctx, id)
		if err != nil {
			uc.log.Error("failed to check supplier usage", zap.String("supplier_id", id), zap.Error(err))
			return err
		}
		if inUse {
			return domain.ErrSupplierInUse
		}
	}

	if err := uc.repo.Delete(ctx, id); err != nil {
		uc.log.Error("failed to delete supplier", zap.String("supplier_id", id), zap.Error(err))
		return err
	}

	uc.log.Info("supplier deleted", zap.String("supplier_id", id))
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
