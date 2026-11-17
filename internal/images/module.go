package images

import (
	"hephaestus/internal/storage"
	"hephaestus/internal/transforms"
	"log/slog"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func Init(logger *slog.Logger, db *gorm.DB, transformer *transforms.Transformer, storageSvc storage.ObjectStorage, uploadBucket, processedBucket string) *Handler {
	repo := NewRepository(db)
	svc := NewService(uploadBucket, processedBucket, repo, storageSvc, transformer)
	return NewHandler(svc, transformer)
}

func InitRoutes(r *echo.Group, h *Handler) {
	r.GET("", h.FetchUserImages)
	r.GET("/preview/:id", h.PreviewImage)
	r.GET("/signed-url", h.GetSignedUrlForUpload)
	r.PUT("/upload", h.UploadImage)
	r.POST("/upload/status", h.UploadStatus)
	r.DELETE("/:imageId", h.DeleteImage)
	r.GET("/:imageId", h.GetImage)
}
