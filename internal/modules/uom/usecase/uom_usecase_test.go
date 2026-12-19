package usecase_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/uom/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/uom/usecase"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type mockUoMRepo struct {
	items map[string]*domain.UoM
}

func newMockUoMRepo() *mockUoMRepo {
	return &mockUoMRepo{items: make(map[string]*domain.UoM)}
}

func (m *mockUoMRepo) GetByID(_ context.Context, id string) (*domain.UoM, error) {
	u, ok := m.items[id]
	if !ok {
		return nil, domain.ErrUoMNotFound
	}
	return u, nil
}

func (m *mockUoMRepo) GetByIDs(_ context.Context, ids []string) ([]*domain.UoM, error) {
	res := make([]*domain.UoM, 0, len(ids))
	for _, id := range ids {
		if u, ok := m.items[id]; ok {
			res = append(res, u)
		}
	}
	return res, nil
}

func (m *mockUoMRepo) GetByCode(_ context.Context, code string) (*domain.UoM, error) {
	normalized := domain.NormalizeCode(code)
	for _, u := range m.items {
		if u.Code == normalized {
			return u, nil
		}
	}
	return nil, domain.ErrUoMNotFound
}

func (m *mockUoMRepo) List(_ context.Context, _ domain.UoMFilter, _ response.PaginationParams) ([]*domain.UoM, int64, error) {
	res := make([]*domain.UoM, 0, len(m.items))
	for _, u := range m.items {
		res = append(res, u)
	}
	return res, int64(len(res)), nil
}

func (m *mockUoMRepo) GetLookup(_ context.Context, _ domain.UoMLookupFilter, _ response.PaginationParams) ([]*domain.UoMLookup, int64, error) {
	var res []*domain.UoMLookup
	for _, u := range m.items {
		if u.Status == domain.StatusActive {
			res = append(res, &domain.UoMLookup{
				ID:           u.ID,
				Code:         u.Code,
				Name:         u.Name,
				AllowDecimal: u.AllowDecimal,
			})
		}
	}
	return res, int64(len(res)), nil
}

func (m *mockUoMRepo) Create(_ context.Context, u *domain.UoM) error {
	m.items[u.ID] = u
	return nil
}

func (m *mockUoMRepo) Update(_ context.Context, u *domain.UoM) error {
	m.items[u.ID] = u
	return nil
}

func (m *mockUoMRepo) Delete(_ context.Context, id string) error {
	delete(m.items, id)
	return nil
}

type mockUsageChecker struct {
	inUse bool
}

func (c *mockUsageChecker) IsUoMInUse(_ context.Context, _ string) (bool, error) {
	return c.inUse, nil
}

func TestUoMUsecase_CreateAndDuplicateCode(t *testing.T) {
	repo := newMockUoMRepo()
	uc := usecase.NewUoMUsecase(repo, zap.NewNop())

	created, err := uc.Create(context.Background(), usecase.CreateUoMInput{
		Code: " roll ",
		Name: "Roll",
	})
	require.NoError(t, err)
	assert.Equal(t, "ROLL", created.Code)
	assert.Equal(t, domain.StatusActive, created.Status)
	assert.False(t, created.AllowDecimal)

	_, err = uc.Create(context.Background(), usecase.CreateUoMInput{
		Code: "ROLL",
		Name: "Duplicate Roll",
	})
	assert.ErrorIs(t, err, domain.ErrUoMCodeAlreadyExists)
}

func TestUoMUsecase_UpdateAndStatus(t *testing.T) {
	repo := newMockUoMRepo()
	uc := usecase.NewUoMUsecase(repo, zap.NewNop())

	created, err := uc.Create(context.Background(), usecase.CreateUoMInput{
		Code: "DUS",
		Name: "Dus",
	})
	require.NoError(t, err)

	updated, err := uc.Update(context.Background(), created.ID, usecase.UpdateUoMInput{
		Code:         "box",
		Name:         "Box",
		AllowDecimal: true,
	})
	require.NoError(t, err)
	assert.Equal(t, "BOX", updated.Code)
	assert.Equal(t, "Box", updated.Name)
	assert.True(t, updated.AllowDecimal)

	_, err = uc.UpdateStatus(context.Background(), created.ID, domain.Status("INVALID"))
	assert.ErrorIs(t, err, domain.ErrInvalidUoMStatus)

	deactivated, err := uc.UpdateStatus(context.Background(), created.ID, domain.StatusInactive)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusInactive, deactivated.Status)
}

func TestUoMUsecase_DeleteUsageGuard(t *testing.T) {
	repo := newMockUoMRepo()
	uc := usecase.NewUoMUsecase(repo, zap.NewNop())

	created, err := uc.Create(context.Background(), usecase.CreateUoMInput{
		Code: "LBR",
		Name: "Lembar",
	})
	require.NoError(t, err)

	uc.SetUsageChecker(&mockUsageChecker{inUse: true})
	err = uc.Delete(context.Background(), created.ID)
	assert.ErrorIs(t, err, domain.ErrUoMInUse)

	uc.SetUsageChecker(&mockUsageChecker{inUse: false})
	err = uc.Delete(context.Background(), created.ID)
	require.NoError(t, err)
}
