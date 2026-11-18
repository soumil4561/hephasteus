package auth

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) SaveRefreshToken(ctx context.Context, tokenHash string, userId uint, expiresAt time.Time) error {
	refreshToken := RefreshToken{
		UserId:    userId,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	}
	return r.db.Create(&refreshToken).Error
}

func (r *Repository) GetRefreshToken(ctx context.Context, tokenHash string) (*RefreshToken, error) {
	var refreshToken RefreshToken
	err := r.db.Where("token_hash = ? AND is_revoked = false AND expires_at > ?", tokenHash, time.Now()).First(&refreshToken).Error
	return &refreshToken, err
}

func (r *Repository) RevokeRefreshToken(ctx context.Context, tokenId uint) error {
	return r.db.Model(&RefreshToken{}).Where("id = ?", tokenId).Update("is_revoked", true).Error
}
