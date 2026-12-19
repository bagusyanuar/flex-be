package infrastructure

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/internal/modules/rbac/domain"
	"github.com/bagusyanuar/flex-be/pkg/gormscope"
	"github.com/bagusyanuar/flex-be/pkg/response"
	"github.com/bagusyanuar/flex-be/pkg/trx"
)

type roleRepository struct {
	db *gorm.DB
}

// NewRoleRepository constructs a GORM-backed RoleRepository.
func NewRoleRepository(db *gorm.DB) domain.RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db).WithContext(ctx)
}

func (r *roleRepository) GetByID(ctx context.Context, id string) (*domain.Role, error) {
	var m RoleModel
	err := r.getDB(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrRoleNotFound
		}
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *roleRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.Role, error) {
	if len(ids) == 0 {
		return []*domain.Role{}, nil
	}
	var models []RoleModel
	if err := r.getDB(ctx).Where("id IN ?", ids).Find(&models).Error; err != nil {
		return nil, err
	}
	roles := make([]*domain.Role, len(models))
	for i := range models {
		roles[i] = models[i].ToDomain()
	}
	return roles, nil
}

func (r *roleRepository) GetByCode(ctx context.Context, code string) (*domain.Role, error) {
	var m RoleModel
	err := r.getDB(ctx).
		Where("UPPER(code) = ?", domain.NormalizeRoleCode(code)).
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrRoleNotFound
		}
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *roleRepository) List(ctx context.Context, filter domain.RoleFilter, params response.PaginationParams) ([]*domain.Role, int64, error) {
	query := r.getDB(ctx).Model(&RoleModel{})

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("(code ILIKE ? OR name ILIKE ?)", like, like)
	}
	if filter.Status != nil {
		query = query.Scopes(gormscope.FilterExact("status", filter.Status))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []RoleModel
	err := query.
		Select("id", "code", "name", "description", "is_system", "status", "created_at", "updated_at").
		Order("is_system DESC, name ASC").
		Scopes(params.Paginate()).
		Find(&models).Error
	if err != nil {
		return nil, 0, err
	}

	roles := make([]*domain.Role, len(models))
	for i := range models {
		roles[i] = models[i].ToDomain()
	}
	return roles, total, nil
}

func (r *roleRepository) GetLookup(ctx context.Context, filter domain.RoleLookupFilter, params response.PaginationParams) ([]*domain.RoleLookup, int64, error) {
	query := r.getDB(ctx).Model(&RoleModel{}).
		Where("status = ?", string(domain.RoleStatusActive))

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("(code ILIKE ? OR name ILIKE ?)", like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []RoleModel
	err := query.
		Select("id", "code", "name").
		Order("name ASC").
		Scopes(params.Paginate()).
		Find(&models).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]*domain.RoleLookup, len(models))
	for i := range models {
		items[i] = &domain.RoleLookup{
			ID:   models[i].ID,
			Code: models[i].Code,
			Name: models[i].Name,
		}
	}
	return items, total, nil
}

func (r *roleRepository) Create(ctx context.Context, role *domain.Role) error {
	return r.getDB(ctx).Create(RoleFromDomain(role)).Error
}

func (r *roleRepository) Update(ctx context.Context, role *domain.Role) error {
	m := RoleFromDomain(role)
	return r.getDB(ctx).
		Model(&RoleModel{}).
		Where("id = ?", role.ID).
		Select("code", "name", "description", "status", "updated_at").
		Updates(m).Error
}

func (r *roleRepository) Delete(ctx context.Context, id string) error {
	res := r.getDB(ctx).Where("id = ?", id).Delete(&RoleModel{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrRoleNotFound
	}
	return nil
}

func (r *roleRepository) GetPermissionIDsByRoleID(ctx context.Context, roleID string) ([]string, error) {
	var ids []string
	err := r.getDB(ctx).
		Model(&RolePermissionModel{}).
		Where("role_id = ?", roleID).
		Pluck("permission_id", &ids).Error
	if err != nil {
		return nil, err
	}
	if ids == nil {
		return []string{}, nil
	}
	return ids, nil
}

func (r *roleRepository) SyncPermissions(ctx context.Context, roleID string, permissionIDs []string) error {
	db := r.getDB(ctx)
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", roleID).Delete(&RolePermissionModel{}).Error; err != nil {
			return err
		}
		if len(permissionIDs) == 0 {
			return nil
		}
		now := time.Now()
		rows := make([]RolePermissionModel, 0, len(permissionIDs))
		for _, pid := range permissionIDs {
			rows = append(rows, RolePermissionModel{
				RoleID:       roleID,
				PermissionID: pid,
				CreatedAt:    now,
			})
		}
		return tx.Create(&rows).Error
	})
}

