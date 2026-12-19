package infrastructure

import (
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/flex-be/internal/modules/user/domain"
)

// UserModel represents the GORM persistence model for the users table.
type UserModel struct {
	ID           string         `gorm:"column:id;type:uuid;primaryKey"`
	Name         string         `gorm:"column:name;type:varchar(150);not null"`
	Username     string         `gorm:"column:username;type:varchar(50);not null"`
	Email        *string        `gorm:"column:email;type:varchar(255)"`
	PasswordHash string         `gorm:"column:password_hash;type:varchar(255);not null"`
	Status       string         `gorm:"column:status;type:varchar(20);not null;default:ACTIVE"`
	LastLoginAt  *time.Time     `gorm:"column:last_login_at;type:timestamptz"`
	CreatedAt    time.Time      `gorm:"column:created_at;type:timestamptz;not null"`
	UpdatedAt    time.Time      `gorm:"column:updated_at;type:timestamptz;not null"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz;index"`
}

// TableName returns the database table name.
func (UserModel) TableName() string {
	return "users"
}

// ToDomain converts a UserModel into a pure domain.User entity.
func (m *UserModel) ToDomain() *domain.User {
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}

	return &domain.User{
		ID:           m.ID,
		Name:         m.Name,
		Username:     m.Username,
		Email:        m.Email,
		PasswordHash: m.PasswordHash,
		Status:       domain.Status(m.Status),
		LastLoginAt:  m.LastLoginAt,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
		DeletedAt:    deletedAt,
	}
}

// FromDomain converts a pure domain.User entity into a GORM UserModel.
func FromDomain(u *domain.User) *UserModel {
	var deletedAt gorm.DeletedAt
	if u.DeletedAt != nil {
		deletedAt = gorm.DeletedAt{Time: *u.DeletedAt, Valid: true}
	}

	return &UserModel{
		ID:           u.ID,
		Name:         u.Name,
		Username:     u.Username,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		Status:       string(u.Status),
		LastLoginAt:  u.LastLoginAt,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
		DeletedAt:    deletedAt,
	}
}
