package router

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

// Server is the HTTP server abstraction. Callers use Start/Stop and optionally
// register routes via Echo before starting.
type Router struct {
	Echo *echo.Echo
}

func (r *Router) Init() {
	r.Echo = echo.New()
}

// NewServer builds a new server with logging and recovery middleware.
func NewRouter(logger *slog.Logger) *Router {
	router := echo.New()
	router.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogMethod: true,
		LogURI:    true,
		LogStatus: true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			if v.Error == nil {
				logger.LogAttrs(context.Background(), slog.LevelInfo, "REQUEST",
					slog.String("uri", v.URI),
					slog.Int("status", v.Status),
				)
			} else {
				logger.LogAttrs(context.Background(), slog.LevelError, "REQUEST_ERROR",
					slog.String("uri", v.URI),
					slog.Int("status", v.Status),
					slog.String("err", v.Error.Error()),
				)
			}
			return nil
		},
	}))

	return &Router{
		Echo: router,
	}
}

// Start runs the server on the given address (e.g. ":8080"). It blocks until
// the context is cancelled (e.g. SIGINT/SIGTERM), then shuts down gracefully.
// Returns non-nil error if the server fails to start or shuts down with an error.
func (r *Router) Start(ctx context.Context, addr string) error {
	r.Echo.Logger.Info("server starting", "addr", addr)
	cfg := echo.StartConfig{
		Address:         addr,
		GracefulTimeout: 10 * time.Second,
		OnShutdownError: func(err error) {
			r.Echo.Logger.Error("graceful shutdown error", "error", err)
		},
	}
	if err := cfg.Start(ctx, r.Echo); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("router: %w", err)
	}
	return nil
}

func (s *Router) RegisterMiddleware(middleware echo.MiddlewareFunc) {
	s.Echo.Use(middleware)
}

func (s *Router) RegisterPreMiddleware(middleware echo.MiddlewareFunc) {
	s.Echo.Pre(middleware)
}

// While registering a route is possible directly,
// it is recommended to use a route group, to maintain structure
func (s *Router) RegisterRoute(method string, path string, handler echo.HandlerFunc) {
	s.Echo.Add(method, path, handler)
}
