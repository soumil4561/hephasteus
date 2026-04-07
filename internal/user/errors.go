package user

import (
	"net/http"

	"hephaestus/internal/utils"
)

var (
	ErrUserNotFound = &utils.AppError{
		HTTPStatus: http.StatusNotFound,
		Code:       "USER_NOT_FOUND",
		Message:    "User does not exist",
	}
	ErrUserCreationError = &utils.AppError{
		HTTPStatus: http.StatusInternalServerError,
		Code:       "USER_NOT_CREATED",
		Message:    "Unable to create user at the moment",
	}
)
