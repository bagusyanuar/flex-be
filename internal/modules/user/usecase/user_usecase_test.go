package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/flex-be/internal/modules/user/domain"
	"github.com/bagusyanuar/flex-be/internal/modules/user/usecase"
	"github.com/bagusyanuar/flex-be/pkg/password"
	"github.com/bagusyanuar/flex-be/pkg/response"
)

type mockUserRepo struct {
	users   map[string]*domain.User
	lookups []*domain.UserLookup
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{users: make(map[string]*domain.User)}
}

func (m *mockUserRepo) GetByID(_ context.Context, id string) (*domain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, domain.ErrUserNotFound
	}
	cp := *u
	return &cp, nil
}

func (m *mockUserRepo) GetByIDs(_ context.Context, ids []string) ([]*domain.User, error) {
	var res []*domain.User
	for _, id := range ids {
		if u, ok := m.users[id]; ok {
			cp := *u
			res = append(res, &cp)
		}
	}
	return res, nil
}

func (m *mockUserRepo) GetByUsername(_ context.Context, username string) (*domain.User, error) {
	norm := domain.NormalizeUsername(username)
	for _, u := range m.users {
		if u.Username == norm {
			cp := *u
			return &cp, nil
		}
	}
	return nil, domain.ErrUserNotFound
}

func (m *mockUserRepo) List(_ context.Context, _ domain.UserFilter, _ response.PaginationParams) ([]*domain.User, int64, error) {
	res := make([]*domain.User, 0, len(m.users))
	for _, u := range m.users {
		cp := *u
		res = append(res, &cp)
	}
	return res, int64(len(res)), nil
}

func (m *mockUserRepo) GetLookup(_ context.Context, _ domain.UserLookupFilter, _ response.PaginationParams) ([]*domain.UserLookup, int64, error) {
	return m.lookups, int64(len(m.lookups)), nil
}

func (m *mockUserRepo) Create(_ context.Context, u *domain.User) error {
	cp := *u
	m.users[u.ID] = &cp
	return nil
}

func (m *mockUserRepo) Update(_ context.Context, u *domain.User) error {
	if _, ok := m.users[u.ID]; !ok {
		return domain.ErrUserNotFound
	}
	cp := *u
	m.users[u.ID] = &cp
	return nil
}

func (m *mockUserRepo) UpdateLastLogin(_ context.Context, id string, at time.Time) error {
	if u, ok := m.users[id]; ok {
		u.LastLoginAt = &at
	}
	return nil
}

func (m *mockUserRepo) Delete(_ context.Context, id string) error {
	if _, ok := m.users[id]; !ok {
		return domain.ErrUserNotFound
	}
	delete(m.users, id)
	return nil
}

type mockSessionRevoker struct {
	revokedUserIDs []string
}

func (m *mockSessionRevoker) RevokeAllByUserID(_ context.Context, userID string) error {
	m.revokedUserIDs = append(m.revokedUserIDs, userID)
	return nil
}

func TestUserUsecase_Create(t *testing.T) {
	repo := newMockUserRepo()
	revoker := &mockSessionRevoker{}
	uc := usecase.NewUserUsecase(repo, revoker, zap.NewNop())

	created, err := uc.Create(context.Background(), usecase.CreateUserInput{
		Name:     "Budi Santoso",
		Username: "BudiAdmin",
		Password: "secret123",
	})
	require.NoError(t, err)
	assert.Equal(t, "budiadmin", created.Username)
	assert.Equal(t, domain.StatusActive, created.Status)
	assert.NoError(t, password.Compare(created.PasswordHash, "secret123"))

	// Duplicate username should fail
	_, err = uc.Create(context.Background(), usecase.CreateUserInput{
		Name:     "Other",
		Username: "budiadmin",
		Password: "secret123",
	})
	assert.ErrorIs(t, err, domain.ErrUsernameAlreadyExists)
}

func TestUserUsecase_UpdateStatusAndSelfGuard(t *testing.T) {
	repo := newMockUserRepo()
	revoker := &mockSessionRevoker{}
	uc := usecase.NewUserUsecase(repo, revoker, zap.NewNop())

	u := domain.NewUser("Gudang 1", "gudang1", nil, "hash")
	require.NoError(t, repo.Create(context.Background(), u))

	// Self-deactivation blocked
	_, err := uc.UpdateStatus(context.Background(), u.ID, u.ID, domain.StatusInactive)
	assert.ErrorIs(t, err, domain.ErrCannotDeactivateSelf)

	// Deactivate another user revokes sessions
	updated, err := uc.UpdateStatus(context.Background(), "admin-id", u.ID, domain.StatusInactive)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusInactive, updated.Status)
	assert.Equal(t, []string{u.ID}, revoker.revokedUserIDs)
}

func TestUserUsecase_ResetPassword(t *testing.T) {
	repo := newMockUserRepo()
	revoker := &mockSessionRevoker{}
	uc := usecase.NewUserUsecase(repo, revoker, zap.NewNop())

	u := domain.NewUser("Sales 1", "sales1", nil, "oldhash")
	require.NoError(t, repo.Create(context.Background(), u))

	err := uc.ResetPassword(context.Background(), u.ID, "newpass123")
	require.NoError(t, err)

	stored, err := repo.GetByID(context.Background(), u.ID)
	require.NoError(t, err)
	assert.NoError(t, password.Compare(stored.PasswordHash, "newpass123"))
	assert.Equal(t, []string{u.ID}, revoker.revokedUserIDs)
}

func TestUserUsecase_DeleteSelfGuard(t *testing.T) {
	repo := newMockUserRepo()
	revoker := &mockSessionRevoker{}
	uc := usecase.NewUserUsecase(repo, revoker, zap.NewNop())

	u := domain.NewUser("Admin", "admin", nil, "hash")
	require.NoError(t, repo.Create(context.Background(), u))

	err := uc.Delete(context.Background(), u.ID, u.ID)
	assert.ErrorIs(t, err, domain.ErrCannotDeleteSelf)

	err = uc.Delete(context.Background(), "other-admin", u.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{u.ID}, revoker.revokedUserIDs)
}
