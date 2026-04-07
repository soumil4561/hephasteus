package images

import (
	"hephaestus/internal/config"
	"log/slog"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func Init(logger *slog.Logger, db *gorm.DB, s3 *s3.Client, cfg *config.S3Config) *Handler {
	repo := NewRepository(db, s3, cfg.Bucket)
	svc := NewService(repo)
	return NewHandler(svc)
}

func InitRoutes(r *echo.Group, h *Handler) {
	r.GET("/signed-url", h.GetSignedUrlForUpload)
}
