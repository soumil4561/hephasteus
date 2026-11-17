package api

import (
	"hephaestus/internal/auth"
	"hephaestus/internal/config"
	"hephaestus/internal/images"
	"hephaestus/internal/middlewares"
	"hephaestus/internal/router"
	"hephaestus/internal/user"
	"hephaestus/internal/utils"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	echoSwagger "github.com/swaggo/echo-swagger/v2"
)

type Handlers struct {
	UserHandler  *user.Handler
	AuthHandler  *auth.Handler
	ImageHandler *images.Handler
}

type Api struct {
	logger   *slog.Logger
	handlers *Handlers
}

func New(logger *slog.Logger, handlers *Handlers) Api {
	return Api{
		logger:   logger,
		handlers: handlers,
	}
}

func (api *Api) InitRoutes(router *router.Router, cfg *config.Config) {
	v1Router := router.Echo.Group("/api/v1")
	initV1Routes(v1Router, api.handlers, cfg)
}

func initV1Routes(r *echo.Group, handlers *Handlers, cfg *config.Config) {
	if cfg.AppEnv == "dev" || cfg.AppEnv == "local" || cfg.AppEnv == "devolpment" {
		initDevelopmentRoutes(r, handlers)
	}
	initPublicRoutes(r, handlers)
	initProtectedRoutes(r, handlers, cfg)
}

func initDevelopmentRoutes(r *echo.Group, handlers *Handlers) {
	r.GET("/swagger/*", echoSwagger.WrapHandler)
	user.InitRoutes(r.Group("/user"), handlers.UserHandler)

}

func initPublicRoutes(r *echo.Group, handlers *Handlers) {
	auth.InitRoutes(r.Group("/auth"), handlers.AuthHandler)
}

func initProtectedRoutes(r *echo.Group, handlers *Handlers, cfg *config.Config) {
	r.Use(middlewares.JWTMiddleware(cfg.JWT.AccessSecret))
	images.InitRoutes(r.Group("/images"), handlers.ImageHandler)
}

func (api *Api) InitMiddlewares(router *router.Router, cfg *config.Config) {
	//1. panic recovery
	router.RegisterMiddleware(middleware.Recover())
	//2. global error handler
	router.Echo.HTTPErrorHandler = middlewares.ErrorHandler
	//3. cors config
	router.RegisterMiddleware(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: cfg.CorsAllowedOrigins,
		AllowMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
		},
		AllowCredentials: true,
	}))
	//4. validator
	router.Echo.Validator = &utils.CustomValidator{Validator: validator.New()}
	//5. Body Limit Middleware
	router.RegisterMiddleware(middleware.BodyLimit(int64(cfg.ImageUploadSizeLimitMB)))
}
