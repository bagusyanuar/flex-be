package usecase_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/supplier/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/supplier/usecase"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type mockSupplierRepo struct {
	items map[string]*domain.Supplier
}

func newMockSupplierRepo() *mockSupplierRepo {
	return &mockSupplierRepo{items: make(map[string]*domain.Supplier)}
}

func (m *mockSupplierRepo) GetByID(_ context.Context, id string) (*domain.Supplier, error) {
	s, ok := m.items[id]
	if !ok {
		return nil, domain.ErrSupplierNotFound
	}
	return s, nil
}

func (m *mockSupplierRepo) GetByIDs(_ context.Context, ids []string) ([]*domain.Supplier, error) {
	res := make([]*domain.Supplier, 0, len(ids))
	for _, id := range ids {
		if s, ok := m.items[id]; ok {
			res = append(res, s)
		}
	}
	return res, nil
}

func (m *mockSupplierRepo) List(_ context.Context, _ domain.SupplierFilter, _ response.PaginationParams) ([]*domain.Supplier, int64, error) {
	res := make([]*domain.Supplier, 0, len(m.items))
	for _, s := range m.items {
		res = append(res, s)
	}
	return res, int64(len(res)), nil
}

func (m *mockSupplierRepo) GetLookup(_ context.Context, _ domain.SupplierLookupFilter, _ response.PaginationParams) ([]*domain.SupplierLookup, int64, error) {
	var res []*domain.SupplierLookup
	for _, s := range m.items {
		if s.Status == domain.StatusActive {
			res = append(res, &domain.SupplierLookup{ID: s.ID, Name: s.Name})
		}
	}
	return res, int64(len(res)), nil
}

func (m *mockSupplierRepo) Create(_ context.Context, s *domain.Supplier) error {
	m.items[s.ID] = s
	return nil
}

func (m *mockSupplierRepo) Update(_ context.Context, s *domain.Supplier) error {
	m.items[s.ID] = s
	return nil
}

func (m *mockSupplierRepo) Delete(_ context.Context, id string) error {
	delete(m.items, id)
	return nil
}

type mockSupplierUsageChecker struct {
	inUse bool
}

func (c *mockSupplierUsageChecker) IsSupplierInUse(_ context.Context, _ string) (bool, error) {
	return c.inUse, nil
}

func TestSupplierUsecase_CRUDAndDeleteGuard(t *testing.T) {
	repo := newMockSupplierRepo()
	uc := usecase.NewSupplierUsecase(repo, zap.NewNop())

	phone := "08123456789"
	addr := "Jl. Percetakan No. 1"
	s, err := uc.Create(context.Background(), usecase.CreateSupplierInput{
		Name:    "PT Surya Digital",
		Phone:   &phone,
		Address: &addr,
	})
	require.NoError(t, err)
	assert.Equal(t, "PT Surya Digital", s.Name)
	assert.Equal(t, domain.StatusActive, s.Status)

	_, err = uc.UpdateStatus(context.Background(), s.ID, domain.Status("INVALID"))
	assert.ErrorIs(t, err, domain.ErrInvalidSupplierStatus)

	uc.SetUsageChecker(&mockSupplierUsageChecker{inUse: true})
	err = uc.Delete(context.Background(), s.ID)
	assert.ErrorIs(t, err, domain.ErrSupplierInUse)

	uc.SetUsageChecker(&mockSupplierUsageChecker{inUse: false})
	require.NoError(t, uc.Delete(context.Background(), s.ID))
}
