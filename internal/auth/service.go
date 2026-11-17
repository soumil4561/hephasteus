package auth

import (
	"context"
	"errors"
	"hephaestus/internal/user"
	"hephaestus/internal/utils"
	"strconv"
)

type Service struct {
	repository *Repository
	userSvc    *user.Service
	tokenMgr   *TokenManager
}

func NewService(repo *Repository, tokenMgr *TokenManager, userSvc *user.Service) *Service {
	return &Service{repository: repo, userSvc: userSvc, tokenMgr: tokenMgr}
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

func (svc *Service) LoginUser(ctx context.Context, username, password string) (string, string, error) {
	//1. get/find user
	userRsc, err := svc.userSvc.FindUserByUsername(ctx, username)
	if err != nil {
		return "", "", ErrInvalidUserOrPassword
	}
	//2. compare password
	if !utils.VerifyPassword(password, userRsc.PasswordHash) {

		return "", "", ErrInvalidUserOrPassword
	}
	accessToken, err := svc.tokenMgr.Generate(ACCESS, strconv.FormatUint(uint64(userRsc.Id), 10))
	refreshToken, err := svc.tokenMgr.Generate(REFRESH, strconv.FormatUint(uint64(userRsc.Id), 10))

	// 3. update the last_login_at in the db
	svc.userSvc.UpdateLastLogin(ctx, userRsc.Id)

	return accessToken, refreshToken, err
}

func (svc *Service) RefreshToken(ctx context.Context, refreshToken string) (string, error) {
	return svc.tokenMgr.RefreshToken(refreshToken)

}
