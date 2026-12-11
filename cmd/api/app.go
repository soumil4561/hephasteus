package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"

	"hephaestus/internal/api"
	"hephaestus/internal/auth"
	"hephaestus/internal/config"
	"hephaestus/internal/database"
	"hephaestus/internal/images"
	"hephaestus/internal/logger"
	"hephaestus/internal/router"
	"hephaestus/internal/storage"
	"hephaestus/internal/transforms"
	"hephaestus/internal/user"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"gorm.io/gorm"
)

type App struct {
	router *router.Router
	config *config.Config
	logger *slog.Logger
}

func NewApp(cfg *config.Config) *App {
	logger := logger.New(logger.Config{
		Level: cfg.LogLevel,
		Env:   &cfg.AppEnv,
	})

	db, err := database.NewPostgres(database.PostgresConfig{
		Host:                 cfg.DB.Host,
		Port:                 cfg.DB.Port,
		Username:             cfg.DB.User,
		Password:             cfg.DB.Password,
		Database:             cfg.DB.Name,
		SSLMode:              cfg.DB.SSLMode,
		MaxOpenConns:         cfg.DB.MaxOpenConns,
		MaxIdleConns:         cfg.DB.MaxIdleConns,
		ConnMaxLifetimeInSec: cfg.DB.ConnMaxLifetimeInSec,
		ConnMaxIdleTimeInSec: cfg.DB.ConnMaxIdleTimeInSec,
	})

	if err != nil {
		logger.Error("failed to connect to database", "error", err)
	}
	logger.Info("Connected to database")

	s3 := config.NewS3Client(cfg.S3)

	router := router.NewRouter(logger)
	handlers := initHandlers(logger, db, s3, cfg)
	api := api.New(logger, handlers)
	api.InitMiddlewares(router, cfg)
	api.InitRoutes(router, cfg)

	return &App{
		router: router,
		logger: logger,
		config: cfg,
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

func initHandlers(logger *slog.Logger, db *gorm.DB, s3 *s3.Client, config *config.Config) *api.Handlers {
	transformer := transforms.NewTransformer(logger)
	StorageSvc := storage.NewS3Storage(s3, logger)
	userHandler, userSvc := user.Init(logger, db)
	authHandler := auth.Init(logger, db, userSvc, auth.TokenManagerConfig{
		AccessSecret:  config.JWT.AccessSecret,
		RefreshSecret: config.JWT.RefreshSecret,
		Issuer:        config.JWT.AuthIssuer,
		AccessExpiry:  config.JWT.AccessExpiryInMinutes,
		RefreshExpiry: config.JWT.RefreshExpiryInDays,
	})
	imageHandler := images.Init(logger, db, transformer, StorageSvc, config.S3.UploadBucket, config.S3.ProcessedBucket, config.ProcessedImageCacheExpiryInSeconds, config.S3.UploadUrlExpiryTimeInSeconds)

	return &api.Handlers{
		UserHandler:  userHandler,
		AuthHandler:  authHandler,
		ImageHandler: imageHandler,
	}
}
