package middlewares

import (
	"hephaestus/internal/utils"
	"net/http"
	"strconv"

	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v5"
	"github.com/labstack/echo/v5"
)

var ErrInvalidJWTClaim = &utils.AppError{
	HTTPStatus: http.StatusUnprocessableEntity,
	Code:       "MALFORMED_JWT_TOKEN",
	Message:    "jwt token seems to have malformed entity",
}

func JWTSuccessHandler(c *echo.Context) error {
	user := c.Get("user").(*jwt.Token)
	claims := user.Claims.(*jwt.RegisteredClaims)
	userID, err := strconv.Atoi(claims.Subject)
	if err != nil {
		//throw error
		return ErrInvalidJWTClaim
	}
	c.Set("userID", userID)
	c.Set("claims", claims)
	return nil
}

func JWTErrorHandler(c *echo.Context, err error) error {
	return &utils.AppError{
		HTTPStatus: http.StatusUnauthorized,
		Code:       "JWT_AUTHENTICATION_FAILED",
		Internal:   err,
		Message:    err.Error(),
	}
}

func JWTMiddleware(accessSecret string) echo.MiddlewareFunc {
	jwtConfig := echojwt.Config{
		SuccessHandler: JWTSuccessHandler,
		ErrorHandler:   JWTErrorHandler,
		// ContinueOnIgnoredError: true,
		SigningKey: []byte(accessSecret),
		NewClaimsFunc: func(c *echo.Context) jwt.Claims {
			return new(jwt.RegisteredClaims)
		},
	}
	return echojwt.WithConfig(jwtConfig)
}
