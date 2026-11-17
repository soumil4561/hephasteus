package user

import "time"

type User struct {
	Id           uint `gorm:"primaryKey"`
	Username     string
	PasswordHash string
	Email        string
	IsActive     bool

	LastLoginAt time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}

type UserDTO struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
}
