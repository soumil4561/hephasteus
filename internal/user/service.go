package user

import (
	"context"
)

type Service struct {
	repository *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repository: repo}
}

func (svc *Service) FindUserByUsername(ctx context.Context, username string) (*User, error) {
	user, err := svc.repository.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, ErrUserNotFound
	}
	return user, err
}

func (svc *Service) CreateUser(ctx context.Context, username, email, password string) (*User, error) {
	//1. pass user to repo
	user := User{
		Username:      username,
		Email:         email,
		Password_hash: password,
		Is_active:     true,
	}
	svc.repository.CreateUser(ctx, &user)
	//3. return success
	return nil, nil
}

func (svc *Service) GetUsers(ctx context.Context) (*[]User, error) {
	users := []User{}
	err := svc.repository.GetUsers(ctx, &users, 1, 10)
	if err != nil {
		return nil, err
	}
	return &users, nil
}
