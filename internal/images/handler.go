package images

import (
	"context"
	"hephaestus/internal/transforms"
	"hephaestus/internal/utils"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
)

type Handler struct {
	service     *Service
	transformer *transforms.Transformer
}

func NewHandler(service *Service, transformer *transforms.Transformer) *Handler {
	return &Handler{service: service, transformer: transformer}
}

func (h *Handler) GetSignedUrlForUpload(c *echo.Context) error {
	parentCtx := c.Request().Context()
	ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
	defer cancel()

	userId, err := utils.GetUserIdFromEchoContext(c, c.Echo().Logger)
	if err != nil {
		return err
	}

	fileId, req, err := h.service.GetSignedUrl(ctx, userId)
	if err != nil {
		return err
	}
	return utils.JSONResponse(c, http.StatusOK, "successfully generated signed url", &GetSignedUrlResponse{
		SignedUrl: req,
		FileId:    fileId,
	}, nil)
}

func (h *Handler) UploadStatus(c *echo.Context) error {
	parentCtx := c.Request().Context()
	ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
	defer cancel()

	logger := c.Echo().Logger

	var payload UploadStatusRequest
	if err := c.Bind(&payload); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "INVALID_PAYLOAD", err.Error())
	}

	if err := c.Validate(payload); err != nil {
		logger.Warn("validation failed", "error", err)

		if valErr, ok := err.(*utils.ValidationError); ok {
			return c.JSON(http.StatusUnprocessableEntity, map[string]any{
				"code":    "INVALID_PAYLOAD",
				"message": "Validation failed",
				"errors":  valErr.Errors,
			})
		}
		return utils.ErrorResponse(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
	}

	userId, err := utils.GetUserIdFromEchoContext(c, c.Echo().Logger)
	if err != nil {
		return err
	}

	err = h.service.UpdateImageUploadStatus(ctx, userId, payload.FileId, payload.Status)
	if err != nil {
		logger.Error("failed to update upload status", "error", err)
		return err
	}
	return utils.NoContentResponse(c, http.StatusOK)
}

func (h *Handler) UploadImage(c *echo.Context) error {
	parentCtx := c.Request().Context()
	ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
	defer cancel()

	userId, err := utils.GetUserIdFromEchoContext(c, c.Echo().Logger)
	if err != nil {
		return err
	}

	err = h.service.UploadImage(ctx, uint(userId), c.Request().Body)
	if err != nil {
		return err
	}
	return utils.JSONResponse(c, http.StatusCreated, "successfully uploaded image", nil, nil)

}

func (h *Handler) FetchUserImages(c *echo.Context) error {
	parentCtx := c.Request().Context()
	ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
	defer cancel()

	userId, err := utils.GetUserIdFromEchoContext(c, c.Echo().Logger)
	if err != nil {
		return err
	}
	page := utils.GetIntQueryParam(c, "page", 1)
	limit := utils.GetIntQueryParam(c, "limit", 10)

	images := []ImageResponseDTO{}

	totalRecords, err := h.service.FetchUserImages(ctx, userId, page, limit, &images)
	if err != nil {
		return err
	}
	return utils.JSONResponse(c, http.StatusOK, "successfully fetched user images", &FetchUserImagesResponse{
		Images: &images,
	}, &utils.Metadata{
		TotalItems:  int(totalRecords),
		PageSize:    int(limit),
		CurrentPage: int(page),
	})
}

// 1. preview will have image id, transforms in params and jwt token
// 2. capture and create transform object
// 3. check if s3 already has said image
// 4. if it does create signed url and send
// 5. if it doesnt, transform image, store in backend under transformed (/transformed/) with an expiry policy setup
// 6. return back signed url for generated thing
func (h *Handler) PreviewImage(c *echo.Context) error {

	parentCtx := c.Request().Context()
	ctx, cancel := context.WithTimeout(parentCtx, 10*time.Second)
	defer cancel()

	userId, err := utils.GetUserIdFromEchoContext(c, c.Echo().Logger)
	if err != nil {
		return err
	}
	logger := c.Echo().Logger
	imageId := c.Param("id")
	logger.Info(c.QueryParam("filter"))
	spec := h.transformer.GenerateSpecFromEchoContext(c)
	url, err := h.service.PreviewImage(ctx, uint(userId), imageId, spec)
	if err != nil {
		return err
	}

	return utils.JSONResponse(c, http.StatusOK, "generated image preview", &GetSignedUrlResponse{
		FileId:    imageId,
		SignedUrl: url,
	}, nil)

}

func (h *Handler) DeleteImage(c *echo.Context) error {
	parentCtx := c.Request().Context()
	ctx, cancel := context.WithTimeout(parentCtx, 10*time.Second)
	defer cancel()

	userId, err := utils.GetUserIdFromEchoContext(c, c.Echo().Logger)
	if err != nil {
		return err
	}
	imageId := c.Param("id")
	err = h.service.DeleteImage(ctx, uint(userId), imageId)
	if err != nil {
		return err
	}
	return utils.JSONResponse(c, http.StatusOK, "successfully deleted image", nil, nil)
}

// returns ImageResponseDTO for the image
func (h *Handler) GetImage(c *echo.Context) error {
	parentCtx := c.Request().Context()
	ctx, cancel := context.WithTimeout(parentCtx, 10*time.Second)
	defer cancel()

	userId, err := utils.GetUserIdFromEchoContext(c, c.Echo().Logger)
	if err != nil {
		return err
	}
	imageId := c.Param("id")
	image, err := h.service.GetImage(ctx, uint(userId), imageId)
	if err != nil {
		return err
	}
	return utils.JSONResponse(c, http.StatusOK, "successfully fetched image", image, nil)
}
