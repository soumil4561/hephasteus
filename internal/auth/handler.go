package auth

import (
	"context"
	"hephaestus/internal/utils"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
)

type Handler struct {
	refreshTokenExpiryInDays uint
	service                  *Service
}

func NewHandler(service *Service, refreshTokenExpiryInDays uint) *Handler {
	return &Handler{service: service, refreshTokenExpiryInDays: refreshTokenExpiryInDays}
}

func (h *Handler) Register(c *echo.Context) error {
	//1. extract required payload
	parentCtx := c.Request().Context()
	ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
	defer cancel()

	var payload RegisterUserRequest
	if err := c.Bind(&payload); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "INVALID_PAYLOAD", err.Error())
	}

	logger := c.Echo().Logger

	if err := c.Validate(payload); err != nil {
		logger.Warn("validation failed", "error", err)

		if valErr, ok := err.(*utils.ValidationError); ok {
			return c.JSON(http.StatusUnprocessableEntity, map[string]any{
				"code":    "INVALID_PAYLOAD",
				"message": "Validation failed",
				"errors":  valErr.Errors,
			})
		}
		return utils.ErrorResponse(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
	}
	err := h.service.RegisterUser(ctx, payload.Username, payload.Email, payload.Password)
	if err != nil {
		return err
	}

	return utils.JSONResponse(c, http.StatusCreated, "user registered successfully", nil, nil)
}

/**
Assume a function, it takes the echo context, success/failure and just focuses on building the
API Response. the way it could work is perhaps:
success_response(c, status_code=200, data=data, metadata)
*/

func (h *Handler) Login(c *echo.Context) error {
	parentCtx := c.Request().Context()
	ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
	defer cancel()

	logger := c.Echo().Logger

	var payload LoginUserRequest
	if err := c.Bind(&payload); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "INVALID_PAYLOAD", err.Error())
	}

	//2. validate payload body
	if err := c.Validate(payload); err != nil {
		logger.Warn("validation failed", "error", err)

		if valErr, ok := err.(*utils.ValidationError); ok {
			return c.JSON(http.StatusUnprocessableEntity, map[string]any{
				"code":    "INVALID_PAYLOAD",
				"message": "Validation failed",
				"errors":  valErr.Errors,
			})
		}
		return utils.ErrorResponse(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
	}

	accessToken, refreshToken, expiresAt, err := h.service.LoginUser(ctx, payload.Username, payload.Password)
	if err != nil {
		return err
	}
	c.SetCookie(&http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		HttpOnly: true,
		Secure:   true,
		MaxAge:   int(time.Until(expiresAt).Seconds()),
	})

	return utils.JSONResponse(c, http.StatusOK, "login successful", &LoginUserResponse{
		AccessToken: accessToken,
	}, nil)
}

func (h *Handler) RefreshToken(c *echo.Context) error {
	parentCtx := c.Request().Context()
	ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
	defer cancel()

	logger := c.Echo().Logger

	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		logger.Warn("no refresh token", "error", err)
		return err
	}
	accessToken, newRefreshToken, expiresAt, err := h.service.RefreshToken(ctx, refreshToken.Value)
	c.SetCookie(&http.Cookie{
		Name:     "refresh_token",
		Value:    newRefreshToken,
		HttpOnly: true,
		Secure:   true,
		MaxAge:   int(time.Until(expiresAt).Seconds()),
	})
	if err != nil {
		logger.Warn("failed to refresh token", "error", err)
		return err
	}
	return utils.JSONResponse(c, http.StatusOK, "access token regenerated", &LoginUserResponse{
		AccessToken: accessToken,
	}, nil)
}

func (h *Handler) LogoutUser(c *echo.Context) error {
	parentCtx := c.Request().Context()
	ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
	defer cancel()

	reqRefreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "INVALID_PAYLOAD", err.Error())
	}

	err = h.service.LogoutUser(ctx, reqRefreshToken.Value)
	if err != nil {
		return err
	}

	c.SetCookie(&http.Cookie{
		Name:    "refresh_token",
		Expires: time.Unix(0, 0),
		MaxAge:  -1,
	})

	return utils.NoContentResponse(c, http.StatusOK)
}
