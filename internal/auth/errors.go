package auth

import (
	"net/http"

	"hephaestus/internal/utils"
)

var (
	ErrInvalidPassword = &utils.AppError{
		HTTPStatus: http.StatusUnauthorized,
		Code:       "INVALID_CREDENTIALS",
		Message:    "incorrect password entered",
	}
	ErrUserAlreadyExists = &utils.AppError{
		HTTPStatus: http.StatusConflict,
		Code:       "USER_ALREADY_EXISTS",
		Message:    "user already exists",
	}
	ErrInvalidToken = &utils.AppError{
		HTTPStatus: http.StatusUnauthorized,
		Code:       "INVALID_TOKEN",
		Message:    "invalid token",
	}
)
