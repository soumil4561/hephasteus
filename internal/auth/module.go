package auth

import (
	"hephaestus/internal/user"
	"log/slog"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

/**
The module.go will be the wiring coefficient for any file, it will give the dependency injector for every "module"
*/

/*
*
The Wire HTTP function initalizes the repository, services and handlers, bundles everything and gives to the compostion root
The compositor will then pass the bundled handler to echo routes for registering for each route group
*/
func Init(logger *slog.Logger, db *gorm.DB, userSvc *user.Service, cfg TokenManagerConfig) *Handler {
	tokenMgr := NewTokenManager(cfg)
	repo := NewRepository(db)
	service := NewService(repo, tokenMgr, userSvc, logger, cfg.RefreshExpiry)
	handler := NewHandler(service, cfg.RefreshExpiry)
	return handler
}

func InitRoutes(r *echo.Group, h *Handler, rateLimiter echo.MiddlewareFunc) {
	r.POST("/register", h.Register, rateLimiter)
	r.POST("/login", h.Login, rateLimiter)
	r.GET("/refresh", h.RefreshToken, rateLimiter)
	r.POST("/logout", h.LogoutUser, rateLimiter)
}
