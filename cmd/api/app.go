package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"

	"hephaestus/internal/config"
	"hephaestus/internal/logger"
	"hephaestus/internal/router"
)

type App struct {
	router *router.Router
	config *config.Config
	logger *slog.Logger
}

func NewApp(config *config.Config) *App {
	logger := logger.New(logger.Config{
		Level: config.LogLevel,
		Env:   config.AppEnv,
	})

	router := router.NewRouter()

	return &App{
		router: router,
		logger: logger,
		config: config,
	}

}

func (a *App) Start() error {
	a.logger.Info("Starting server on port", "port", a.config.Port)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := a.router.Start(ctx, ":"+a.config.Port); err != nil {
		a.logger.Error("failed to start server", "error", err)
		return err
	}
	return nil
}
