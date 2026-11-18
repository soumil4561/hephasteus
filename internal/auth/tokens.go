package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenManagerConfig struct {
	AccessSecret  string
	RefreshSecret string
	Issuer        string
	AccessExpiry  uint // in minutes
	RefreshExpiry uint // in days
}

type TokenManager struct {
	config TokenManagerConfig
}

func NewTokenManager(config TokenManagerConfig) *TokenManager {
	return &TokenManager{
		config: config,
	}
}

func (mgr *TokenManager) HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

// GenerateAccessToken creates a short-lived access token
func (mgr *TokenManager) GenerateAccessToken(userId string) (string, error) {
	expiry := time.Duration(mgr.config.AccessExpiry) * time.Minute
	return mgr.generateToken(userId, mgr.config.AccessSecret, expiry)
}

// GenerateRefreshToken creates a long-lived refresh token
func (mgr *TokenManager) GenerateRefreshToken(userId string) (string, error) {
	expiry := time.Duration(mgr.config.RefreshExpiry) * time.Hour * 24
	return mgr.generateToken(userId, mgr.config.RefreshSecret, expiry)
}

// Internal helper to avoid code duplication when signing tokens
func (mgr *TokenManager) generateToken(userId string, secret string, expiry time.Duration) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   userId,
		Issuer:    mgr.config.Issuer,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ValidateRefreshToken parses and verifies the signature and expiration of a refresh token
func (mgr *TokenManager) ValidateRefreshToken(refreshToken string) (*jwt.RegisteredClaims, error) {
	token, err := jwt.ParseWithClaims(refreshToken, &jwt.RegisteredClaims{}, func(t *jwt.Token) (interface{}, error) {
		// Ensure the signing method is HMAC (prevents algorithm downgrade attacks)
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(mgr.config.RefreshSecret), nil
	})

	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
