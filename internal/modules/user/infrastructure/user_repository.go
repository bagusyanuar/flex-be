package infrastructure

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/internal/modules/user/domain"
	"github.com/bagusyanuar/flex-be/pkg/gormscope"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

type userRepository struct {
	db *gorm.DB
}

// NewUserRepository constructs a GORM-backed implementation of domain.UserRepository.
func NewUserRepository(db *gorm.DB) domain.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db).WithContext(ctx)
}

func (r *userRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	var m UserModel
	err := r.getDB(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *userRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.User, error) {
	if len(ids) == 0 {
		return []*domain.User{}, nil
	}

	var models []UserModel
	err := r.getDB(ctx).
		Select("id", "name", "username", "email", "status", "last_login_at", "created_at", "updated_at").
		Where("id IN ?", ids).
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	users := make([]*domain.User, len(models))
	for i := range models {
		users[i] = models[i].ToDomain()
	}
	return users, nil
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	var m UserModel
	err := r.getDB(ctx).
		Where("LOWER(username) = ?", domain.NormalizeUsername(username)).
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *userRepository) List(ctx context.Context, filter domain.UserFilter, params response.PaginationParams) ([]*domain.User, int64, error) {
	query := r.getDB(ctx).Model(&UserModel{})

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("(name ILIKE ? OR username ILIKE ? OR email ILIKE ?)", like, like, like)
	}
	if filter.Status != nil {
		query = query.Scopes(gormscope.FilterExact("status", filter.Status))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []UserModel
	err := query.
		Select("id", "name", "username", "email", "status", "last_login_at", "created_at", "updated_at").
		Order("created_at DESC").
		Scopes(params.Paginate()).
		Find(&models).Error
	if err != nil {
		return nil, 0, err
	}

	users := make([]*domain.User, len(models))
	for i := range models {
		users[i] = models[i].ToDomain()
	}
	return users, total, nil
}

func (r *userRepository) GetLookup(ctx context.Context, filter domain.UserLookupFilter, params response.PaginationParams) ([]*domain.UserLookup, int64, error) {
	query := r.getDB(ctx).Model(&UserModel{}).
		Where("status = ?", string(domain.StatusActive))

	if filter.Search != "" {
		query = query.Scopes(gormscope.FilterLike("name", filter.Search))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []UserModel
	err := query.
		Select("id", "name").
		Order("name ASC").
		Scopes(params.Paginate()).
		Find(&models).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]*domain.UserLookup, len(models))
	for i := range models {
		items[i] = &domain.UserLookup{
			ID:   models[i].ID,
			Name: models[i].Name,
		}
	}
	return items, total, nil
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	m := FromDomain(user)
	return r.getDB(ctx).Create(m).Error
}

func (r *userRepository) Update(ctx context.Context, user *domain.User) error {
	m := FromDomain(user)
	return r.getDB(ctx).
		Model(&UserModel{}).
		Where("id = ?", user.ID).
		Select("name", "username", "email", "password_hash", "status", "updated_at").
		Updates(m).Error
}

func (r *userRepository) UpdateLastLogin(ctx context.Context, id string, at time.Time) error {
	return r.getDB(ctx).
		Model(&UserModel{}).
		Where("id = ?", id).
		Update("last_login_at", at).Error
}

func (r *userRepository) Delete(ctx context.Context, id string) error {
	res := r.getDB(ctx).Where("id = ?", id).Delete(&UserModel{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}
