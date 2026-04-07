package user

import "time"

type User struct {
	Id            uint `gorm:"primaryKey"`
	Username      string
	Password_hash string
	Email         string
	Is_active     bool

	Last_login_at time.Time

	Created_at time.Time
	Updated_at time.Time
}

type UserDTO struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
}