type permissionRepository struct {
	db *gorm.DB
}

// NewPermissionRepository constructs a GORM-backed PermissionRepository.
func NewPermissionRepository(db *gorm.DB) domain.PermissionRepository {
	return &permissionRepository{db: db}
}

func (r *permissionRepository) ListAll(ctx context.Context) ([]*domain.Permission, error) {
	var models []PermissionModel
	err := trx.GetDB(ctx, r.db).WithContext(ctx).
		Order("module ASC, code ASC").
		Find(&models).Error
	if err != nil {
		return nil, err
	}
	perms := make([]*domain.Permission, len(models))
	for i := range models {
		perms[i] = models[i].ToDomain()
	}
	return perms, nil
}

func (r *permissionRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.Permission, error) {
	if len(ids) == 0 {
		return []*domain.Permission{}, nil
	}
	var models []PermissionModel
	err := trx.GetDB(ctx, r.db).WithContext(ctx).
		Where("id IN ?", ids).
		Find(&models).Error
	if err != nil {
		return nil, err
	}
	perms := make([]*domain.Permission, len(models))
	for i := range models {
		perms[i] = models[i].ToDomain()
	}
	return perms, nil
}

type userRoleRepository struct {
	db *gorm.DB
}

// NewUserRoleRepository constructs a GORM-backed UserRoleRepository.
func NewUserRoleRepository(db *gorm.DB) domain.UserRoleRepository {
	return &userRoleRepository{db: db}
}

func (r *userRoleRepository) GetActiveRolesByUserID(ctx context.Context, userID string) ([]domain.RoleSummary, error) {
	var models []RoleModel
	err := trx.GetDB(ctx, r.db).WithContext(ctx).
		Table("roles").
		Select("roles.id", "roles.code", "roles.name").
		Joins("INNER JOIN user_roles ON user_roles.role_id = roles.id").
		Where("user_roles.user_id = ?", userID).
		Where("roles.status = ? AND roles.deleted_at IS NULL", string(domain.RoleStatusActive)).
		Order("roles.name ASC").
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	roles := make([]domain.RoleSummary, len(models))
	for i := range models {
		roles[i] = domain.RoleSummary{
			ID:   models[i].ID,
			Code: models[i].Code,
			Name: models[i].Name,
		}
	}
	return roles, nil
}

func (r *userRoleRepository) GetActivePermissionCodesByUserID(ctx context.Context, userID string) ([]string, error) {
	var codes []string
	err := trx.GetDB(ctx, r.db).WithContext(ctx).
		Table("permissions").
		Distinct("permissions.code").
		Joins("INNER JOIN role_permissions ON role_permissions.permission_id = permissions.id").
		Joins("INNER JOIN roles ON roles.id = role_permissions.role_id").
		Joins("INNER JOIN user_roles ON user_roles.role_id = roles.id").
		Where("user_roles.user_id = ?", userID).
		Where("roles.status = ? AND roles.deleted_at IS NULL", string(domain.RoleStatusActive)).
		Order("permissions.code ASC").
		Pluck("permissions.code", &codes).Error
	if err != nil {
		return nil, err
	}
	if codes == nil {
		return []string{}, nil
	}
	return codes, nil
}

func (r *userRoleRepository) SyncUserRoles(ctx context.Context, userID string, roleIDs []string) error {
	db := trx.GetDB(ctx, r.db).WithContext(ctx)
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&UserRoleModel{}).Error; err != nil {
			return err
		}
		if len(roleIDs) == 0 {
			return nil
		}
		now := time.Now()
		rows := make([]UserRoleModel, 0, len(roleIDs))
		for _, rid := range roleIDs {
			rows = append(rows, UserRoleModel{
				UserID:    userID,
				RoleID:    rid,
				CreatedAt: now,
			})
		}
		return tx.Create(&rows).Error
	})
}
