package user

import (
	"context"
	"hephaestus/internal/utils"
	"log/slog"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
)

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) GetUsers(c *echo.Context) error {
	parentCtx := c.Request().Context()
	ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
	defer cancel()

	users, err := h.service.GetUsers(ctx)
	if err != nil {
		return err
	}
	return utils.JSONResponse(c, http.StatusOK, "successfully retrieved users", &GetUsersResponse{
		Users: users,
	}, nil)
}
