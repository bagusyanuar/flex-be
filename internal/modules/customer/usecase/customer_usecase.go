package usecase

import (
	"context"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/customer/domain"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

// CreateCustomerInput defines input data for creating a customer.
type CreateCustomerInput struct {
	Name    string
	Phone   *string
	Address *string
}

// UpdateCustomerInput defines input data for updating a customer.
type UpdateCustomerInput struct {
	Name    string
	Phone   *string
	Address *string
}

// CustomerUsecase handles application business logic for B2B customers.
type CustomerUsecase struct {
	repo         domain.CustomerRepository
	usageChecker domain.CustomerUsageChecker
	log          *zap.Logger
}

// NewCustomerUsecase constructs a CustomerUsecase.
func NewCustomerUsecase(repo domain.CustomerRepository, log *zap.Logger) *CustomerUsecase {
	return &CustomerUsecase{
		repo: repo,
		log:  log,
	}
}

// SetUsageChecker attaches an optional cross-module usage checker (e.g., from sales module).
func (uc *CustomerUsecase) SetUsageChecker(checker domain.CustomerUsageChecker) {
	uc.usageChecker = checker
}

// List returns paginated customers matching the filter.
func (uc *CustomerUsecase) List(ctx context.Context, filter domain.CustomerFilter, params response.PaginationParams) ([]*domain.Customer, int64, error) {
	if filter.Status != nil && !filter.Status.IsValid() {
		return nil, 0, domain.ErrInvalidCustomerStatus
	}
	return uc.repo.List(ctx, filter, params)
}

// GetLookup returns paginated active customers for UI comboboxes.
func (uc *CustomerUsecase) GetLookup(ctx context.Context, filter domain.CustomerLookupFilter, params response.PaginationParams) ([]*domain.CustomerLookup, int64, error) {
	return uc.repo.GetLookup(ctx, filter, params)
}

// GetByID retrieves a customer by ID.
func (uc *CustomerUsecase) GetByID(ctx context.Context, id string) (*domain.Customer, error) {
	return uc.repo.GetByID(ctx, id)
}

// Create creates a new customer.
func (uc *CustomerUsecase) Create(ctx context.Context, input CreateCustomerInput) (*domain.Customer, error) {
	c := domain.NewCustomer(input.Name, input.Phone, input.Address)
	if err := uc.repo.Create(ctx, c); err != nil {
		uc.log.Error("failed to create customer", zap.Error(err))
		return nil, err
	}

	uc.log.Info("customer created", zap.String("customer_id", c.ID))
	return c, nil
}

// Update updates a customer's name, phone, and address.
func (uc *CustomerUsecase) Update(ctx context.Context, id string, input UpdateCustomerInput) (*domain.Customer, error) {
	c, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	c.Name = strings.TrimSpace(input.Name)
	c.Phone = trimOptional(input.Phone)
	c.Address = trimOptional(input.Address)
	c.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, c); err != nil {
		uc.log.Error("failed to update customer", zap.String("customer_id", id), zap.Error(err))
		return nil, err
	}

	uc.log.Info("customer updated", zap.String("customer_id", c.ID))
	return c, nil
}

// UpdateStatus activates or deactivates a customer.
func (uc *CustomerUsecase) UpdateStatus(ctx context.Context, id string, status domain.Status) (*domain.Customer, error) {
	if !status.IsValid() {
		return nil, domain.ErrInvalidCustomerStatus
	}

	c, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	c.Status = status
	c.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, c); err != nil {
		uc.log.Error("failed to update customer status", zap.String("customer_id", id), zap.Error(err))
		return nil, err
	}

	uc.log.Info("customer status updated", zap.String("customer_id", c.ID), zap.String("status", string(c.Status)))
	return c, nil
}

// Delete soft-deletes a customer if it is not referenced by sales records.
func (uc *CustomerUsecase) Delete(ctx context.Context, id string) error {
	if _, err := uc.repo.GetByID(ctx, id); err != nil {
		return err
	}

	if uc.usageChecker != nil {
		inUse, err := uc.usageChecker.IsCustomerInUse(ctx, id)
		if err != nil {
			uc.log.Error("failed to check customer usage", zap.String("customer_id", id), zap.Error(err))
			return err
		}
		if inUse {
			return domain.ErrCustomerInUse
		}
	}

	if err := uc.repo.Delete(ctx, id); err != nil {
		uc.log.Error("failed to delete customer", zap.String("customer_id", id), zap.Error(err))
		return err
	}

	uc.log.Info("customer deleted", zap.String("customer_id", id))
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
