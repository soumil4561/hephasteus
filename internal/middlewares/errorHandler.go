package middlewares

import (
	"errors"
	"hephaestus/internal/utils"
	"net/http"

	"github.com/labstack/echo/v5"
)

func ErrorHandler(c *echo.Context, err error) {
	//1. check if the response is already sent?
	if resp, uErr := echo.UnwrapResponse(c.Response()); uErr == nil {
		if resp.Committed {
			return
		}
	}

	statusCode := http.StatusInternalServerError
	msg := "An unexpected error occurred"
	errorCode := "INTERNAL_ERROR"

	//2. what exact type of error is it
	var appError *utils.AppError
	if errors.As(err, &appError) {
		statusCode = appError.HTTPStatus
		msg = appError.Message
		errorCode = appError.Code
	}

	utils.ErrorResponse(c, statusCode, errorCode, msg)
}
