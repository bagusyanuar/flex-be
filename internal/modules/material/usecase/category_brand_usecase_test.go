package usecase_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/material/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/material/usecase"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type mockCategoryRepo struct {
	items map[string]*domain.Category
}

func newMockCategoryRepo() *mockCategoryRepo {
	return &mockCategoryRepo{items: make(map[string]*domain.Category)}
}

func (m *mockCategoryRepo) GetByID(_ context.Context, id string) (*domain.Category, error) {
	c, ok := m.items[id]
	if !ok {
		return nil, domain.ErrCategoryNotFound
	}
	return c, nil
}

func (m *mockCategoryRepo) GetByIDs(_ context.Context, ids []string) ([]*domain.Category, error) {
	res := make([]*domain.Category, 0, len(ids))
	for _, id := range ids {
		if c, ok := m.items[id]; ok {
			res = append(res, c)
		}
	}
	return res, nil
}

func (m *mockCategoryRepo) GetByCode(_ context.Context, code string) (*domain.Category, error) {
	norm := domain.NormalizeCode(code)
	for _, c := range m.items {
		if c.Code == norm {
			return c, nil
		}
	}
	return nil, domain.ErrCategoryNotFound
}

func (m *mockCategoryRepo) HasChildren(_ context.Context, id string) (bool, error) {
	for _, c := range m.items {
		if c.ParentID != nil && *c.ParentID == id {
			return true, nil
		}
	}
	return false, nil
}

func (m *mockCategoryRepo) List(_ context.Context, _ domain.CategoryFilter, _ response.PaginationParams) ([]*domain.Category, int64, error) {
	res := make([]*domain.Category, 0, len(m.items))
	for _, c := range m.items {
		res = append(res, c)
	}
	return res, int64(len(res)), nil
}

func (m *mockCategoryRepo) GetLookup(_ context.Context, _ domain.CategoryLookupFilter, _ response.PaginationParams) ([]*domain.CategoryLookup, int64, error) {
	var res []*domain.CategoryLookup
	for _, c := range m.items {
		if c.Status == domain.StatusActive {
			res = append(res, &domain.CategoryLookup{ID: c.ID, ParentID: c.ParentID, Code: c.Code, Name: c.Name})
		}
	}
	return res, int64(len(res)), nil
}

func (m *mockCategoryRepo) Create(_ context.Context, c *domain.Category) error {
	m.items[c.ID] = c
	return nil
}

func (m *mockCategoryRepo) Update(_ context.Context, c *domain.Category) error {
	m.items[c.ID] = c
	return nil
}

func (m *mockCategoryRepo) Delete(_ context.Context, id string) error {
	delete(m.items, id)
	return nil
}

type mockBrandRepo struct {
	items map[string]*domain.Brand
}

func newMockBrandRepo() *mockBrandRepo {
	return &mockBrandRepo{items: make(map[string]*domain.Brand)}
}

func (m *mockBrandRepo) GetByID(_ context.Context, id string) (*domain.Brand, error) {
	b, ok := m.items[id]
	if !ok {
		return nil, domain.ErrBrandNotFound
	}
	return b, nil
}

func (m *mockBrandRepo) GetByIDs(_ context.Context, ids []string) ([]*domain.Brand, error) {
	res := make([]*domain.Brand, 0, len(ids))
	for _, id := range ids {
		if b, ok := m.items[id]; ok {
			res = append(res, b)
		}
	}
	return res, nil
}

func (m *mockBrandRepo) GetByCode(_ context.Context, code string) (*domain.Brand, error) {
	norm := domain.NormalizeCode(code)
	for _, b := range m.items {
		if b.Code == norm {
			return b, nil
		}
	}
	return nil, domain.ErrBrandNotFound
}

func (m *mockBrandRepo) List(_ context.Context, _ domain.BrandFilter, _ response.PaginationParams) ([]*domain.Brand, int64, error) {
	res := make([]*domain.Brand, 0, len(m.items))
	for _, b := range m.items {
		res = append(res, b)
	}
	return res, int64(len(res)), nil
}

func (m *mockBrandRepo) GetLookup(_ context.Context, _ domain.BrandLookupFilter, _ response.PaginationParams) ([]*domain.BrandLookup, int64, error) {
	var res []*domain.BrandLookup
	for _, b := range m.items {
		if b.Status == domain.StatusActive {
			res = append(res, &domain.BrandLookup{ID: b.ID, Code: b.Code, Name: b.Name})
		}
	}
	return res, int64(len(res)), nil
}

func (m *mockBrandRepo) Create(_ context.Context, b *domain.Brand) error {
	m.items[b.ID] = b
	return nil
}

func (m *mockBrandRepo) Update(_ context.Context, b *domain.Brand) error {
	m.items[b.ID] = b
	return nil
}

func (m *mockBrandRepo) Delete(_ context.Context, id string) error {
	delete(m.items, id)
	return nil
}

func TestCategoryUsecase_HierarchyAndCircularCheck(t *testing.T) {
	repo := newMockCategoryRepo()
	uc := usecase.NewCategoryUsecase(repo, zap.NewNop())

	parent, err := uc.Create(context.Background(), usecase.CreateCategoryInput{
		Code: "media_roll",
		Name: "Media Roll",
	})
	require.NoError(t, err)
	assert.Equal(t, "MEDIA_ROLL", parent.Code)

	child, err := uc.Create(context.Background(), usecase.CreateCategoryInput{
		ParentID: &parent.ID,
		Code:     "sticker_vinyl",
		Name:     "Sticker Vinyl",
	})
	require.NoError(t, err)

	// Cannot delete parent while child exists
	err = uc.Delete(context.Background(), parent.ID)
	assert.ErrorIs(t, err, domain.ErrCategoryInUse)

	// Circular parent: parent -> child (which already points to parent)
	_, err = uc.Update(context.Background(), parent.ID, usecase.UpdateCategoryInput{
		ParentID: &child.ID,
		Code:     parent.Code,
		Name:     parent.Name,
	})
	assert.ErrorIs(t, err, domain.ErrCategoryCircularParent)

	// Delete child first, then parent succeeds
	require.NoError(t, uc.Delete(context.Background(), child.ID))
	require.NoError(t, uc.Delete(context.Background(), parent.ID))
}

func TestBrandUsecase_CRUD(t *testing.T) {
	repo := newMockBrandRepo()
	uc := usecase.NewBrandUsecase(repo, zap.NewNop())

	b, err := uc.Create(context.Background(), usecase.CreateBrandInput{
		Code: " ritrama ",
		Name: "Ritrama",
	})
	require.NoError(t, err)
	assert.Equal(t, "RITRAMA", b.Code)

	_, err = uc.Create(context.Background(), usecase.CreateBrandInput{
		Code: "RITRAMA",
		Name: "Duplicate",
	})
	assert.ErrorIs(t, err, domain.ErrBrandCodeAlreadyExists)

	updated, err := uc.UpdateStatus(context.Background(), b.ID, domain.StatusInactive)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusInactive, updated.Status)
}
