package auth

import (
	"context"
	"errors"
	"hephaestus/internal/user"
	"hephaestus/internal/utils"
	"log/slog"
	"strconv"
	"time"
)

type Service struct {
	refreshTokenExpiryInDays uint
	repository               *Repository
	userSvc                  *user.Service
	tokenMgr                 *TokenManager
	logger                   *slog.Logger
}

func NewService(repo *Repository, tokenMgr *TokenManager, userSvc *user.Service, logger *slog.Logger, refreshTokenExpiryInDays uint) *Service {
	return &Service{repository: repo, userSvc: userSvc, tokenMgr: tokenMgr, logger: logger, refreshTokenExpiryInDays: refreshTokenExpiryInDays}
}

func (svc *Service) RegisterUser(ctx context.Context, username, email, password string) error {
	//0.5. convert password to password_hash
	password_hash, err := utils.HashPassword(password)
	if err != nil {
		//log error
		return err
	}
	//1. check if user already exists (from user service)
	userRsc, err := svc.userSvc.FindUserByUsername(ctx, username)
	if err != nil {
		if !errors.Is(err, user.ErrUserNotFound) {
			return err
		}
	}
	if userRsc != nil {
		return ErrUserAlreadyExists
	}
	//2. if not, create new user (again from user service)
	_, err = svc.userSvc.CreateUser(ctx, username, email, password_hash)
	if err != nil {
		//log error
		return user.ErrUserCreationError
	}
	//3. return success
	return nil
}

func (svc *Service) LoginUser(ctx context.Context, username, password string) (string, string, time.Time, error) {
	//1. get/find user
	userRsc, err := svc.userSvc.FindUserByUsername(ctx, username)
	if err != nil {
		return "", "", time.Time{}, ErrInvalidUserOrPassword
	}
	//2. compare password
	if !utils.VerifyPassword(password, userRsc.PasswordHash) {
		svc.logger.Error("Invalid password", slog.String("username", username))
		return "", "", time.Time{}, ErrInvalidUserOrPassword
	}
	accessToken, err := svc.tokenMgr.GenerateAccessToken(strconv.FormatUint(uint64(userRsc.Id), 10))
	if err != nil {
		svc.logger.Error("Error generating access token", slog.String("username", username), slog.Any("error", err))
		return "", "", time.Time{}, ErrGeneratingToken
	}
	refreshToken, err := svc.tokenMgr.GenerateRefreshToken(strconv.FormatUint(uint64(userRsc.Id), 10))
	if err != nil {
		svc.logger.Error("Error generating refresh token", slog.String("username", username), slog.Any("error", err))
		return "", "", time.Time{}, ErrGeneratingToken
	}
	// 3. update the last_login_at in the db
	svc.userSvc.UpdateLastLogin(ctx, userRsc.Id)

	//4. add refresh token to the db
	refreshTokenHash := svc.tokenMgr.HashToken(refreshToken)
	expiresAt := time.Now().AddDate(0, 0, int(svc.refreshTokenExpiryInDays))
	if err = svc.repository.SaveRefreshToken(ctx, refreshTokenHash, userRsc.Id, expiresAt); err != nil {
		return "", "", time.Time{}, ErrGeneratingToken
	}

	return accessToken, refreshToken, expiresAt, nil
}

func (svc *Service) RefreshToken(ctx context.Context, refreshToken string) (string, string, time.Time, error) {
	// 1. Validate JWT signature and expiration
	claims, err := svc.tokenMgr.ValidateRefreshToken(refreshToken)
	if err != nil {
		return "", "", time.Time{}, ErrInvalidToken
	}
	// 2. Hash and check DB
	refreshTokenHash := svc.tokenMgr.HashToken(refreshToken)
	reqRefreshToken, err := svc.repository.GetRefreshToken(ctx, refreshTokenHash)
	if err != nil || reqRefreshToken == nil {
		return "", "", time.Time{}, ErrInvalidToken
	}
	//2.5. Revoke the refresh token
	if err = svc.repository.RevokeRefreshToken(ctx, reqRefreshToken.Id); err != nil {
		return "", "", time.Time{}, ErrGeneratingToken
	}
	// 3. Generate new pair
	userIdStr := claims.Subject
	newAccessToken, err := svc.tokenMgr.GenerateAccessToken(userIdStr)
	if err != nil {
		return "", "", time.Time{}, ErrGeneratingToken
	}

	newRefreshToken, err := svc.tokenMgr.GenerateRefreshToken(userIdStr)
	if err != nil {
		return "", "", time.Time{}, ErrGeneratingToken
	}

	// 4. Save to DB & Return...
	newRefreshTokenHash := svc.tokenMgr.HashToken(newRefreshToken)
	expiresAt := time.Now().AddDate(0, 0, int(svc.refreshTokenExpiryInDays))
	if err = svc.repository.SaveRefreshToken(ctx, newRefreshTokenHash, reqRefreshToken.UserId, expiresAt); err != nil {
		return "", "", time.Time{}, ErrGeneratingToken
	}

	return newAccessToken, newRefreshToken, expiresAt, nil
}

func (svc *Service) LogoutUser(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}
	// 1. Hash and check DB
	refreshTokenHash := svc.tokenMgr.HashToken(refreshToken)
	reqRefreshToken, err := svc.repository.GetRefreshToken(ctx, refreshTokenHash)
	if err != nil || reqRefreshToken == nil {
		return nil
	}
	// 2. Revoke the refresh token
	if err = svc.repository.RevokeRefreshToken(ctx, reqRefreshToken.Id); err != nil {
		svc.logger.Error("Error revoking refresh token", slog.Any("error", err))
		return ErrInternalServer
	}
	return nil
}
