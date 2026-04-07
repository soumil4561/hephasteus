package user

type GetUsersResponse struct {
	users *[]User `json:users`
}
