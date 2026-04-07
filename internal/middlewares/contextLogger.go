package middlewares

import (
	"context"
	"log/slog"

	"github.com/labstack/echo/v5"
)

func ContextLoggerMiddleware(logger *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			// 1. Create a context that carries the logger
			ctx := context.WithValue(c.Request().Context(), "logger", logger)

			// 2. Set the new context back into the request
			c.SetRequest(c.Request().WithContext(ctx))

			return next(c)
		}
	}
}
