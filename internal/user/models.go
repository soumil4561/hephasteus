package user

type User struct {
	id       int
	username string
	password string
}

type UserDTO struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
}
