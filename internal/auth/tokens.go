package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenType int

const (
	ACCESS TokenType = iota
	REFRESH
)

type TokenManagerConfig struct {
	AccessSecret  string
	RefreshSecret string
	Issuer        string
	AccessExpiry  uint
	RefreshExpiry uint
}

type TokenManager struct {
	TokenManagerConfig
}

func NewTokenManager(config TokenManagerConfig) *TokenManager {
	return &TokenManager{
		TokenManagerConfig: config,
	}
}

func (mgr *TokenManager) Generate(tokenType TokenType, userId string) (string, error) {
	var secret string
	var expiry time.Duration
	switch tokenType {
	case ACCESS:
		secret = mgr.AccessSecret
		expiry = time.Duration(mgr.AccessExpiry) * time.Minute
	case REFRESH:
		secret = mgr.RefreshSecret
		expiry = time.Duration(mgr.RefreshExpiry) * time.Hour * 24
	}

	claims := jwt.RegisteredClaims{
		Subject:   userId,
		Issuer:    mgr.Issuer,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(secret))
}

func (mgr *TokenManager) RefreshToken(refreshToken string) (string, error) {
	token, err := jwt.ParseWithClaims(refreshToken, &jwt.RegisteredClaims{}, func(t *jwt.Token) (interface{}, error) {
		return []byte(mgr.RefreshSecret), nil
	})
	if err != nil || !token.Valid {
		return "", ErrInvalidToken
	}

	userId, err := token.Claims.GetSubject()
	if err != nil {
		return "", err
	}
	expiry := time.Duration(mgr.AccessExpiry) * time.Minute

	claims := jwt.RegisteredClaims{
		Subject:   userId,
		Issuer:    mgr.Issuer,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return accessToken.SignedString([]byte(mgr.AccessSecret))
}
