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

// CreateCategoryInput defines input data for creating a category.
type CreateCategoryInput struct {
	ParentID    *string
	Code        string
	Name        string
	Description *string
}

// UpdateCategoryInput defines input data for updating a category.
type UpdateCategoryInput struct {
	ParentID    *string
	Code        string
	Name        string
	Description *string
}

// CategoryUsecase handles application business logic for material categories.
type CategoryUsecase struct {
	repo         domain.CategoryRepository
	usageChecker domain.CategoryUsageChecker
	log          *zap.Logger
}

// NewCategoryUsecase constructs a CategoryUsecase.
func NewCategoryUsecase(repo domain.CategoryRepository, log *zap.Logger) *CategoryUsecase {
	return &CategoryUsecase{
		repo: repo,
		log:  log,
	}
}

// SetUsageChecker attaches an optional usage checker (e.g., from product repository).
func (uc *CategoryUsecase) SetUsageChecker(checker domain.CategoryUsageChecker) {
	uc.usageChecker = checker
}

// List returns paginated categories matching the filter.
func (uc *CategoryUsecase) List(ctx context.Context, filter domain.CategoryFilter, params response.PaginationParams) ([]*domain.Category, int64, error) {
	if filter.Status != nil && !filter.Status.IsValid() {
		return nil, 0, domain.ErrInvalidStatus
	}
	return uc.repo.List(ctx, filter, params)
}

// GetLookup returns paginated active categories for UI dropdowns/comboboxes.
func (uc *CategoryUsecase) GetLookup(ctx context.Context, filter domain.CategoryLookupFilter, params response.PaginationParams) ([]*domain.CategoryLookup, int64, error) {
	return uc.repo.GetLookup(ctx, filter, params)
}

// GetByID retrieves a category by ID.
func (uc *CategoryUsecase) GetByID(ctx context.Context, id string) (*domain.Category, error) {
	return uc.repo.GetByID(ctx, id)
}

// Create creates a new category after validating code uniqueness and optional parent existence.
func (uc *CategoryUsecase) Create(ctx context.Context, input CreateCategoryInput) (*domain.Category, error) {
	normalizedCode := domain.NormalizeCode(input.Code)
	existing, err := uc.repo.GetByCode(ctx, normalizedCode)
	if err != nil && !errors.Is(err, domain.ErrCategoryNotFound) {
		uc.log.Error("failed to check category code uniqueness", zap.Error(err))
		return nil, err
	}
	if existing != nil {
		return nil, domain.ErrCategoryCodeAlreadyExists
	}

	parentID := trimOptionalStr(input.ParentID)
	if parentID != nil {
		if _, err := uc.repo.GetByID(ctx, *parentID); err != nil {
			if errors.Is(err, domain.ErrCategoryNotFound) {
				return nil, domain.ErrCategoryParentNotFound
			}
			return nil, err
		}
	}

	cat := domain.NewCategory(parentID, normalizedCode, input.Name, input.Description)
	if err := uc.repo.Create(ctx, cat); err != nil {
		uc.log.Error("failed to create category", zap.Error(err))
		return nil, err
	}

	uc.log.Info("category created", zap.String("category_id", cat.ID), zap.String("code", cat.Code))
	return cat, nil
}

// Update updates a category's parent, code, name, and description while preventing circular hierarchy.
func (uc *CategoryUsecase) Update(ctx context.Context, id string, input UpdateCategoryInput) (*domain.Category, error) {
	cat, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	normalizedCode := domain.NormalizeCode(input.Code)
	if normalizedCode != cat.Code {
		existing, err := uc.repo.GetByCode(ctx, normalizedCode)
		if err != nil && !errors.Is(err, domain.ErrCategoryNotFound) {
			uc.log.Error("failed to check category code uniqueness", zap.Error(err))
			return nil, err
		}
		if existing != nil && existing.ID != cat.ID {
			return nil, domain.ErrCategoryCodeAlreadyExists
		}
	}

	parentID := trimOptionalStr(input.ParentID)
	if parentID != nil {
		if err := uc.validateParentChain(ctx, cat.ID, *parentID); err != nil {
			return nil, err
		}
	}

	cat.ParentID = parentID
	cat.Code = normalizedCode
	cat.Name = strings.TrimSpace(input.Name)
	cat.Description = trimOptionalStr(input.Description)
	cat.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, cat); err != nil {
		uc.log.Error("failed to update category", zap.String("category_id", id), zap.Error(err))
		return nil, err
	}

	uc.log.Info("category updated", zap.String("category_id", cat.ID))
	return cat, nil
}

// UpdateStatus activates or deactivates a category.
func (uc *CategoryUsecase) UpdateStatus(ctx context.Context, id string, status domain.Status) (*domain.Category, error) {
	if !status.IsValid() {
		return nil, domain.ErrInvalidStatus
	}

	cat, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	cat.Status = status
	cat.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, cat); err != nil {
		uc.log.Error("failed to update category status", zap.String("category_id", id), zap.Error(err))
		return nil, err
	}

	uc.log.Info("category status updated", zap.String("category_id", cat.ID), zap.String("status", string(cat.Status)))
	return cat, nil
}

// Delete soft-deletes a category if it has no active child categories or referencing products.
func (uc *CategoryUsecase) Delete(ctx context.Context, id string) error {
	if _, err := uc.repo.GetByID(ctx, id); err != nil {
		return err
	}

	hasChildren, err := uc.repo.HasChildren(ctx, id)
	if err != nil {
		uc.log.Error("failed to check category children", zap.String("category_id", id), zap.Error(err))
		return err
	}
	if hasChildren {
		return domain.ErrCategoryInUse
	}

	if uc.usageChecker != nil {
		inUse, err := uc.usageChecker.IsCategoryInUse(ctx, id)
		if err != nil {
			uc.log.Error("failed to check category usage", zap.String("category_id", id), zap.Error(err))
			return err
		}
		if inUse {
			return domain.ErrCategoryInUse
		}
	}

	if err := uc.repo.Delete(ctx, id); err != nil {
		uc.log.Error("failed to delete category", zap.String("category_id", id), zap.Error(err))
		return err
	}

	uc.log.Info("category deleted", zap.String("category_id", id))
	return nil
}

func (uc *CategoryUsecase) validateParentChain(ctx context.Context, selfID, targetParentID string) error {
	if targetParentID == selfID {
		return domain.ErrCategoryCircularParent
	}

	visited := map[string]bool{selfID: true}
	currID := targetParentID
	for currID != "" {
		if visited[currID] {
			return domain.ErrCategoryCircularParent
		}
		visited[currID] = true

		parent, err := uc.repo.GetByID(ctx, currID)
		if err != nil {
			if errors.Is(err, domain.ErrCategoryNotFound) {
				if currID == targetParentID {
					return domain.ErrCategoryParentNotFound
				}
				break
			}
			return err
		}
		if parent.ParentID == nil {
			break
		}
		currID = *parent.ParentID
	}

	return nil
}

func trimOptionalStr(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
