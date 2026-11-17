package auth

import (
	"context"
	"hephaestus/internal/utils"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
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

	if err := c.Validate(payload); err != nil {
		return utils.ErrorResponse(c, http.StatusUnprocessableEntity, "INVALID_PAYLOAD", err.Error())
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
		return utils.ErrorResponse(c, http.StatusUnprocessableEntity, "INVALID_PAYLOAD", err.Error())
	}

	accessToken, refreshToken, err := h.service.LoginUser(ctx, payload.Username, payload.Password)
	if err != nil {
		return err
	}
	c.SetCookie(&http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		HttpOnly: true,
		Secure:   true,
		MaxAge:   7 * 24 * 60 * 60,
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
	accessToken, err := h.service.RefreshToken(ctx, refreshToken.Value)
	if err != nil {
		logger.Warn("failed to refresh token", "error", err)
		return err
	}
	return utils.JSONResponse(c, http.StatusOK, "access token regenerated", &LoginUserResponse{
		AccessToken: accessToken,
	}, nil)
}

func (h *Handler) LogoutUser(c *echo.Context) error {

	c.SetCookie(&http.Cookie{
		Name:    "refresh_token",
		Expires: time.Unix(0, 0),
		MaxAge:  -1,
	})

	return utils.NoContentResponse(c, http.StatusOK)
}
