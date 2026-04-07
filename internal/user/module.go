package user

import (
	"log/slog"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func Init(logger *slog.Logger, db *gorm.DB) (*Handler, *Service) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service, logger)
	return handler, service
}

func InitRoutes(r *echo.Group, h *Handler) {
	r.GET("/users", h.GetUsers)
}
