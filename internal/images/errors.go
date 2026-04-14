package images

import (
	"hephaestus/internal/utils"
	"net/http"
)

var (
	ErrUploadingImage = &utils.AppError{
		HTTPStatus: http.StatusInternalServerError,
		Code:       "IMAGE_UPLOAD_ERROR",
		Message:    "error uploading image",
	}
	ErrFetchingImages = &utils.AppError{
		HTTPStatus: http.StatusInternalServerError,
		Code:       "IMAGE_FETCH_ERROR",
		Message:    "error fetching image/s",
	}
	ErrGeneratingImagePreview = &utils.AppError{
		HTTPStatus: http.StatusInternalServerError,
		Code:       "IMAGE_GENERATION_ERROR",
		Message:    "error generating image preview",
	}
)
