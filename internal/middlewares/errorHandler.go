package middlewares

import (
	"errors"
	"fmt"
	"hephaestus/internal/utils"
	"net/http"

	"github.com/labstack/echo/v5"
)

func ErrorHandler(c *echo.Context, err error) {
	// 1. check if the response is already sent?
	if resp, uErr := echo.UnwrapResponse(c.Response()); uErr == nil {
		if resp.Committed {
			return
		}
	}

	statusCode := http.StatusInternalServerError
	msg := "An unexpected error occurred"
	errorCode := "INTERNAL_ERROR"

	// 2. check error types
	if appError, ok := errors.AsType[*utils.AppError](err); ok {
		statusCode = appError.HTTPStatus
		msg = appError.Message
		errorCode = appError.Code
	} else if echoErr, ok := errors.AsType[*echo.HTTPError](err); ok {
		statusCode = echoErr.Code
		msg = fmt.Sprintf("%v", echoErr.Message)
		errorCode = "HTTP_ERROR"
	}

	utils.ErrorResponse(c, statusCode, errorCode, msg)
}
