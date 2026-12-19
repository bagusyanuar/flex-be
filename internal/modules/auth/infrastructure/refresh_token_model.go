package infrastructure

import (
	"time"

	"github.com/bagusyanuar/flex-be/internal/modules/auth/domain"
)

// RefreshTokenModel represents the GORM persistence model for refresh_tokens.
type RefreshTokenModel struct {
	ID        string     `gorm:"column:id;type:uuid;primaryKey"`
	UserID    string     `gorm:"column:user_id;type:uuid;not null;index"`
	TokenHash string     `gorm:"column:token_hash;type:varchar(64);not null;uniqueIndex"`
	UserAgent string     `gorm:"column:user_agent;type:text"`
	IPAddress string     `gorm:"column:ip_address;type:varchar(45)"`
	ExpiresAt time.Time  `gorm:"column:expires_at;type:timestamptz;not null;index"`
	RevokedAt *time.Time `gorm:"column:revoked_at;type:timestamptz"`
	CreatedAt time.Time  `gorm:"column:created_at;type:timestamptz;not null"`
}

// TableName returns the database table name.
func (RefreshTokenModel) TableName() string {
	return "refresh_tokens"
}

// ToDomain converts a RefreshTokenModel into a pure domain.RefreshToken entity.
func (m *RefreshTokenModel) ToDomain() *domain.RefreshToken {
	return &domain.RefreshToken{
		ID:        m.ID,
		UserID:    m.UserID,
		TokenHash: m.TokenHash,
		UserAgent: m.UserAgent,
		IPAddress: m.IPAddress,
		ExpiresAt: m.ExpiresAt,
		RevokedAt: m.RevokedAt,
		CreatedAt: m.CreatedAt,
	}
}

// FromDomain converts a domain.RefreshToken into a GORM RefreshTokenModel.
func FromDomain(rt *domain.RefreshToken) *RefreshTokenModel {
	return &RefreshTokenModel{
		ID:        rt.ID,
		UserID:    rt.UserID,
		TokenHash: rt.TokenHash,
		UserAgent: rt.UserAgent,
		IPAddress: rt.IPAddress,
		ExpiresAt: rt.ExpiresAt,
		RevokedAt: rt.RevokedAt,
		CreatedAt: rt.CreatedAt,
	}
}
