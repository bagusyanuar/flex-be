package usecase_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/customer/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/customer/usecase"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type mockCustomerRepo struct {
	items map[string]*domain.Customer
}

func newMockCustomerRepo() *mockCustomerRepo {
	return &mockCustomerRepo{items: make(map[string]*domain.Customer)}
}

func (m *mockCustomerRepo) GetByID(_ context.Context, id string) (*domain.Customer, error) {
	c, ok := m.items[id]
	if !ok {
		return nil, domain.ErrCustomerNotFound
	}
	return c, nil
}

func (m *mockCustomerRepo) GetByIDs(_ context.Context, ids []string) ([]*domain.Customer, error) {
	res := make([]*domain.Customer, 0, len(ids))
	for _, id := range ids {
		if c, ok := m.items[id]; ok {
			res = append(res, c)
		}
	}
	return res, nil
}

func (m *mockCustomerRepo) List(_ context.Context, _ domain.CustomerFilter, _ response.PaginationParams) ([]*domain.Customer, int64, error) {
	res := make([]*domain.Customer, 0, len(m.items))
	for _, c := range m.items {
		res = append(res, c)
	}
	return res, int64(len(res)), nil
}

func (m *mockCustomerRepo) GetLookup(_ context.Context, _ domain.CustomerLookupFilter, _ response.PaginationParams) ([]*domain.CustomerLookup, int64, error) {
	var res []*domain.CustomerLookup
	for _, c := range m.items {
		if c.Status == domain.StatusActive {
			res = append(res, &domain.CustomerLookup{ID: c.ID, Name: c.Name})
		}
	}
	return res, int64(len(res)), nil
}

func (m *mockCustomerRepo) Create(_ context.Context, c *domain.Customer) error {
	m.items[c.ID] = c
	return nil
}

func (m *mockCustomerRepo) Update(_ context.Context, c *domain.Customer) error {
	m.items[c.ID] = c
	return nil
}

func (m *mockCustomerRepo) Delete(_ context.Context, id string) error {
	delete(m.items, id)
	return nil
}

type mockCustomerUsageChecker struct {
	inUse bool
}

func (c *mockCustomerUsageChecker) IsCustomerInUse(_ context.Context, _ string) (bool, error) {
	return c.inUse, nil
}

func TestCustomerUsecase_CRUDAndDeleteGuard(t *testing.T) {
	repo := newMockCustomerRepo()
	uc := usecase.NewCustomerUsecase(repo, zap.NewNop())

	phone := "081999888777"
	addr := "Jl. Kemang Raya No. 8"
	c, err := uc.Create(context.Background(), usecase.CreateCustomerInput{
		Name:    "Percetakan Maju Jaya",
		Phone:   &phone,
		Address: &addr,
	})
	require.NoError(t, err)
	assert.Equal(t, "Percetakan Maju Jaya", c.Name)
	assert.Equal(t, domain.StatusActive, c.Status)

	_, err = uc.UpdateStatus(context.Background(), c.ID, domain.Status("INVALID"))
	assert.ErrorIs(t, err, domain.ErrInvalidCustomerStatus)

	uc.SetUsageChecker(&mockCustomerUsageChecker{inUse: true})
	err = uc.Delete(context.Background(), c.ID)
	assert.ErrorIs(t, err, domain.ErrCustomerInUse)

	uc.SetUsageChecker(&mockCustomerUsageChecker{inUse: false})
	require.NoError(t, uc.Delete(context.Background(), c.ID))
}
