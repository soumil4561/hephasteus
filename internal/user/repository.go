package user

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

func (repo *Repository) CreateUser(ctx context.Context, user *User) error {
	return gorm.G[User](repo.db).Create(ctx, user)
}

func (repo *Repository) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	result, error := gorm.G[User](repo.db).Where("username = ?", username).First(ctx)
	return &result, error
}

func (repo *Repository) GetUsers(ctx context.Context, users *[]User, limit, offset int) error {
	result := repo.db.Select("id", "username", "email").Find(users)
	return result.Error
}

func (repo *Repository) UpdateLastLogin(ctx context.Context, id uint, lastLoginAt time.Time) error {
	_, err := gorm.G[User](repo.db).Where("id = ?", id).Updates(ctx, User{LastLoginAt: lastLoginAt})
	return err
}
