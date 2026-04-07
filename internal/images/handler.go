package images

import (
	"context"
	"hephaestus/internal/utils"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetSignedUrlForUpload(c *echo.Context) error {
	parentCtx := c.Request().Context()
	ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
	defer cancel()

	userId, err := utils.GetUserIdFromEchoContext(c, c.Echo().Logger)
	if err != nil {
		return err
	}

	filename := c.Param("filename")
	req, err := h.service.GetSignedUrl(ctx, userId, filename)
	if err != nil {
		return err
	}
	return utils.JSONResponse(c, http.StatusOK, "successfully generated signed url", &GetSignedUrlResponse{
		SignedUrl: req,
	}, nil)

}

// func (h *Handler) UploadImage(c *echo.Context) error {

// }
