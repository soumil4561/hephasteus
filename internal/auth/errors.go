package auth

import (
	"net/http"

	"hephaestus/internal/utils"
)

var (
	ErrInvalidUserOrPassword = &utils.AppError{
		HTTPStatus: http.StatusUnauthorized,
		Code:       "INVALID_CREDENTIALS",
		Message:    "incorrect username or password",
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
	ErrGeneratingToken = &utils.AppError{
		HTTPStatus: http.StatusInternalServerError,
		Code:       "GENERATING_TOKEN",
		Message:    "error generating token",
	}
)
